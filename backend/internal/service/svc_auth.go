package service

import (
	"context"
	"errors"
	"strings"
	"sync"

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

var (
	dummyPasswordOnce sync.Once
	dummyPasswordHash string
)

func dummyHash() string {
	dummyPasswordOnce.Do(func() {
		hash, err := password.Hash("timing-dummy")
		if err != nil {
			panic(err)
		}
		dummyPasswordHash = hash
	})
	return dummyPasswordHash
}

type sessionClient struct {
	InstallationKey string
	Name            string
	UserAgent       string
	Platform        string
	AppVersion      string
	IP              string
}

type storedLocation struct {
	IP        *string
	Country   *string
	City      *string
	UserAgent *string
}

// TODO: REMEMBER TO UPDATE SESSION LAST SEEN AT LATER ON WEBSOCKET CONN DISCONNECT

// ================================
// 			Register
// ================================

// ✅ CHECKED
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
		user          model.User
		issuedSession domain.IssuedSession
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

		issuedSession, err = s.issueSession(ctx, user, sessionClient{
			InstallationKey: in.InstallationKey, Name: in.Name, UserAgent: in.UserAgent,
			Platform: in.Platform, AppVersion: in.AppVersion, IP: in.IP,
		}, now)
		return err
	})

	// Check if the transaction failed
	if err != nil {
		return output.Auth{}, err
	}

	// Validate and make the authentication output
	return s.makeAuthOutput(ctx, user, issuedSession)
}

// ================================
// 			Login
// ================================

// ✅ CHECKED
// Login verifies credentials and starts a session.
func (s *Service) Login(ctx context.Context, in input.Login) (output.Auth, error) {

	user, err := s.verifyCredentials(ctx, in.Login, in.Password)
	if err != nil {
		return output.Auth{}, err
	}

	now := s.clock.Now()
	var (
		issuedSession domain.IssuedSession
		revoked       []id.Session
	)

	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		issuedSession, err = s.issueSession(ctx, user, sessionClient{
			InstallationKey: in.InstallationKey, Name: in.Name, UserAgent: in.UserAgent,
			Platform: in.Platform, AppVersion: in.AppVersion, IP: in.IP,
		}, now)
		if err != nil {
			return err
		}
		revoked = issuedSession.Revoked
		return nil
	})
	if err != nil {
		return output.Auth{}, err
	}

	s.revokeAndKick(user.ID, revoked, now)

	// Validate and make the authentication output
	return s.makeAuthOutput(ctx, user, issuedSession)
}

// ================================
// 			Refresh
// ================================

// ✅ CHECKED
// Refresh rotates a refresh token and issues a new access token.
func (s *Service) Refresh(ctx context.Context, in input.Refresh) (output.Auth, error) {

	now := s.clock.Now()
	tokenHash := token.HashRefresh(in.RefreshToken)
	client := sessionClient{UserAgent: in.UserAgent, IP: in.IP}

	var (
		user    model.User
		session model.UserSession
		plain   string
		reused  bool
		revoked []id.Session
	)

	err := s.transactor.Run(ctx, func(ctx context.Context) error {
		found, err := s.repo.User.Session.GetByRefreshHash(ctx, tokenHash)
		if err != nil {
			if errcore.IsKey(err, errs.SessionNotFoundKey) {
				return s.refreshReplayPath(ctx, tokenHash, client, now, &user, &session, &plain, &reused, &revoked)
			}
			return err
		}
		return s.rotateLiveSession(ctx, found, tokenHash, client, now, &user, &session, &plain)
	})

	if err != nil {
		return output.Auth{}, err
	}

	if reused {
		s.revokeAndKick(session.UserID, revoked, now)
		return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	return s.makeAuthOutput(ctx, user, domain.IssuedSession{
		SessionID: session.ID,
		Plain:     plain,
	})
}

// ================================
// 			Logout
// ================================

// Logout revokes the current session.
func (s *Service) Logout(ctx context.Context, in input.Logout) error {
	now := s.clock.Now()

	session, err := s.getLiveSession(ctx, in.UserID, in.SessionID, now)
	if err != nil {
		return err
	}

	var ids []id.Session
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		revoked, err := s.repo.User.Session.Revoke(ctx, in.UserID, session.ID, now)
		if err != nil {
			return err
		}
		if len(revoked) == 0 {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		ids = revoked
		return s.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionRevokeReasonLogout, storedLocation{}, now)
	})
	if err != nil {
		return err
	}

	s.revokeAndKick(in.UserID, ids, now)
	return nil
}

// ================================
// 			LogoutAll
// ================================

// LogoutAll revokes every session and disconnects sockets.
func (s *Service) LogoutAll(ctx context.Context, in input.LogoutAll) error {

	now := s.clock.Now()
	var ids []id.Session
	err := s.transactor.Run(ctx, func(ctx context.Context) error {
		revoked, err := s.repo.User.Session.RevokeAllByUser(ctx, in.UserID, now)
		if err != nil {
			return err
		}
		ids = revoked
		return s.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionRevokeReasonLogoutAll, storedLocation{}, now)
	})
	if err != nil {
		return err
	}

	s.revokeAndKick(in.UserID, ids, now)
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

	session, err := s.getLiveSession(ctx, in.UserID, in.SessionID, now)
	if err != nil {
		return err
	}

	var revoked []id.Session
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		if _, err := s.repo.User.UpdatePassword(ctx, in.UserID, hash, now); err != nil {
			return err
		}
		ids, err := s.repo.User.Session.RevokeOthersByUser(ctx, in.UserID, session.ID, now)
		if err != nil {
			return err
		}
		revoked = ids
		return s.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionRevokeReasonPasswordChange, storedLocation{}, now)
	})
	if err != nil {
		return err
	}

	s.revokeAndKick(in.UserID, revoked, now)
	return nil
}

// ================================
// 			ListSessions
// ================================

// ListSessions returns active sessions for the user.
func (s *Service) ListSessions(ctx context.Context, in input.ListSessions) ([]output.Session, error) {
	rows, err := s.repo.User.Session.ListActiveByUser(ctx, in.UserID, s.clock.Now())
	if err != nil {
		return nil, err
	}

	out := make([]output.Session, 0, len(rows))
	for _, row := range rows {
		out = append(out, output.Session{Session: row, Current: row.ID == in.SessionID})
	}
	return out, nil
}

// ================================
// 			LogoutSession
// ================================

// LogoutSession revokes one session.
func (s *Service) LogoutSession(ctx context.Context, in input.LogoutSession) error {
	now := s.clock.Now()

	target, err := s.getLiveSession(ctx, in.UserID, in.TargetID, now)
	if err != nil {
		if errcore.IsKey(err, errs.AuthInvalidTokenKey) {
			return errcore.New(ctx, errs.SessionNotFoundKey)
		}
		return err
	}

	var ids []id.Session
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		revoked, err := s.repo.User.Session.Revoke(ctx, in.UserID, target.ID, now)
		if err != nil {
			return err
		}
		if len(revoked) == 0 {
			return errcore.New(ctx, errs.SessionNotFoundKey)
		}
		ids = revoked
		return s.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionRevokeReasonLogoutSession, storedLocation{}, now)
	})
	if err != nil {
		return err
	}

	s.revokeAndKick(in.UserID, ids, now)
	return nil
}

// ================================
// 		LogoutOtherSessions
// ================================

// LogoutOtherSessions revokes every session except the current one.
func (s *Service) LogoutOtherSessions(ctx context.Context, in input.LogoutOtherSessions) error {
	now := s.clock.Now()

	session, err := s.getLiveSession(ctx, in.UserID, in.SessionID, now)
	if err != nil {
		return err
	}

	var ids []id.Session
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		revoked, err := s.repo.User.Session.RevokeOthersByUser(ctx, in.UserID, session.ID, now)
		if err != nil {
			return err
		}
		ids = revoked
		return s.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionRevokeReasonLogoutOthers, storedLocation{}, now)
	})
	if err != nil {
		return err
	}

	s.revokeAndKick(in.UserID, ids, now)
	return nil
}

// ================================
// 		ListLoginSessions
// ================================

// ListLoginSessions lists active sessions after verifying credentials.
func (s *Service) ListLoginSessions(ctx context.Context, in input.ListLoginSessions) ([]output.Session, error) {
	user, err := s.verifyCredentials(ctx, in.Login, in.Password)
	if err != nil {
		return nil, err
	}
	return s.ListSessions(ctx, input.ListSessions{UserID: user.ID})
}

// ================================
// 		LogoutLoginSession
// ================================

// LogoutLoginSession revokes one session after verifying credentials.
func (s *Service) LogoutLoginSession(ctx context.Context, in input.LogoutLoginSession) error {
	user, err := s.verifyCredentials(ctx, in.Login, in.Password)
	if err != nil {
		return err
	}
	return s.LogoutSession(ctx, input.LogoutSession{UserID: user.ID, TargetID: in.TargetID})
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
	sessionID := id.Session(access.SessionID)

	if s.cache.Revoked.Has(sessionID) {
		return output.Identity{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	return output.Identity{UserID: userID, SessionID: sessionID, ExpiresAt: access.ExpiresAt}, nil
}

// ================================
// 		  Helper Functions
// ================================

func (s *Service) verifyCredentials(ctx context.Context, login, plain string) (model.User, error) {
	var (
		user model.User
		err  error
	)

	if strings.Contains(login, "@") {
		user, err = s.repo.User.GetByEmail(ctx, login)
	} else {
		user, err = s.repo.User.GetByUsername(ctx, login)
	}

	if errcore.IsKey(err, errs.UserNotFoundKey) {
		password.Compare(dummyHash(), plain)
		return model.User{}, errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}
	if err != nil {
		return model.User{}, err
	}
	if !password.Compare(user.PasswordHash, plain) {
		return model.User{}, errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}
	return user, nil
}

// ✅ CHECKED
// getLiveSession gets and validates a session for a user.
func (s *Service) getLiveSession(ctx context.Context, userID id.User, sessionID id.Session, now timer.Millis,
) (model.UserSession, error) {

	session, err := s.repo.User.Session.GetByID(ctx, sessionID)
	if err != nil {

		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return model.UserSession{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		return model.UserSession{}, err
	}

	if session.UserID != userID || session.RevokedAt != nil || session.ExpiresAt <= now {
		return model.UserSession{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	return session, nil
}

func (s *Service) issueSession(ctx context.Context, user model.User, client sessionClient, now timer.Millis,
) (domain.IssuedSession, error) {

	var revoked []id.Session
	loc := s.storeClientLocation(client)

	existingSession, err := s.repo.User.Session.GetUnrevokedByInstallationKey(ctx, user.ID, client.InstallationKey)
	if err != nil && !errcore.IsKey(err, errs.SessionNotFoundKey) {
		return domain.IssuedSession{}, err
	}

	if err == nil {
		ids, err := s.repo.User.Session.Revoke(ctx, user.ID, existingSession.ID, now)
		if err != nil {
			return domain.IssuedSession{}, err
		}
		if len(ids) == 0 {
			return domain.IssuedSession{}, errcore.New(ctx, errs.SessionNotFoundKey)
		}
		if err := s.writeRevokeLogs(ctx, user.ID, ids, constant.SessionRevokeReasonReplaced, loc, now); err != nil {
			return domain.IssuedSession{}, err
		}
		revoked = ids
	}

	if err := s.checkSessionLimit(ctx, user.ID, now); err != nil {
		return domain.IssuedSession{}, err
	}

	plain, hash, err := token.NewRefresh()
	if err != nil {
		return domain.IssuedSession{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	session, err := s.repo.User.Session.Create(ctx, &model.UserSession{
		UserID:          user.ID,
		InstallationKey: client.InstallationKey,
		RefreshHash:     hash,
		Name:            helper.OptionalString(client.Name),
		UserAgent:       loc.UserAgent,
		Platform:        helper.OptionalString(client.Platform),
		AppVersion:      helper.OptionalString(client.AppVersion),
		IP:              loc.IP,
		Country:         loc.Country,
		City:            loc.City,
		CreatedAt:       now,
		LastSeenAt:      now,
		ExpiresAt:       s.sessionExpiry(now, now),
	})
	if err != nil {
		return domain.IssuedSession{}, err
	}

	if _, err := s.repo.User.SessionLog.Create(ctx, &model.UserSessionLog{
		SessionID: session.ID, UserID: user.ID, Kind: constant.SessionLogKindLogin,
		IP: loc.IP, Country: loc.Country, City: loc.City, UserAgent: loc.UserAgent, CreatedAt: now,
	}); err != nil {
		return domain.IssuedSession{}, err
	}

	return domain.IssuedSession{SessionID: session.ID, Plain: plain, Revoked: revoked}, nil
}

func (s *Service) rotateLiveSession(
	ctx context.Context, session model.UserSession, oldHash string, client sessionClient, now timer.Millis,
	user *model.User, outSession *model.UserSession, plain *string,
) error {
	if session.RevokedAt != nil || session.ExpiresAt <= now {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	loaded, err := s.repo.User.GetByIDWithDeleted(ctx, session.UserID)
	if err != nil {
		return err
	}
	if loaded.DeletedAt != nil {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	expiresAt := s.sessionExpiry(session.CreatedAt, now)
	if expiresAt <= now {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	nextPlain, newHash, err := token.NewRefresh()
	if err != nil {
		return errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}
	loc := s.storeClientLocation(client)
	old := oldHash
	if _, err := s.repo.User.SessionLog.Create(ctx, &model.UserSessionLog{
		SessionID: session.ID, UserID: session.UserID, Kind: constant.SessionLogKindRotate,
		TokenHash: &old, IP: loc.IP, Country: loc.Country, City: loc.City, UserAgent: loc.UserAgent, CreatedAt: now,
	}); err != nil {
		return err
	}
	if err := s.repo.User.Session.RotateRefresh(ctx, domain.SessionRotation{
		SessionID: session.ID, OldHash: oldHash, NewHash: newHash, ExpiresAt: expiresAt,
		RotatedAt: now, LastSeenAt: now, UserAgent: loc.UserAgent,
		IP: loc.IP, Country: loc.Country, City: loc.City,
		SetIP: s.policy.StoreIP, SetCountry: s.policy.StoreCountry, SetCity: s.policy.StoreCity,
	}); err != nil {
		return err
	}
	*user = loaded
	*outSession = session
	*plain = nextPlain
	return nil
}

func (s *Service) refreshReplayPath(
	ctx context.Context, tokenHash string, client sessionClient, now timer.Millis,
	user *model.User, session *model.UserSession, plain *string, reused *bool, revoked *[]id.Session,
) error {
	log, err := s.repo.User.SessionLog.GetRotateByHash(ctx, tokenHash)
	if err != nil {
		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return err
	}
	found, err := s.repo.User.Session.GetByID(ctx, log.SessionID)
	if err != nil {
		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return err
	}
	if found.RevokedAt != nil || found.ExpiresAt <= now {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	switch s.refreshReplay(log.CreatedAt, now) {
	case replayGrace:
		return s.rotateLiveSession(ctx, found, found.RefreshHash, client, now, user, session, plain)
	case replayReject:
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	default:
		ids, err := s.repo.User.Session.Revoke(ctx, found.UserID, found.ID, now)
		if err != nil {
			return err
		}
		loc := s.storeClientLocation(client)
		reason := string(constant.SessionRevokeReasonReuse)
		if err := s.writeRevokeLogs(ctx, found.UserID, ids, constant.SessionRevokeReasonReuse, loc, now); err != nil {
			return err
		}
		if _, err := s.repo.User.SessionLog.Create(ctx, &model.UserSessionLog{
			SessionID: found.ID, UserID: found.UserID, Kind: constant.SessionLogKindReuseDetected,
			Reason: &reason, IP: loc.IP, Country: loc.Country, City: loc.City, UserAgent: loc.UserAgent, CreatedAt: now,
		}); err != nil {
			return err
		}
		*session = found
		*reused = true
		*revoked = ids
		return nil
	}
}

func (s *Service) storeClientLocation(client sessionClient) storedLocation {
	ip, country, city := s.locationToStore(client.IP, s.lookupLocation(client.IP))
	return storedLocation{
		IP: ip, Country: country, City: city,
		UserAgent: helper.OptionalString(helper.TruncateRunes(strings.TrimSpace(client.UserAgent), constant.SessionUserAgentMaxRunes)),
	}
}

func (s *Service) writeRevokeLogs(
	ctx context.Context, userID id.User, ids []id.Session, reason constant.SessionRevokeReason, loc storedLocation, now timer.Millis,
) error {
	if len(ids) == 0 {
		return nil
	}
	reasonText := string(reason)
	rows := make([]model.UserSessionLog, 0, len(ids))
	for _, sessionID := range ids {
		rows = append(rows, model.UserSessionLog{
			SessionID: sessionID, UserID: userID, Kind: constant.SessionLogKindRevoke, Reason: &reasonText,
			IP: loc.IP, Country: loc.Country, City: loc.City, UserAgent: loc.UserAgent, CreatedAt: now,
		})
	}
	_, err := s.repo.User.SessionLog.CreateMany(ctx, rows)
	return err
}

// ✅ CHECKED
// makeAuthOutput makes an auth output for a user and a session.
func (s *Service) makeAuthOutput(ctx context.Context, user model.User, issued domain.IssuedSession) (output.Auth, error) {

	// generate a new access token
	access, accessExpires, err := s.token.Sign(user.ID.Int64(), issued.SessionID.Int64())
	if err != nil {
		return output.Auth{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	// get the user's self presence
	status, lastSeen, err := s.selfPresence(ctx, user.ID)
	if err != nil {
		return output.Auth{}, err
	}

	// return the auth output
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

func (s *Service) revokeAndKick(userID id.User, ids []id.Session, now timer.Millis) {
	s.cache.Revoked.Add(ids, now)
	for _, sessionID := range ids {
		s.pub.PublishEventToSession(userID, sessionID, s.events.SessionRevoked(sessionID))
		s.sessions.DisconnectSession(userID, sessionID)
	}
}
