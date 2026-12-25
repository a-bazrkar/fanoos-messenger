package service

import (
	"context"
	"errors"
	"strings"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/password"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
)

// Register creates a user, a self conversation, and the first session.
func (s *Service) Register(ctx context.Context, in input.Register) (output.Auth, error) {
	if _, err := s.repo.User.GetByUsername(ctx, in.Username); err == nil {
		return output.Auth{}, errcore.New(ctx, errs.UserAlreadyExistsKey)
	} else if !errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
		return output.Auth{}, err
	}
	if _, err := s.repo.User.GetByEmail(ctx, in.Email); err == nil {
		return output.Auth{}, errcore.New(ctx, errs.UserAlreadyExistsKey)
	} else if !errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
		return output.Auth{}, err
	}

	hash, err := password.Hash(in.Password)
	if err != nil {
		return output.Auth{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	now := s.clock.Now()
	var result output.Auth
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		user, err := s.repo.User.Create(ctx, &model.User{
			Username:     in.Username,
			Email:        in.Email,
			PasswordHash: hash,
			DisplayName:  in.DisplayName,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
		if err != nil {
			if errors.Is(err, errcore.New(ctx, errs.DatabaseConflictKey)) {
				return errcore.New(ctx, errs.UserAlreadyExistsKey)
			}
			return err
		}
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
		if _, err := s.repo.User.Presence.Create(ctx, &model.UserPresence{
			UserID:     user.ID,
			LastSeenAt: nil,
		}); err != nil {
			return err
		}

		conversation, err := s.repo.Conversation.Create(ctx, &model.Conversation{
			Type:      constant.ConversationTypeSelf,
			CreatedBy: user.ID,
			CreatedAt: now,
			UpdatedAt: now,
		})
		if err != nil {
			return err
		}
		if _, err := s.repo.Member.Create(ctx, &model.Member{
			ConversationID: conversation.ID,
			UserID:         user.ID,
			LastReadAt:     now,
			UpdatedAt:      now,
		}); err != nil {
			return err
		}

		issued, err := s.issueSession(ctx, user, in.DeviceKey, in.DeviceName, in.UserAgent, now)
		if err != nil {
			return err
		}
		result = issued
		return nil
	})
	if err != nil {
		return output.Auth{}, err
	}
	return result, nil
}

// Login verifies credentials and starts a session.
func (s *Service) Login(ctx context.Context, in input.Login) (output.Auth, error) {
	user, err := s.userForLogin(ctx, in.Login)
	if err != nil {
		return output.Auth{}, err
	}
	if user.DeletedAt != nil || !password.Compare(user.PasswordHash, in.Password) {
		return output.Auth{}, errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}

	now := s.clock.Now()
	var result output.Auth
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		issued, err := s.issueSession(ctx, user, in.DeviceKey, in.DeviceName, in.UserAgent, now)
		if err != nil {
			return err
		}
		result = issued
		return nil
	})
	if err != nil {
		return output.Auth{}, err
	}
	return result, nil
}

// Refresh rotates a refresh token and issues a new access token.
func (s *Service) Refresh(ctx context.Context, in input.Refresh) (output.Auth, error) {
	now := s.clock.Now()
	stored, err := s.repo.User.RefreshToken.GetByHashWithRevoked(ctx, token.HashRefresh(in.RefreshToken))
	if err != nil {
		if errors.Is(err, errcore.New(ctx, errs.RefreshTokenNotFoundKey)) {
			return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return output.Auth{}, err
	}
	if stored.RevokedAt != nil {
		_ = s.repo.User.RefreshToken.RevokeAllByUser(ctx, stored.UserID, now)
		s.sessions.Disconnect(stored.UserID)
		return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	if stored.ExpiresAt <= now {
		return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	user, err := s.repo.User.GetByIDWithDeleted(ctx, stored.UserID)
	if err != nil {
		return output.Auth{}, err
	}
	if user.DeletedAt != nil {
		return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	var result output.Auth
	reuse := false
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		if err := s.repo.User.RefreshToken.Revoke(ctx, stored.ID, now); err != nil {
			if errors.Is(err, errcore.New(ctx, errs.RefreshTokenNotFoundKey)) {
				reuse = true
			}
			return err
		}
		device, err := s.repo.User.Device.GetByID(ctx, stored.DeviceID)
		if err != nil {
			return err
		}
		if err := s.repo.User.Device.Update(ctx, device.ID, device.Name, optionalString(in.UserAgent), now); err != nil {
			return err
		}
		issued, err := s.issueToken(ctx, user, device, now)
		if err != nil {
			return err
		}
		result = issued
		return nil
	})
	if reuse {
		_ = s.repo.User.RefreshToken.RevokeAllByUser(ctx, stored.UserID, now)
		s.sessions.Disconnect(stored.UserID)
		return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	if err != nil {
		return output.Auth{}, err
	}
	return result, nil
}

// Logout revokes the current session.
func (s *Service) Logout(ctx context.Context, in input.Logout) error {
	now := s.clock.Now()
	session, err := s.liveSession(ctx, in.UserID, in.SessionID, now)
	if err != nil {
		return err
	}
	err = s.repo.User.RefreshToken.Revoke(ctx, session.ID, now)
	return err
}

// LogoutAll revokes every session and disconnects sockets.
func (s *Service) LogoutAll(ctx context.Context, in input.LogoutAll) error {
	now := s.clock.Now()
	if err := s.repo.User.RefreshToken.RevokeAllByUser(ctx, in.UserID, now); err != nil {
		return err
	}
	s.sessions.Disconnect(in.UserID)
	return nil
}

// Me returns the authenticated user.
func (s *Service) Me(ctx context.Context, in input.Me) (model.User, error) {
	user, err := s.repo.User.GetByID(ctx, in.UserID)
	if err != nil {
		return model.User{}, err
	}
	if user.DeletedAt != nil {
		return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
	}
	return user, nil
}

// ChangePassword updates the password and revokes other sessions.
func (s *Service) ChangePassword(ctx context.Context, in input.ChangePassword) error {
	user, err := s.Me(ctx, input.Me{UserID: in.UserID})
	if err != nil {
		return err
	}
	if !password.Compare(user.PasswordHash, in.CurrentPassword) {
		return errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}
	hash, err := password.Hash(in.NewPassword)
	if err != nil {
		return errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}
	now := s.clock.Now()
	return s.transactor.Run(ctx, func(ctx context.Context) error {
		if _, err := s.repo.User.UpdatePassword(ctx, in.UserID, hash, now); err != nil {
			return err
		}
		if err := s.repo.User.RefreshToken.RevokeOthersByUser(ctx, in.UserID, in.SessionID, now); err != nil {
			return err
		}
		s.sessions.Disconnect(in.UserID)
		return nil
	})
}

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

// LogoutSession revokes one session that is not the current session.
func (s *Service) LogoutSession(ctx context.Context, in input.LogoutSession) error {
	if in.TargetID == in.DeviceID {
		return errcore.New(ctx, errs.AuthForbiddenKey)
	}
	now := s.clock.Now()
	target, err := s.repo.User.Device.GetByID(ctx, in.TargetID)
	if err != nil {
		if errors.Is(err, errcore.New(ctx, errs.DeviceNotFoundKey)) {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return err
	}
	if target.UserID != in.UserID {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	return s.repo.User.RefreshToken.RevokeByDevice(ctx, target.ID, now)
}

// LogoutOtherSessions revokes every session except the current one.
func (s *Service) LogoutOtherSessions(ctx context.Context, in input.LogoutOtherSessions) error {
	now := s.clock.Now()
	return s.repo.User.RefreshToken.RevokeOthersByUser(ctx, in.UserID, in.SessionID, now)
}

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
	if _, err := s.liveSession(ctx, userID, sessionID, now); err != nil {
		return output.Identity{}, err
	}
	user, err := s.repo.User.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
			return output.Identity{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return output.Identity{}, err
	}
	if user.DeletedAt != nil {
		return output.Identity{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	return output.Identity{UserID: userID, SessionID: sessionID, DeviceID: id.Device(access.DeviceID), ExpiresAt: access.ExpiresAt}, nil
}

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
		if errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
			user, err = s.repo.User.GetByEmail(ctx, login)
		}
	}
	if err != nil {
		if errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
			return model.User{}, errcore.New(ctx, errs.UserInvalidCredentialsKey)
		}
		return model.User{}, err
	}
	return user, nil
}

func (s *Service) liveSession(ctx context.Context, userID id.User, sessionID id.RefreshToken, now timer.Millis) (model.UserRefreshToken, error) {
	session, err := s.repo.User.RefreshToken.GetByID(ctx, sessionID, now)
	if err != nil {
		if errors.Is(err, errcore.New(ctx, errs.RefreshTokenNotFoundKey)) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return model.UserRefreshToken{}, err
	}
	if session.UserID != userID || session.RevokedAt != nil || session.ExpiresAt <= now {
		return model.UserRefreshToken{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	return session, nil
}

func (s *Service) issueSession(ctx context.Context, user model.User, deviceKey, deviceName, userAgent string, now timer.Millis) (output.Auth, error) {
	name := optionalString(deviceName)
	ua := optionalString(userAgent)
	device, err := s.repo.User.Device.GetByDeviceKey(ctx, user.ID, deviceKey)
	if err == nil {
		if err := s.repo.User.Device.Update(ctx, device.ID, name, ua, now); err != nil {
			return output.Auth{}, err
		}
		device.Name = name
		device.UserAgent = ua
		device.LastSeenAt = now
	} else if errors.Is(err, errcore.New(ctx, errs.DeviceNotFoundKey)) {
		device, err = s.repo.User.Device.Create(ctx, &model.UserDevice{
			UserID:     user.ID,
			DeviceKey:  deviceKey,
			Name:       name,
			UserAgent:  ua,
			CreatedAt:  now,
			LastSeenAt: now,
		})
		if err != nil {
			return output.Auth{}, err
		}
	} else {
		return output.Auth{}, err
	}
	return s.issueToken(ctx, user, device, now)
}

func (s *Service) issueToken(ctx context.Context, user model.User, device model.UserDevice, now timer.Millis) (output.Auth, error) {
	count, err := s.repo.User.RefreshToken.CountActiveByUser(ctx, user.ID, now)
	if err != nil {
		return output.Auth{}, err
	}
	if count >= int64(constant.MaxActiveSessions) {
		oldest, err := s.repo.User.RefreshToken.OldestActiveByUser(ctx, user.ID, now)
		if err != nil {
			return output.Auth{}, err
		}
		if err := s.repo.User.RefreshToken.Revoke(ctx, oldest.ID, now); err != nil {
			return output.Auth{}, err
		}
	}

	plain, hash, err := token.NewRefresh()
	if err != nil {
		return output.Auth{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}
	refreshTTL := s.refreshTTL
	if refreshTTL <= 0 {
		refreshTTL = s.token.RefreshTTL()
	}
	expiresAt := now.Add(refreshTTL)
	row := &model.UserRefreshToken{
		UserID:    user.ID,
		DeviceID:  device.ID,
		TokenHash: hash,
		CreatedAt: now,
		ExpiresAt: expiresAt,
	}
	stored, err := s.repo.User.RefreshToken.Create(ctx, row)
	if err != nil {
		return output.Auth{}, err
	}

	access, accessExpires, err := s.token.Sign(user.ID.Int64(), stored.ID.Int64(), device.ID.Int64())
	if err != nil {
		return output.Auth{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}
	status, lastSeen, err := s.selfPresence(ctx, user.ID)
	if err != nil {
		return output.Auth{}, err
	}
	return output.Auth{
		AccessToken:  access,
		RefreshToken: plain,
		ExpiresAt:    accessExpires,
		User:         user,
		SessionID:    stored.ID,
		Status:       status,
		LastSeenAt:   lastSeen,
	}, nil
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}
