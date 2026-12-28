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

		// Issue a session
		issuedSession, err = s.issueSession(ctx, user, in.InstallationKey, in.Name, in.UserAgent, now)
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

	// Load the account for this login
	user, err := s.getUserByLogin(ctx, in.Login)
	if err != nil {
		return output.Auth{}, err
	}

	// Check the password
	if !password.Compare(user.PasswordHash, in.Password) {
		return output.Auth{}, errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}

	// Get the current time
	now := s.clock.Now()
	var issuedSession domain.IssuedSession

	// Run the transaction to start the session
	err = s.transactor.Run(ctx, func(ctx context.Context) error {

		// Issue a session
		issuedSession, err = s.issueSession(ctx, user, in.InstallationKey, in.Name, in.UserAgent, now)
		return err
	})

	if err != nil {
		return output.Auth{}, err
	}

	// Kick the revoked sessions
	s.kickSessions(user.ID, issuedSession.Revoked)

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

	var (
		user        model.User
		session     model.UserSession
		storedToken model.UserRefreshToken
		created     model.UserRefreshToken
		plain       string
		reused      bool
	)

	err := s.transactor.Run(ctx, func(ctx context.Context) error {

		// Load the token by hash, including a rotated row
		var err error
		storedToken, err = s.repo.User.RefreshToken.GetByHashWithRotate(ctx, tokenHash)
		if err != nil {

			// Check if the token is not found
			if errcore.IsKey(err, errs.RefreshTokenNotFoundKey) {
				return errcore.New(ctx, errs.AuthInvalidTokenKey)
			}

			return err
		}

		// Load the session for this token
		session, err = s.repo.User.Session.GetByID(ctx, storedToken.SessionID)
		if err != nil {

			// Check if the session is not found
			if errcore.IsKey(err, errs.SessionNotFoundKey) {
				return errcore.New(ctx, errs.AuthInvalidTokenKey)
			}

			return err
		}

		// Validate the session and token belong to the same user
		if session.UserID != storedToken.UserID {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		// Check if the session is revoked
		if session.RevokedAt != nil {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		// A rotated token is reused, unless this is a retry inside the grace window
		if storedToken.RotatedAt != nil {
			grace := s.token.RefreshReuseGrace()
			if grace == 0 || now.Sub(*storedToken.RotatedAt) > grace {
				if err := s.revokeReusedSession(ctx, storedToken, now); err != nil {
					return err
				}
				reused = true
				return nil
			}
		}

		// Check if the token is expired
		if storedToken.ExpiresAt <= now {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		// Load the account, including a deleted row
		user, err = s.repo.User.GetByIDWithDeleted(ctx, storedToken.UserID)
		if err != nil {
			return err
		}

		// Check if the user is deleted
		if user.DeletedAt != nil {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		// Generate a new refresh token
		var newHash string
		plain, newHash, err = token.NewRefresh()
		if err != nil {
			return errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
		}
		expiresAt := now.Add(s.token.RefreshTTL())

		// Rotate the presented token, or the session's live token on a grace retry
		if storedToken.RotatedAt == nil {
			if err := s.repo.User.RefreshToken.Rotate(ctx, storedToken.ID, tokenHash, now); err != nil {
				return err
			}
		} else if err := s.repo.User.RefreshToken.RotateLiveBySession(ctx, session.ID, now); err != nil {
			return err
		}

		// Create a new refresh token
		created, err = s.repo.User.RefreshToken.Create(ctx, &model.UserRefreshToken{
			UserID:    user.ID,
			SessionID: session.ID,
			TokenHash: newHash,
			CreatedAt: now,
			ExpiresAt: expiresAt,
		})
		if err != nil {
			return err
		}

		// Update the session
		return s.repo.User.Session.Update(
			ctx, session.ID, session.Name, helper.OptionalString(in.UserAgent), now,
		)
	})

	// Check if the transaction failed
	if err != nil {
		return output.Auth{}, err
	}

	// Kick after the reuse revoke has committed
	if reused {
		s.kickSession(storedToken.UserID, storedToken.SessionID)
		return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	return s.makeAuthOutput(ctx, user, domain.IssuedSession{
		SessionID: session.ID,
		TokenID:   created.ID,
		Plain:     plain,
	})
}

// ================================
// 			Logout
// ================================

// Logout revokes the current session.
func (s *Service) Logout(ctx context.Context, in input.Logout) error {
	now := s.clock.Now()

	// Get the live session
	session, err := s.getLiveSession(ctx, in.UserID, in.SessionID)
	if err != nil {
		return err
	}

	// Revoke the session
	ok, err := s.repo.User.Session.Revoke(ctx, in.UserID, session.ID, now)
	if err != nil {
		return err
	}
	if !ok {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	// Kick the session connections
	s.kickSession(in.UserID, session.ID)

	return nil
}

// ================================
// 			LogoutAll
// ================================

// LogoutAll revokes every session and disconnects sockets.
func (s *Service) LogoutAll(ctx context.Context, in input.LogoutAll) error {

	now := s.clock.Now()

	// Revoke all sessions
	if err := s.repo.User.Session.RevokeAllByUser(ctx, in.UserID, now); err != nil {
		return err
	}

	// Disconnect all sessions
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

	session, err := s.getLiveSession(ctx, in.UserID, in.SessionID)
	if err != nil {
		return err
	}
	others, err := s.otherActiveSessions(ctx, in.UserID, session.ID)
	if err != nil {
		return err
	}

	// Run the transaction to update the password and revoke other sessions
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		if _, err := s.repo.User.UpdatePassword(ctx, in.UserID, hash, now); err != nil {
			return err
		}
		return s.repo.User.Session.RevokeOthersByUser(ctx, in.UserID, session.ID, now)
	})
	if err != nil {
		return err
	}

	s.kickSessions(in.UserID, others)
	return nil
}

// ================================
// 			ListSessions
// ================================

// ListSessions returns active sessions for the user.
func (s *Service) ListSessions(ctx context.Context, in input.ListSessions) ([]output.Session, error) {
	rows, err := s.repo.User.Session.ListActiveByUser(ctx, in.UserID)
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

	target, err := s.repo.User.Session.GetByID(ctx, in.TargetID)
	if err != nil {
		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return err
	}
	if target.UserID != in.UserID || target.RevokedAt != nil {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	revoked, err := s.repo.User.Session.Revoke(ctx, in.UserID, target.ID, now)
	if err != nil {
		return err
	}
	if !revoked {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	s.kickSession(in.UserID, target.ID)
	return nil
}

// ================================
// 		LogoutOtherSessions
// ================================

// LogoutOtherSessions revokes every session except the current one.
func (s *Service) LogoutOtherSessions(ctx context.Context, in input.LogoutOtherSessions) error {
	now := s.clock.Now()

	session, err := s.getLiveSession(ctx, in.UserID, in.SessionID)
	if err != nil {
		return err
	}
	others, err := s.otherActiveSessions(ctx, in.UserID, session.ID)
	if err != nil {
		return err
	}

	if err := s.repo.User.Session.RevokeOthersByUser(ctx, in.UserID, session.ID, now); err != nil {
		return err
	}

	s.kickSessions(in.UserID, others)
	return nil
}

// ================================
// 		ListLoginSessions
// ================================

// ListLoginSessions lists active sessions after verifying credentials.
func (s *Service) ListLoginSessions(ctx context.Context, in input.ListLoginSessions) ([]output.Session, error) {
	user, err := s.getUserByLogin(ctx, in.Login)
	if err != nil {
		return nil, err
	}
	if !password.Compare(user.PasswordHash, in.Password) {
		return nil, errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}
	return s.ListSessions(ctx, input.ListSessions{UserID: user.ID})
}

// ================================
// 		LogoutLoginSession
// ================================

// LogoutLoginSession revokes one session after verifying credentials.
func (s *Service) LogoutLoginSession(ctx context.Context, in input.LogoutLoginSession) error {
	user, err := s.getUserByLogin(ctx, in.Login)
	if err != nil {
		return err
	}
	if !password.Compare(user.PasswordHash, in.Password) {
		return errcore.New(ctx, errs.UserInvalidCredentialsKey)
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

	if _, err := s.getLiveSession(ctx, userID, sessionID); err != nil {
		return output.Identity{}, err
	}

	if _, err := s.repo.User.GetByID(ctx, userID); err != nil {
		if errcore.IsKey(err, errs.UserNotFoundKey) {
			return output.Identity{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return output.Identity{}, err
	}

	return output.Identity{UserID: userID, SessionID: sessionID, ExpiresAt: access.ExpiresAt}, nil
}

// ================================
// 		  Helper Functions
// ================================

// ✅ CHECKED
// getUserByLogin resolves a user by login (username or email).
func (s *Service) getUserByLogin(ctx context.Context, login string) (model.User, error) {

	var (
		user model.User
		err  error
	)

	// Get the user by email or username
	if strings.Contains(login, "@") {
		user, err = s.repo.User.GetByEmail(ctx, login)
	} else {
		user, err = s.repo.User.GetByUsername(ctx, login)
	}

	// Check if the user is not found
	if errcore.IsKey(err, errs.UserNotFoundKey) {
		return model.User{}, errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}
	return user, err
}

// ✅ CHECKED
// getLiveSession gets and validates a session for a user.
func (s *Service) getLiveSession(ctx context.Context, userID id.User, sessionID id.Session,
) (model.UserSession, error) {

	// Get the session
	session, err := s.repo.User.Session.GetByID(ctx, sessionID)
	if err != nil {

		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return model.UserSession{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		return model.UserSession{}, err
	}

	// Validate the session
	if session.UserID != userID || session.RevokedAt != nil {
		return model.UserSession{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	return session, nil
}

// ✅ CHECKED
// issueSession creates a new session for a user installation.
func (s *Service) issueSession(ctx context.Context, user model.User, installationKey, name, userAgent string, now timer.Millis,
) (domain.IssuedSession, error) {

	// list of revoked sessions
	var revoked []id.Session

	// Get the existing session by installation key
	existingSession, err := s.repo.User.Session.GetActiveByInstallationKey(ctx, user.ID, installationKey)

	// check error, accept not found error as valid case
	if err != nil && !errcore.IsKey(err, errs.SessionNotFoundKey) {
		return domain.IssuedSession{}, err
	}

	// revoke existing session if it exists
	if err == nil {

		// revoke existing session
		ok, err := s.repo.User.Session.Revoke(ctx, user.ID, existingSession.ID, now)
		if err != nil {
			return domain.IssuedSession{}, err
		}
		if !ok {
			return domain.IssuedSession{}, errcore.New(ctx, errs.SessionNotFoundKey)
		}

		revoked = append(revoked, existingSession.ID)
	}

	// check session limit, reject if limit is reached
	if err := s.checkSessionLimit(ctx, user.ID); err != nil {
		return domain.IssuedSession{}, err
	}

	// create new session
	session, err := s.repo.User.Session.Create(ctx, &model.UserSession{
		UserID:          user.ID,
		InstallationKey: installationKey,
		Name:            helper.OptionalString(name),
		UserAgent:       helper.OptionalString(userAgent),
		CreatedAt:       now,
		LastSeenAt:      now,
	})
	if err != nil {
		return domain.IssuedSession{}, err
	}

	// issue a new token
	issuedToken, err := s.issueToken(ctx, user, session, now)
	if err != nil {
		return domain.IssuedSession{}, err
	}
	issuedToken.Revoked = revoked

	return issuedToken, nil
}

// ✅ CHECKED
// issueToken issues a new token for a session.
func (s *Service) issueToken(ctx context.Context, user model.User, session model.UserSession, now timer.Millis,
) (domain.IssuedSession, error) {

	// generate a new refresh token
	plain, hash, err := token.NewRefresh()
	if err != nil {
		return domain.IssuedSession{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	// store the new refresh token
	storedToken, err := s.repo.User.RefreshToken.Create(ctx, &model.UserRefreshToken{
		UserID:    user.ID,
		SessionID: session.ID,
		TokenHash: hash,
		CreatedAt: now,
		ExpiresAt: now.Add(s.token.RefreshTTL()),
	})
	if err != nil {
		return domain.IssuedSession{}, err
	}

	return domain.IssuedSession{SessionID: session.ID, TokenID: storedToken.ID, Plain: plain}, nil
}

// ✅ CHECKED
// checkSessionLimit checks if the user has reached active session limit.
// Returns an error if the limit is reached, otherwise returns nil.
func (s *Service) checkSessionLimit(ctx context.Context, userID id.User) error {

	// 0 means unlimited
	if s.maxActiveSessions <= 0 {
		return nil
	}

	// Get the number of active sessions for the user
	sessionCount, err := s.repo.User.Session.CountActiveByUser(ctx, userID)
	if err != nil {
		return err
	}

	// continue if limit is not reached
	if sessionCount < int64(s.maxActiveSessions) {
		return nil
	}

	// Get the list of active sessions for the user
	sessionList, err := s.repo.User.Session.ListActiveByUser(ctx, userID)
	if err != nil {
		return err
	}

	// Build a list of user's active sessionItems to send to the client
	sessionItems := make([]output.SessionLimitItem, 0, len(sessionList))
	for _, session := range sessionList {

		// Set the session name to the user agent if it's not set
		name := session.Name
		if name == nil {
			name = session.UserAgent
		}

		sessionItems = append(sessionItems, output.SessionLimitItem{
			ID:         session.ID,
			Name:       name,
			LastSeenAt: session.LastSeenAt,
			CreatedAt:  session.CreatedAt,
		})
	}

	// Return error with user's session list
	return errcore.New(ctx, errs.AuthSessionLimitKey).WithClientMetadata(map[string]any{
		"sessions": sessionItems,
	})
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

// ✅ CHECKED
// revokeReusedSession revokes a session after a refresh token is reused.
func (s *Service) revokeReusedSession(ctx context.Context, stored model.UserRefreshToken, now timer.Millis,
) error {
	_, err := s.repo.User.Session.Revoke(ctx, stored.UserID, stored.SessionID, now)
	return err
}

// ✅ CHECKED
// otherActiveSessions lists other active sessions for a user.
func (s *Service) otherActiveSessions(ctx context.Context, userID id.User, currentSession id.Session,
) ([]id.Session, error) {

	// get the list of user's active sessions
	sessionList, err := s.repo.User.Session.ListActiveByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	// build the list of other active sessions
	otherSessionIDs := make([]id.Session, 0, len(sessionList))
	for _, session := range sessionList {

		// Skip the current session
		if session.ID != currentSession {
			otherSessionIDs = append(otherSessionIDs, session.ID)
		}
	}
	return otherSessionIDs, nil
}

// ✅ CHECKED
// kickSessions kicks a list of sessions and publishes a session revoked event for each session.
func (s *Service) kickSessions(userID id.User, sessions []id.Session) {

	for _, sessionID := range sessions {
		s.kickSession(userID, sessionID)
	}
}

// ✅ CHECKED
// kickSession notifies and closes a session.
func (s *Service) kickSession(userID id.User, sessionID id.Session) {

	// publish the session revoked event
	s.pub.PublishEventToSession(userID, sessionID, s.events.SessionRevoked(sessionID))

	// disconnect the session
	s.sessions.DisconnectSession(userID, sessionID)
}
