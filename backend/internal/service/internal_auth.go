package service

import (
	"context"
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

type internalAuth struct{ svc *Service }

// ✅ CHECKED
// verifyCredentials verifies the credentials and returns the user.
func (h internalAuth) verifyCredentials(ctx context.Context, login, plain string) (model.User, error) {
	var (
		user model.User
		err  error
	)

	// Get the user by email or username
	if strings.Contains(login, "@") {
		user, err = h.svc.repo.User.GetByEmail(ctx, login)
	} else {
		user, err = h.svc.repo.User.GetByUsername(ctx, login)
	}

	// Check if the user is not found
	if errcore.IsKey(err, errs.UserNotFoundKey) {
		return model.User{}, errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}

	if err != nil {
		return model.User{}, err
	}

	// Check if the password is incorrect
	if !password.Compare(user.PasswordHash, plain) {
		return model.User{}, errcore.New(ctx, errs.UserInvalidCredentialsKey)
	}
	return user, nil
}

// ✅ CHECKED
// makeAuthOutput makes an auth output for a user and a session.
func (h internalAuth) makeAuthOutput(ctx context.Context, user model.User, issued domain.IssuedSession) (output.Auth, error) {

	// generate a new access token
	accessToken, expiresAt, err := h.svc.token.Sign(user.ID.Int64(), issued.SessionID.Int64())
	if err != nil {
		return output.Auth{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	// get the user's self presence
	userStatus, lastSeenAt, err := h.svc.shared.presence.selfPresence(ctx, user.ID)
	if err != nil {
		return output.Auth{}, err
	}

	// return the auth output
	return output.Auth{
		AccessToken:  accessToken,
		RefreshToken: issued.Plain,
		ExpiresAt:    expiresAt,
		User:         user,
		SessionID:    issued.SessionID,
		Status:       userStatus,
		LastSeenAt:   lastSeenAt,
	}, nil
}

// ✅ CHECKED
// getLiveSession gets and validates a session for a user.
func (h internalAuth) getLiveSession(ctx context.Context, userID id.User, sessionID id.Session, now timer.Millis,
) (model.UserSession, error) {

	// load the session
	session, err := h.svc.repo.User.Session.GetByID(ctx, sessionID)
	if err != nil {

		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return model.UserSession{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		return model.UserSession{}, err
	}

	// check the session's validity
	if session.UserID != userID || session.RevokedAt != nil {
		return model.UserSession{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	// get the active token
	token, err := h.svc.repo.User.Session.Token.Get(ctx, session.ID)
	if err != nil {

		if errcore.IsKey(err, errs.SessionTokenNotFoundKey) {
			return model.UserSession{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		return model.UserSession{}, err
	}

	// check the token expiration
	if token.ExpiresAt <= now {
		return model.UserSession{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	return session, nil
}

// ✅ CHECKED
// issueSession issues a new session for a user.
func (h internalAuth) issueSession(ctx context.Context, user model.User, client input.Client, now timer.Millis,
) (domain.IssuedSession, error) {

	var revoked *id.Session

	location := h.svc.shared.policy.resolveLocationMetadata(client.IP)
	userAgent := h.prepareUserAgent(client.UserAgent)

	// get the existing session
	existingSession, err := h.svc.repo.User.Session.GetUnrevokedBySessionKey(ctx, user.ID, client.SessionKey)
	if err != nil && !errcore.IsKey(err, errs.SessionNotFoundKey) {
		return domain.IssuedSession{}, err
	}

	if err == nil {

		// revoke the existing session
		ok, err := h.svc.repo.User.Session.Revoke(ctx, user.ID, existingSession.ID, now)
		if err != nil {
			return domain.IssuedSession{}, err
		}

		// check if the session is not found
		if !ok {
			return domain.IssuedSession{}, errcore.New(ctx, errs.SessionNotFoundKey)
		}

		// write the revoke log
		if err := h.writeRevokeLog(ctx, user.ID, existingSession.ID, constant.SessionLogReasonKeyReplaced, location, userAgent, now); err != nil {
			return domain.IssuedSession{}, err
		}

		revoked = &existingSession.ID
	}

	// check the session count limit
	if err := h.svc.shared.policy.checkSessionCountLimit(ctx, user.ID, now); err != nil {
		return domain.IssuedSession{}, err
	}

	// generate a new refresh token
	plain, hash, err := token.NewRefresh()
	if err != nil {
		return domain.IssuedSession{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	// create a new session
	session, err := h.svc.repo.User.Session.Create(ctx, &model.UserSession{
		UserID:     user.ID,
		SessionKey: client.SessionKey,
		Name:       helper.OptionalString(client.Name),
		UserAgent:  userAgent,
		Platform:   helper.OptionalString(client.Platform),
		AppVersion: helper.OptionalString(client.AppVersion),
		IP:         location.IP,
		Country:    location.Country,
		City:       location.City,
		CreatedAt:  now,
		LastSeenAt: now,
	})
	if err != nil {
		return domain.IssuedSession{}, err
	}

	// create a new token
	if _, err := h.svc.repo.User.Session.Token.Create(ctx, &model.UserSessionToken{
		SessionID:        session.ID,
		RefreshTokenHash: hash,
		CreatedAt:        now,
		ExpiresAt:        h.svc.shared.policy.sessionExpiry(now, now),
	}); err != nil {
		return domain.IssuedSession{}, err
	}

	// write the login log
	if err := h.writeSessionLog(ctx, &model.UserSessionLog{
		SessionID: session.ID,
		UserID:    user.ID,
		Event:     constant.SessionLogEventLogin,
		TokenHash: helper.OptionalString(hash),
		IP:        location.IP,
		Country:   location.Country,
		City:      location.City,
		UserAgent: userAgent,
		CreatedAt: now,
	}); err != nil {
		return domain.IssuedSession{}, err
	}

	return domain.IssuedSession{SessionID: session.ID, Plain: plain, Revoked: revoked}, nil
}

// ✅ CHECKED
// rotateLiveSession rotates a live session.
func (h internalAuth) rotateLiveSession(
	ctx context.Context, session model.UserSession,
	liveToken model.UserSessionToken, ip, userAgent string, now timer.Millis,
) (domain.RefreshResult, error) {

	// check if the session is revoked or expired
	if session.RevokedAt != nil || liveToken.ExpiresAt <= now {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	// load the user
	loadedUser, err := h.svc.repo.User.GetByIDWithDeleted(ctx, session.UserID)
	if err != nil {
		return domain.RefreshResult{}, err
	}

	// check if the user is deleted
	if loadedUser.DeletedAt != nil {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	// check if the session is expired
	expiresAt := h.svc.shared.policy.sessionExpiry(session.CreatedAt, now)
	if expiresAt <= now {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	// generate a new refresh token
	nextPlain, newHash, err := token.NewRefresh()
	if err != nil {
		return domain.RefreshResult{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	// prepare the location and user agent
	location := h.svc.shared.policy.resolveLocationMetadata(ip)
	storedUserAgent := h.prepareUserAgent(userAgent)
	oldTokenHash := liveToken.RefreshTokenHash

	// write the rotate log
	if err := h.writeSessionLog(ctx, &model.UserSessionLog{
		SessionID: session.ID,
		UserID:    session.UserID,
		Event:     constant.SessionLogEventRotate,
		TokenHash: &oldTokenHash,
		IP:        location.IP,
		Country:   location.Country,
		City:      location.City,
		UserAgent: storedUserAgent,
		CreatedAt: now,
	}); err != nil {
		return domain.RefreshResult{}, err
	}

	// rotate the token
	if err := h.svc.repo.User.Session.Token.Rotate(ctx, domain.SessionTokenRotation{
		SessionID: session.ID,
		OldHash:   liveToken.RefreshTokenHash,
		NewHash:   newHash,
		ExpiresAt: expiresAt,
		RotatedAt: now,
	}); err != nil {
		return domain.RefreshResult{}, err
	}

	// check metadata storage policy
	setIP, setCountry, setCity := h.svc.shared.policy.rotationFlags(location)

	// update the session activity
	if err := h.svc.repo.User.Session.UpdateActivity(ctx, domain.SessionActivity{
		SessionID:  session.ID,
		LastSeenAt: now,
		UserAgent:  storedUserAgent,
		IP:         location.IP,
		Country:    location.Country,
		City:       location.City,
		SetIP:      setIP,
		SetCountry: setCountry,
		SetCity:    setCity,
	}); err != nil {
		return domain.RefreshResult{}, err
	}

	return domain.RefreshResult{
		User:    loadedUser,
		Session: session,
		Plain:   nextPlain,
	}, nil
}

// ✅ CHECKED
// handleRefreshReuse handles the refresh reuse action. the grace period is also handled here.
// skip history only when grace is off and reuse detection is off; grace still needs the rotate log.
func (h internalAuth) handleRefreshReuse(
	ctx context.Context, tokenHash, ip, userAgent string, now timer.Millis,
) (domain.RefreshResult, error) {

	// Check if the grace window and reuse detection steps can be skipped
	if h.svc.shared.policy.skipRefreshReuseHistory() {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	// Get the log by the token hash
	log, err := h.svc.repo.User.Session.Log.GetRotateByHash(ctx, tokenHash)
	if err != nil {

		if errcore.IsKey(err, errs.SessionLogNotFoundKey) {
			return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		return domain.RefreshResult{}, err
	}

	// Get the session by the session id
	liveSession, err := h.svc.repo.User.Session.GetByID(ctx, log.SessionID)
	if err != nil {

		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		return domain.RefreshResult{}, err
	}

	// Get the active token by the session id
	liveToken, err := h.svc.repo.User.Session.Token.Get(ctx, liveSession.ID)
	if err != nil {

		if errcore.IsKey(err, errs.SessionTokenNotFoundKey) {
			return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}

		return domain.RefreshResult{}, err
	}

	// Validate the session and the token
	if liveSession.RevokedAt != nil || liveToken.ExpiresAt <= now {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	switch h.svc.shared.policy.refreshReuse(log.CreatedAt, now) {

	case constant.RefreshReuseGrace:
		return h.rotateLiveSession(ctx, liveSession, liveToken, ip, userAgent, now)

	case constant.RefreshReuseReject:
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)

	default:

		// revoke the live session
		ok, err := h.svc.repo.User.Session.Revoke(ctx, liveSession.UserID, liveSession.ID, now)
		if err != nil {
			return domain.RefreshResult{}, err
		}

		// prepare the location and user agent
		location := h.svc.shared.policy.resolveLocationMetadata(ip)
		storedUserAgent := h.prepareUserAgent(userAgent)

		// write the revoke log
		if ok {
			if err := h.writeRevokeLog(ctx, liveSession.UserID, liveSession.ID, constant.SessionLogReasonKeyRefreshTokenReuse, location, storedUserAgent, now); err != nil {
				return domain.RefreshResult{}, err
			}
		}

		// set the revoked session id
		var revoked *id.Session
		if ok {
			revoked = &liveSession.ID
		}

		return domain.RefreshResult{
			Session: liveSession,
			Reused:  true,
			Revoked: revoked,
		}, nil
	}
}

// ✅ CHECKED
// writeSessionLog writes the row only if policy enables that event.
func (h internalAuth) writeSessionLog(ctx context.Context, row *model.UserSessionLog) error {

	if !h.svc.shared.policy.shouldLog(row.Event) {
		return nil
	}

	_, err := h.svc.repo.User.Session.Log.Create(ctx, row)

	return err
}

// ✅ CHECKED
// writeRevokeLog writes a revoke log for a session.
func (h internalAuth) writeRevokeLog(
	ctx context.Context, userID id.User, sessionID id.Session, reason constant.SessionLogReasonKey,
	loc domain.LocationMetadata, userAgent *string, now timer.Millis,
) error {

	liveToken, err := h.svc.repo.User.Session.Token.Get(ctx, sessionID)
	if err != nil {
		return err
	}

	return h.writeSessionLog(ctx, &model.UserSessionLog{
		SessionID: sessionID,
		UserID:    userID,
		Event:     constant.SessionLogEventRevoke,
		ReasonKey: &reason,
		TokenHash: helper.OptionalString(liveToken.RefreshTokenHash),
		IP:        loc.IP,
		Country:   loc.Country,
		City:      loc.City,
		UserAgent: userAgent,
		CreatedAt: now,
	})
}

// prepareUserAgent trims and truncates a request user agent for storage.
func (h internalAuth) prepareUserAgent(userAgent string) *string {
	return helper.OptionalString(helper.TruncateRunes(
		strings.TrimSpace(userAgent), constant.SessionUserAgentMaxRunes),
	)
}

// ✅ CHECKED
// writeRevokeLogs writes revoke logs for multiple sessions.
func (h internalAuth) writeRevokeLogs(
	ctx context.Context, userID id.User, ids []id.Session, reason constant.SessionLogReasonKey,
	loc domain.LocationMetadata, userAgent *string, now timer.Millis,
) error {

	// check if the session log event should be logged
	if len(ids) == 0 || !h.svc.shared.policy.shouldLog(constant.SessionLogEventRevoke) {
		return nil
	}

	tokens, err := h.svc.repo.User.Session.Token.GetBySessionIDs(ctx, ids)
	if err != nil {
		return err
	}

	tokenHashList := make(map[id.Session]string, len(tokens))
	for _, token := range tokens {
		tokenHashList[token.SessionID] = token.RefreshTokenHash
	}

	reasonKey := reason
	logList := make([]model.UserSessionLog, 0, len(ids))

	for _, sessionID := range ids {

		logList = append(logList, model.UserSessionLog{
			SessionID: sessionID,
			UserID:    userID,
			Event:     constant.SessionLogEventRevoke,
			ReasonKey: &reasonKey,
			TokenHash: helper.OptionalString(tokenHashList[sessionID]),
			IP:        loc.IP,
			Country:   loc.Country,
			City:      loc.City,
			UserAgent: userAgent,
			CreatedAt: now,
		})
	}

	_, err = h.svc.repo.User.Session.Log.CreateMany(ctx, logList)

	return err
}

// ✅ CHECKED
// revokeAndKick revokes and kicks a single session for a user.
func (h internalAuth) revokeAndKick(userID id.User, sessionID id.Session, now timer.Millis) {
	h.svc.cache.Revoked.Add([]id.Session{sessionID}, now)
	h.svc.pub.PublishEventToSession(userID, sessionID, h.svc.events.SessionRevoked(sessionID))
	h.svc.sessions.DisconnectSession(userID, sessionID)
}

// ✅ CHECKED
// revokeAndKickMany revokes and kicks multiple sessions for a user.
func (h internalAuth) revokeAndKickMany(userID id.User, ids []id.Session, now timer.Millis) {

	h.svc.cache.Revoked.Add(ids, now)
	for _, sessionID := range ids {

		h.svc.pub.PublishEventToSession(userID, sessionID, h.svc.events.SessionRevoked(sessionID))

		h.svc.sessions.DisconnectSession(userID, sessionID)
	}
}
