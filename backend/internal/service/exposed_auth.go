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

	// Revoke and kick the other sessions
	s.internal.auth.revokeAndKick(user.ID, issued.Revoked, now)

	// Validate and make the authentication output
	return s.internal.auth.makeAuthOutput(ctx, user, issued)
}

// ================================
// 			Refresh
// ================================

// Refresh rotates a refresh token and issues a new access token.
func (s *Service) Refresh(ctx context.Context, in input.Refresh) (output.Auth, error) {

	now := s.clock.Now()
	tokenHash := token.HashRefresh(in.RefreshToken)
	client := input.Client{UserAgent: in.UserAgent, IP: in.IP}

	var result domain.RefreshResult
	err := s.transactor.Run(ctx, func(ctx context.Context) error {
		foundToken, err := s.repo.User.Session.Token.GetByRefreshTokenHash(ctx, tokenHash)
		if err != nil {
			if errcore.IsKey(err, errs.SessionNotFoundKey) {
				result, err = s.internal.auth.refreshReplayPath(ctx, tokenHash, client, now)
				return err
			}
			return err
		}
		found, err := s.repo.User.Session.GetByID(ctx, foundToken.SessionID)
		if err != nil {
			if errcore.IsKey(err, errs.SessionNotFoundKey) {
				return errcore.New(ctx, errs.AuthInvalidTokenKey)
			}
			return err
		}
		result, err = s.internal.auth.rotateLiveSession(ctx, found, foundToken, client, now)
		return err
	})

	if err != nil {
		return output.Auth{}, err
	}

	if result.Reused {
		s.internal.auth.revokeAndKick(result.Session.UserID, result.Revoked, now)
		return output.Auth{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	return s.internal.auth.makeAuthOutput(ctx, result.User, domain.IssuedSession{
		SessionID: result.Session.ID,
		Plain:     result.Plain,
	})
}

// ================================
// 			Logout
// ================================

// Logout revokes the current session.
func (s *Service) Logout(ctx context.Context, in input.Logout) error {
	now := s.clock.Now()

	session, err := s.internal.auth.getLiveSession(ctx, in.UserID, in.SessionID, now)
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
		return s.internal.auth.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionLogReasonKeyLogout, domain.StoredClient{}, now)
	})
	if err != nil {
		return err
	}

	s.internal.auth.revokeAndKick(in.UserID, ids, now)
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
		return s.internal.auth.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionLogReasonKeyLogout, domain.StoredClient{}, now)
	})
	if err != nil {
		return err
	}

	s.internal.auth.revokeAndKick(in.UserID, ids, now)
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

	session, err := s.internal.auth.getLiveSession(ctx, in.UserID, in.SessionID, now)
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
		return s.internal.auth.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionLogReasonKeyPasswordChanged, domain.StoredClient{}, now)
	})
	if err != nil {
		return err
	}

	s.internal.auth.revokeAndKick(in.UserID, revoked, now)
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

	target, err := s.internal.auth.getLiveSession(ctx, in.UserID, in.TargetID, now)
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
		return s.internal.auth.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionLogReasonKeyLogout, domain.StoredClient{}, now)
	})
	if err != nil {
		return err
	}

	s.internal.auth.revokeAndKick(in.UserID, ids, now)
	return nil
}

// ================================
// 		LogoutOtherSessions
// ================================

// LogoutOtherSessions revokes every session except the current one.
func (s *Service) LogoutOtherSessions(ctx context.Context, in input.LogoutOtherSessions) error {
	now := s.clock.Now()

	session, err := s.internal.auth.getLiveSession(ctx, in.UserID, in.SessionID, now)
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
		return s.internal.auth.writeRevokeLogs(ctx, in.UserID, ids, constant.SessionLogReasonKeyLogout, domain.StoredClient{}, now)
	})
	if err != nil {
		return err
	}

	s.internal.auth.revokeAndKick(in.UserID, ids, now)
	return nil
}

// ================================
// 		ListLoginSessions
// ================================

// ListLoginSessions lists active sessions after verifying credentials.
func (s *Service) ListLoginSessions(ctx context.Context, in input.ListLoginSessions) ([]output.Session, error) {
	user, err := s.internal.auth.verifyCredentials(ctx, in.Login, in.Password)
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
	user, err := s.internal.auth.verifyCredentials(ctx, in.Login, in.Password)
	if err != nil {
		return err
	}
	return s.LogoutSession(ctx, input.LogoutSession{UserID: user.ID, TargetID: in.TargetID})
}

// ================================
// 			Authenticate
// ================================

// Authenticate parses an access token and rejects a session id in the revoked deny set.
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
