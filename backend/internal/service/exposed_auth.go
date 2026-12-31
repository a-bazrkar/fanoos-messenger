package service

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/password"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
)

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
	passwordHash, err := password.Hash(in.Password)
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
			PasswordHash: passwordHash,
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
			UserID:                   user.ID,
			PresenceMode:             constant.PresenceModeOnline,
			PresenceVisibility:       constant.VisibilityEveryone,
			LastSeenVisibility:       constant.VisibilityEveryone,
			WhoCanMessage:            constant.WhoCanMessageEveryone,
			WhoCanSendFriendRequests: constant.WhoCanSendFriendRequestsEveryone,
			WhoCanAddToGroups:        constant.WhoCanAddToGroupsEveryone,
			UpdatedAt:                now,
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

		issuedSession, err = s.internal.auth.issueSession(ctx, user, in.Client, now)
		return err
	})

	// Check if the transaction failed
	if err != nil {
		return output.Auth{}, err
	}

	// Validate and make the authentication output
	return s.internal.auth.makeAuthOutput(ctx, user, issuedSession)
}

// ================================
// 			Login
// ================================

// ✅ CHECKED
// Login verifies credentials and starts a session.
func (s *Service) Login(ctx context.Context, in input.Login) (output.Auth, error) {

	// Verify the credentials
	user, err := s.internal.auth.verifyCredentials(ctx, in.Login, in.Password)
	if err != nil {
		return output.Auth{}, err
	}

	// Get the current time
	now := s.clock.Now()
	var issued domain.IssuedSession

	// Run the transaction to issue the session
	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		var err error

		// Issue the session
		issued, err = s.internal.auth.issueSession(ctx, user, in.Client, now)
		return err
	})

	// Check if the transaction failed
	if err != nil {
		return output.Auth{}, err
	}

	// Revoke and kick the replaced session
	if issued.Revoked != nil {
		s.internal.auth.revokeAndKick(user.ID, *issued.Revoked, now)
	}

	// Validate and make the authentication output
	return s.internal.auth.makeAuthOutput(ctx, user, issued)
}

// ================================
// 			Refresh
// ================================

// ✅ CHECKED
// Refresh rotates a refresh token and issues a new access token.
func (s *Service) Refresh(ctx context.Context, in input.Refresh) (output.Auth, error) {

	now := s.clock.Now()

	// Hash the refresh token
	tokenHash := token.HashRefresh(in.RefreshToken)

	var refreshResult domain.RefreshResult

	// Run the transaction to refresh the session
	err := s.transactor.Run(ctx, func(ctx context.Context) error {

		// Get the token by the hash
		foundToken, err := s.repo.User.Session.Token.GetByRefreshTokenHash(ctx, tokenHash)
		if err != nil {

			// Check if the token is not found
			if errcore.IsKey(err, errs.SessionTokenNotFoundKey) {

				refreshResult, err = s.internal.auth.handleRefreshReuse(ctx, tokenHash, in.IP, in.UserAgent, now)
				return err
			}

			return err
		}

		// get the active session
		foundSession, err := s.repo.User.Session.GetByID(ctx, foundToken.SessionID)
		if err != nil {

			if errcore.IsKey(err, errs.SessionNotFoundKey) {
				return errcore.New(ctx, errs.AuthInvalidTokenKey)
			}

			return err
		}

		// rotate the live session
		refreshResult, err = s.internal.auth.rotateLiveSession(ctx, foundSession, foundToken, in.IP, in.UserAgent, now)

		return err
	})

	// Check if the transaction failed
	if err != nil {
		return output.Auth{}, err
	}

	// revoke and kick the session with reused refresh token
	if refreshResult.Reused {

		if refreshResult.Revoked != nil {
			s.internal.auth.revokeAndKick(refreshResult.Session.UserID, *refreshResult.Revoked, now)
		}

		return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	return s.internal.auth.makeAuthOutput(ctx, refreshResult.User, domain.IssuedSession{
		SessionID: refreshResult.Session.ID,
		Plain:     refreshResult.Plain,
	})
}

// ================================
// 			Logout
// ================================

// ✅ CHECKED
// Logout revokes the current session.
func (s *Service) Logout(ctx context.Context, userID id.User, sessionID id.Session) error {

	now := s.clock.Now()

	// get the active session
	session, err := s.internal.auth.getLiveSession(ctx, userID, sessionID, now)
	if err != nil {
		return err
	}

	// Run the transaction to revoke the session
	err = s.transactor.Run(ctx, func(ctx context.Context) error {

		// revoke the session
		ok, err := s.repo.User.Session.Revoke(ctx, userID, session.ID, now)
		if err != nil {
			return err
		}

		// check if the session is not found
		if !ok {
			return errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		// write the revoke log
		return s.internal.auth.writeRevokeLog(ctx, userID, session.ID, constant.SessionLogReasonKeyLogout, domain.LocationMetadata{}, nil, now)
	})

	// Check if the transaction failed
	if err != nil {
		return err
	}

	// revoke and kick the session
	s.internal.auth.revokeAndKick(userID, session.ID, now)

	return nil
}

// ================================
// 			LogoutAll
// ================================

// ✅ CHECKED
// LogoutAll revokes every session and disconnects sockets.
func (s *Service) LogoutAll(ctx context.Context, userID id.User) error {

	now := s.clock.Now()
	var ids []id.Session

	// Run the transaction to revoke all sessions
	err := s.transactor.Run(ctx, func(ctx context.Context) error {

		// revoke all sessions
		revoked, err := s.repo.User.Session.RevokeAllByUser(ctx, userID, now)
		if err != nil {
			return err
		}

		ids = revoked

		// write the revoke logs
		return s.internal.auth.writeRevokeLogs(ctx, userID, ids, constant.SessionLogReasonKeyLogout, domain.LocationMetadata{}, nil, now)
	})

	// Check if the transaction failed
	if err != nil {
		return err
	}

	// revoke and kick all sessions
	s.internal.auth.revokeAndKickMany(userID, ids, now)

	return nil
}

// ================================
// 		  ChangePassword
// ================================

// ✅ CHECKED
// ChangePassword updates the password and revokes other sessions.
func (s *Service) ChangePassword(ctx context.Context, in input.ChangePassword) error {

	// Check the user exists
	user, err := s.repo.User.GetByID(ctx, in.UserID)
	if err != nil {
		return err
	}

	// Check the current password is correct
	if !password.Compare(user.PasswordHash, in.CurrentPassword) {
		return errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}

	// Hash the new password
	newPasswordHash, err := password.Hash(in.NewPassword)
	if err != nil {
		return errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	now := s.clock.Now()

	// get the current session
	session, err := s.internal.auth.getLiveSession(ctx, in.UserID, in.SessionID, now)
	if err != nil {
		return err
	}

	var revoked []id.Session

	// Run the transaction to update the password and revoke other sessions
	err = s.transactor.Run(ctx, func(ctx context.Context) error {

		// update the password
		if _, err := s.repo.User.UpdatePassword(ctx, in.UserID, newPasswordHash, now); err != nil {
			return err
		}

		// revoke other sessions
		ids, err := s.repo.User.Session.RevokeOthersByUser(ctx, in.UserID, session.ID, now)
		if err != nil {
			return err
		}

		revoked = ids

		// write the revoke logs
		return s.internal.auth.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionLogReasonKeyPasswordChanged, domain.LocationMetadata{}, nil, now)
	})

	// Check if the transaction failed
	if err != nil {
		return err
	}

	// revoke and kick the other sessions
	s.internal.auth.revokeAndKickMany(in.UserID, revoked, now)

	return nil
}

// ================================
// 			ListSessions
// ================================

// ✅ CHECKED
// ListSessions returns active sessions for the user.
func (s *Service) ListSessions(
	ctx context.Context, userID id.User, sessionID id.Session,
) ([]output.Session, error) {

	// get the user's active sessions
	activeSessions, err := s.repo.User.Session.ListActiveByUser(ctx, userID, s.clock.Now())
	if err != nil {
		return nil, err
	}

	response := make([]output.Session, 0, len(activeSessions))

	for _, activeSession := range activeSessions {
		response = append(response, output.Session{
			Session: activeSession,
			Current: activeSession.ID == sessionID,
		})
	}

	return response, nil
}

// ================================
// 			LogoutSession
// ================================

// ✅ CHECKED
// LogoutSession revokes one session.
func (s *Service) LogoutSession(ctx context.Context, in input.LogoutSession) error {

	now := s.clock.Now()

	// get the target session
	target, err := s.internal.auth.getLiveSession(ctx, in.UserID, in.TargetID, now)
	if err != nil {

		if errcore.IsKey(err, errs.AuthInvalidTokenKey) {
			return errcore.New(ctx, errs.SessionNotFoundKey)
		}

		return err
	}

	// Run the transaction to revoke the session
	err = s.transactor.Run(ctx, func(ctx context.Context) error {

		// revoke the session
		ok, err := s.repo.User.Session.Revoke(ctx, in.UserID, target.ID, now)
		if err != nil {
			return err
		}

		// check if the session is not found
		if !ok {
			return errcore.New(ctx, errs.SessionNotFoundKey)
		}

		// write the revoke log
		return s.internal.auth.writeRevokeLog(ctx, in.UserID, target.ID, constant.SessionLogReasonKeyLogout, domain.LocationMetadata{}, nil, now)
	})

	// Check if the transaction failed
	if err != nil {
		return err
	}

	// revoke and kick the session
	s.internal.auth.revokeAndKick(in.UserID, target.ID, now)

	return nil
}

// ================================
// 		LogoutOtherSessions
// ================================

// ✅ CHECKED
// LogoutOtherSessions revokes every session except the current one.
func (s *Service) LogoutOtherSessions(ctx context.Context, userID id.User, sessionID id.Session) error {

	now := s.clock.Now()

	// get the current session
	session, err := s.internal.auth.getLiveSession(ctx, userID, sessionID, now)
	if err != nil {
		return err
	}

	var revokedSessionIDs []id.Session

	// Run the transaction to revoke other sessions
	err = s.transactor.Run(ctx, func(ctx context.Context) error {

		// revoke other sessions
		ids, err := s.repo.User.Session.RevokeOthersByUser(ctx, userID, session.ID, now)
		if err != nil {
			return err
		}

		revokedSessionIDs = ids

		// write the revoke logs
		return s.internal.auth.writeRevokeLogs(ctx, userID, revokedSessionIDs, constant.SessionLogReasonKeyLogout, domain.LocationMetadata{}, nil, now)
	})

	// Check if the transaction failed
	if err != nil {
		return err
	}

	// revoke and kick the other sessions
	s.internal.auth.revokeAndKickMany(userID, revokedSessionIDs, now)

	return nil
}

// ================================
// 		ListLoginSessions
// ================================

// ✅ CHECKED
// ListLoginSessions lists active sessions after verifying credentials.
func (s *Service) ListLoginSessions(ctx context.Context, in input.ListLoginSessions) ([]output.Session, error) {

	// Verify the credentials
	user, err := s.internal.auth.verifyCredentials(ctx, in.Login, in.Password)
	if err != nil {
		return nil, err
	}

	// List the sessions
	return s.ListSessions(ctx, user.ID, 0)
}

// ================================
// 		LogoutLoginSession
// ================================

// ✅ CHECKED
// LogoutLoginSession revokes one session after verifying credentials.
func (s *Service) LogoutLoginSession(ctx context.Context, in input.LogoutLoginSession) error {

	// Verify the credentials
	user, err := s.internal.auth.verifyCredentials(ctx, in.Login, in.Password)
	if err != nil {
		return err
	}

	// Logout the session
	return s.LogoutSession(ctx, input.LogoutSession{UserID: user.ID, TargetID: in.TargetID})
}

// ================================
// 			Authenticate
// ================================

// ✅ CHECKED
// Authenticate parses an access token and rejects a session id in the revoked deny set.
func (s *Service) Authenticate(ctx context.Context, in input.Authenticate) (output.Identity, error) {

	// parse the access token
	access, err := s.token.Parse(in.AccessToken)
	if err != nil {

		// check if the token is expired
		if errors.Is(err, token.ErrExpired) {
			return output.Identity{}, errcore.Wrap(ctx, errs.AuthTokenExpiredKey, err)
		}

		return output.Identity{}, errcore.Wrap(ctx, errs.AuthInvalidTokenKey, err)
	}

	userID := id.User(access.UserID)
	sessionID := id.Session(access.SessionID)

	// check if the session is revoked
	if s.cache.Revoked.Has(sessionID) {
		return output.Identity{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	return output.Identity{
		UserID:    userID,
		SessionID: sessionID,
		ExpiresAt: access.ExpiresAt,
	}, nil
}
