package service

import (
	"context"
	"errors"
	"strings"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/helper"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/password"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
)

// TODO: REMEMBER TO UPDATE DEVICE LAST SEEN AT LATER ON WEBSOCKET CONN DISCONNECT

// ================================
// 			Register
// ================================

// Register creates a user, a self conversation, and the first session.
func (s *Service) Register(ctx context.Context, in input.Register) (output.Auth, error) {

	// Check the username is free
	if _, err := s.repo.User.GetByUsername(ctx, in.Username); err == nil {
		return output.Auth{}, errcore.New(ctx, errs.UserAlreadyExistsKey)

	} else if !errcore.IsKey(err, errs.UserNotFoundKey) {
		return output.Auth{}, err
	}

	// Check the email is free
	if _, err := s.repo.User.GetByEmail(ctx, in.Email); err == nil {
		return output.Auth{}, errcore.New(ctx, errs.UserAlreadyExistsKey)

	} else if !errcore.IsKey(err, errs.UserNotFoundKey) {
		return output.Auth{}, err
	}

	// Hash the password
	hash, err := password.Hash(in.Password)
	if err != nil {
		return output.Auth{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	// Get the current time
	now := s.clock.Now()
	var (
		user   model.User
		issued domain.IssuedSession
	)

	// Run the transaction to create the account and first session
	err = s.transactor.Run(ctx, func(ctx context.Context) error {

		// Create the user
		createdUser, err := s.repo.User.Create(ctx, &model.User{
			Username:     in.Username,
			Email:        in.Email,
			PasswordHash: hash,
			DisplayName:  in.DisplayName,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
		if err != nil {

			// Check if the user already exists
			if errcore.IsKey(err, errs.DatabaseConflictKey) {
				return errcore.New(ctx, errs.UserAlreadyExistsKey)
			}
			return err
		}
		user = createdUser

		// Create the user settings
		if _, err := s.repo.User.Settings.Create(ctx, &model.UserSettings{
			UserID:              user.ID,
			PresenceMode:        constant.PresenceModeOnline,
			PresenceVisibility:  constant.VisibilityEveryone,
			LastSeenVisibility:  constant.VisibilityEveryone,
			WhoCanMessage:       constant.WhoCanMessageEveryone,
			WhoCanFriendRequest: constant.WhoCanFriendRequestEveryone,
			WhoCanAddToGroups:   constant.WhoCanAddToGroupsEveryone,
			UpdatedAt:           now,
		}); err != nil {
			return err
		}

		// Create the user presence
		if _, err := s.repo.User.Presence.Create(ctx, &model.UserPresence{
			UserID:     user.ID,
			LastSeenAt: nil,
		}); err != nil {
			return err
		}

		// Create the self conversation
		conversation, err := s.repo.Conversation.Create(ctx, &model.Conversation{
			Type:      constant.ConversationTypeSelf,
			CreatedBy: user.ID,
			CreatedAt: now,
			UpdatedAt: now,
		})
		if err != nil {
			return err
		}

		// Create the self conversation member
		if _, err := s.repo.Member.Create(ctx, &model.Member{
			ConversationID: conversation.ID,
			UserID:         user.ID,
			LastReadAt:     now,
			UpdatedAt:      now,
		}); err != nil {
			return err
		}

		// Issue a session
		issued, err = s.issueSession(ctx, user, in.DeviceKey, in.DeviceName, in.UserAgent, now)
		return err
	})

	// Check if the transaction failed
	if err != nil {
		return output.Auth{}, err
	}

	// TODO: CHECK
	s.kickDevices(user.ID, issued.Evicted)
	return s.completeAuth(ctx, user, issued)
}

// ================================
// 			Login
// ================================

// Login verifies credentials and starts a session.
func (s *Service) Login(ctx context.Context, in input.Login) (output.Auth, error) {

	// Load the account for this login
	user, err := s.userForLogin(ctx, in.Login)
	if err != nil {
		return output.Auth{}, err
	}

	// Check the password
	if !password.Compare(user.PasswordHash, in.Password) {
		return output.Auth{}, errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}

	now := s.clock.Now()
	var issued domain.IssuedSession

	// Run the transaction to start the session
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		issued, err = s.issueSession(ctx, user, in.DeviceKey, in.DeviceName, in.UserAgent, now)
		return err
	})
	if err != nil {
		return output.Auth{}, err
	}

	s.kickDevices(user.ID, issued.Evicted)
	return s.completeAuth(ctx, user, issued)
}

// ================================
// 			Refresh
// ================================

// Refresh rotates a refresh token and issues a new access token.
func (s *Service) Refresh(ctx context.Context, in input.Refresh) (output.Auth, error) {
	now := s.clock.Now()
	hash := token.HashRefresh(in.RefreshToken)

	// Load the current token by hash
	stored, err := s.repo.User.RefreshToken.GetByHashWithRevoked(ctx, hash)
	if err != nil {
		if !errcore.IsKey(err, errs.RefreshTokenNotFoundKey) {
			return output.Auth{}, err
		}

		// Current hash missed: look up the immediately previous hash
		reused, reuseErr := s.repo.User.RefreshToken.GetByPreviousHash(ctx, hash)
		if reuseErr != nil {
			if errcore.IsKey(reuseErr, errs.RefreshTokenNotFoundKey) {
				return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
			}
			return output.Auth{}, reuseErr
		}

		return output.Auth{}, s.revokeReusedSession(ctx, reused, now)
	}

	// Load the account, including a deleted row
	user, err := s.repo.User.GetByIDWithDeleted(ctx, stored.UserID)
	if err != nil {
		return output.Auth{}, err
	}
	if user.DeletedAt != nil {
		return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	// Load the device for this session
	device, err := s.repo.User.Device.GetByID(ctx, stored.DeviceID)
	if err != nil {
		return output.Auth{}, err
	}

	plain, newHash, err := token.NewRefresh()
	if err != nil {
		return output.Auth{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}
	expiresAt := now.Add(s.token.RefreshTTL())

	// Run the transaction to rotate the same token row
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		if err := s.repo.User.RefreshToken.Rotate(ctx, stored.ID, hash, newHash, expiresAt, now); err != nil {
			return err
		}
		return s.repo.User.Device.Update(ctx, device.ID, device.Name, helper.OptionalString(in.UserAgent), now)
	})
	if err != nil {
		return output.Auth{}, err
	}

	return s.completeAuth(ctx, user, domain.IssuedSession{
		SessionID: stored.ID,
		DeviceID:  device.ID,
		Plain:     plain,
	})
}

// ================================
// 			Logout
// ================================

// Logout revokes the current session.
func (s *Service) Logout(ctx context.Context, in input.Logout) error {
	now := s.clock.Now()

	// Load the live session
	session, err := s.liveSession(ctx, in.UserID, in.SessionID, now)
	if err != nil {
		return err
	}

	if err := s.repo.User.RefreshToken.Revoke(ctx, session.ID, now); err != nil {
		return err
	}

	s.revokeDeviceSession(in.UserID, session.DeviceID)
	return nil
}

// ================================
// 			LogoutAll
// ================================

// LogoutAll revokes every session and disconnects sockets.
func (s *Service) LogoutAll(ctx context.Context, in input.LogoutAll) error {
	now := s.clock.Now()
	if err := s.repo.User.RefreshToken.RevokeAllByUser(ctx, in.UserID, now); err != nil {
		return err
	}
	s.sessions.Disconnect(in.UserID)
	return nil
}

// ================================
// 				Me
// ================================

// Me returns the authenticated user.
func (s *Service) Me(ctx context.Context, in input.Me) (model.User, error) {
	return s.repo.User.GetByID(ctx, in.UserID)
}

// ================================
// 		  ChangePassword
// ================================

// ChangePassword updates the password and revokes other sessions.
func (s *Service) ChangePassword(ctx context.Context, in input.ChangePassword) error {

	// Check the caller is a live account
	user, err := s.Me(ctx, input.Me{UserID: in.UserID})
	if err != nil {
		return err
	}

	// Check the current password
	if !password.Compare(user.PasswordHash, in.CurrentPassword) {
		return errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}

	hash, err := password.Hash(in.NewPassword)
	if err != nil {
		return errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	now := s.clock.Now()

	// Load the current session and the other live devices
	session, err := s.liveSession(ctx, in.UserID, in.SessionID, now)
	if err != nil {
		return err
	}
	others, err := s.otherActiveDevices(ctx, in.UserID, session.DeviceID, now)
	if err != nil {
		return err
	}

	// Run the transaction to update the password and revoke other sessions
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		if _, err := s.repo.User.UpdatePassword(ctx, in.UserID, hash, now); err != nil {
			return err
		}
		return s.repo.User.RefreshToken.RevokeOthersByUser(ctx, in.UserID, in.SessionID, now)
	})
	if err != nil {
		return err
	}

	s.kickDevices(in.UserID, others)
	return nil
}

// ================================
// 			ListSessions
// ================================

// ListSessions returns active sessions for the user.
func (s *Service) ListSessions(ctx context.Context, in input.ListSessions) ([]output.Session, error) {
	now := s.clock.Now()
	rows, err := s.repo.User.Device.ListActiveByUser(ctx, in.UserID, now)
	if err != nil {
		return nil, err
	}

	out := make([]output.Session, 0, len(rows))
	for _, row := range rows {
		out = append(out, output.Session{Device: row, Current: row.ID == in.DeviceID})
	}
	return out, nil
}

// ================================
// 			LogoutSession
// ================================

// LogoutSession revokes one session that is not the current session.
func (s *Service) LogoutSession(ctx context.Context, in input.LogoutSession) error {

	// Check the caller is not targeting the current device
	if in.TargetID == in.DeviceID {
		return errcore.New(ctx, errs.AuthForbiddenKey)
	}

	now := s.clock.Now()

	// Load the target device
	target, err := s.repo.User.Device.GetByID(ctx, in.TargetID)
	if err != nil {
		if errcore.IsKey(err, errs.DeviceNotFoundKey) {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return err
	}
	if target.UserID != in.UserID {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	if err := s.repo.User.RefreshToken.RevokeByDevice(ctx, target.ID, now); err != nil {
		return err
	}

	s.revokeDeviceSession(in.UserID, target.ID)
	return nil
}

// ================================
// 		LogoutOtherSessions
// ================================

// LogoutOtherSessions revokes every session except the current one.
func (s *Service) LogoutOtherSessions(ctx context.Context, in input.LogoutOtherSessions) error {
	now := s.clock.Now()

	// Load the current session and the other live devices
	session, err := s.liveSession(ctx, in.UserID, in.SessionID, now)
	if err != nil {
		return err
	}
	others, err := s.otherActiveDevices(ctx, in.UserID, session.DeviceID, now)
	if err != nil {
		return err
	}

	if err := s.repo.User.RefreshToken.RevokeOthersByUser(ctx, in.UserID, in.SessionID, now); err != nil {
		return err
	}

	s.kickDevices(in.UserID, others)
	return nil
}

// ================================
// 			Authenticate
// ================================

// Authenticate verifies an access token and its live session.
func (s *Service) Authenticate(ctx context.Context, in input.Authenticate) (output.Identity, error) {
	access, err := s.token.Parse(in.AccessToken)
	if err != nil {
		if errors.Is(err, token.ErrExpired) {
			return output.Identity{}, errcore.Wrap(ctx, errs.AuthTokenExpiredKey, err)
		}
		return output.Identity{}, errcore.Wrap(ctx, errs.AuthInvalidTokenKey, err)
	}

	userID := id.User(access.UserID)
	sessionID := id.RefreshToken(access.SessionID)
	now := s.clock.Now()

	// Load the live session
	if _, err := s.liveSession(ctx, userID, sessionID, now); err != nil {
		return output.Identity{}, err
	}

	// Load the account
	if _, err := s.repo.User.GetByID(ctx, userID); err != nil {
		if errcore.IsKey(err, errs.UserNotFoundKey) {
			return output.Identity{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return output.Identity{}, err
	}

	return output.Identity{UserID: userID, SessionID: sessionID, DeviceID: id.Device(access.DeviceID), ExpiresAt: access.ExpiresAt}, nil
}

// ================================
// 		  Helper Functions
// ================================

func (s *Service) userForLogin(ctx context.Context, login string) (model.User, error) {
	login = strings.TrimSpace(login)
	var (
		user model.User
		err  error
	)
	if strings.Contains(login, "@") {
		user, err = s.repo.User.GetByEmail(ctx, login)
	} else {
		user, err = s.repo.User.GetByUsername(ctx, login)
		if errcore.IsKey(err, errs.UserNotFoundKey) {
			user, err = s.repo.User.GetByEmail(ctx, login)
		}
	}
	if err != nil {
		if errcore.IsKey(err, errs.UserNotFoundKey) {
			return model.User{}, errcore.New(ctx, errs.UserInvalidCredentialsKey)
		}
		return model.User{}, err
	}
	return user, nil
}

func (s *Service) liveSession(ctx context.Context, userID id.User, sessionID id.RefreshToken, now timer.Millis) (model.UserRefreshToken, error) {
	session, err := s.repo.User.RefreshToken.GetByID(ctx, sessionID, now)
	if err != nil {
		if errcore.IsKey(err, errs.RefreshTokenNotFoundKey) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return model.UserRefreshToken{}, err
	}
	if session.UserID != userID {
		return model.UserRefreshToken{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	return session, nil
}

// issueSession issues a session for a user and device.
func (s *Service) issueSession(ctx context.Context, user model.User, deviceKey, deviceName, userAgent string, now timer.Millis) (domain.IssuedSession, error) {

	// Create or refresh the device for this key
	device, err := s.repo.User.Device.Upsert(ctx, &model.UserDevice{
		UserID:     user.ID,
		DeviceKey:  deviceKey,
		Name:       helper.OptionalString(deviceName),
		UserAgent:  helper.OptionalString(userAgent),
		CreatedAt:  now,
		LastSeenAt: now,
	})
	if err != nil {
		return domain.IssuedSession{}, err
	}

	// Issue a token
	return s.issueToken(ctx, user, device, now)
}

func (s *Service) issueToken(ctx context.Context, user model.User, device model.UserDevice, now timer.Millis) (domain.IssuedSession, error) {

	// Generate a new refresh token
	plain, hash, err := token.NewRefresh()
	if err != nil {
		return domain.IssuedSession{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}
	expiresAt := now.Add(s.token.RefreshTTL())

	live, err := s.repo.User.RefreshToken.ListActiveByDevice(ctx, device.ID, now)
	if err != nil {
		return domain.IssuedSession{}, err
	}

	// Existing live row: keep one token for this device and rotate it
	if len(live) > 0 {
		keep := live[0]
		for _, extra := range live[1:] {
			if err := s.repo.User.RefreshToken.Revoke(ctx, extra.ID, now); err != nil {
				return domain.IssuedSession{}, err
			}
		}
		if err := s.repo.User.RefreshToken.Rotate(ctx, keep.ID, keep.TokenHash, hash, expiresAt, now); err != nil {
			return domain.IssuedSession{}, err
		}
		return domain.IssuedSession{SessionID: keep.ID, DeviceID: device.ID, Plain: plain}, nil
	}

	var evicted []id.Device
	count, err := s.repo.User.RefreshToken.CountActiveDevicesByUser(ctx, user.ID, now)
	if err != nil {
		return domain.IssuedSession{}, err
	}
	if count >= int64(constant.MaxActiveSessions) {
		oldest, err := s.repo.User.RefreshToken.OldestActiveByUser(ctx, user.ID, now)
		if err != nil {
			return domain.IssuedSession{}, err
		}
		if err := s.repo.User.RefreshToken.RevokeByDevice(ctx, oldest.DeviceID, now); err != nil {
			return domain.IssuedSession{}, err
		}
		evicted = append(evicted, oldest.DeviceID)
	}

	stored, err := s.repo.User.RefreshToken.Create(ctx, &model.UserRefreshToken{
		UserID:    user.ID,
		DeviceID:  device.ID,
		TokenHash: hash,
		CreatedAt: now,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return domain.IssuedSession{}, err
	}

	return domain.IssuedSession{SessionID: stored.ID, DeviceID: device.ID, Plain: plain, Evicted: evicted}, nil
}

func (s *Service) completeAuth(ctx context.Context, user model.User, issued domain.IssuedSession) (output.Auth, error) {
	access, accessExpires, err := s.token.Sign(user.ID.Int64(), issued.SessionID.Int64(), issued.DeviceID.Int64())
	if err != nil {
		return output.Auth{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}
	status, lastSeen, err := s.selfPresence(ctx, user.ID)
	if err != nil {
		return output.Auth{}, err
	}
	return output.Auth{
		AccessToken:  access,
		RefreshToken: issued.Plain,
		ExpiresAt:    accessExpires,
		User:         user,
		SessionID:    issued.SessionID,
		Status:       status,
		LastSeenAt:   lastSeen,
	}, nil
}

func (s *Service) revokeReusedSession(ctx context.Context, stored model.UserRefreshToken, now timer.Millis) error {
	if stored.RevokedAt == nil {
		if err := s.repo.User.RefreshToken.Revoke(ctx, stored.ID, now); err != nil && !errcore.IsKey(err, errs.RefreshTokenNotFoundKey) {
			return err
		}
	}
	s.revokeDeviceSession(stored.UserID, stored.DeviceID)
	return errcore.New(ctx, errs.AuthInvalidTokenKey)
}

func (s *Service) otherActiveDevices(ctx context.Context, userID id.User, current id.Device, now timer.Millis) ([]id.Device, error) {
	rows, err := s.repo.User.Device.ListActiveByUser(ctx, userID, now)
	if err != nil {
		return nil, err
	}
	others := make([]id.Device, 0, len(rows))
	for _, row := range rows {
		if row.ID != current {
			others = append(others, row.ID)
		}
	}
	return others, nil
}

func (s *Service) kickDevices(userID id.User, devices []id.Device) {
	for _, deviceID := range devices {
		s.revokeDeviceSession(userID, deviceID)
	}
}

func (s *Service) revokeDeviceSession(userID id.User, deviceID id.Device) {
	s.pub.PublishEventToDevice(userID, deviceID, s.events.SessionRevoked(deviceID))
	s.sessions.DisconnectDevice(userID, deviceID)
}
