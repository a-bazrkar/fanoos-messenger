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

func (h internalAuth) verifyCredentials(ctx context.Context, login, plain string) (model.User, error) {
	var (
		user model.User
		err  error
	)

	if strings.Contains(login, "@") {
		user, err = h.svc.repo.User.GetByEmail(ctx, login)
	} else {
		user, err = h.svc.repo.User.GetByUsername(ctx, login)
	}

	if errcore.IsKey(err, errs.UserNotFoundKey) {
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

// makeAuthOutput makes an auth output for a user and a session.
func (h internalAuth) makeAuthOutput(ctx context.Context, user model.User, issued domain.IssuedSession) (output.Auth, error) {

	// generate a new access token
	access, accessExpires, err := h.svc.token.Sign(user.ID.Int64(), issued.SessionID.Int64())
	if err != nil {
		return output.Auth{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	// get the user's self presence
	status, lastSeen, err := h.svc.shared.presence.selfPresence(ctx, user.ID)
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

// getLiveSession gets and validates a session for a user.
func (h internalAuth) getLiveSession(ctx context.Context, userID id.User, sessionID id.Session, now timer.Millis,
) (model.UserSession, error) {

	session, err := h.svc.repo.User.Session.GetByID(ctx, sessionID)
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

func (h internalAuth) issueSession(ctx context.Context, user model.User, client input.Client, now timer.Millis,
) (domain.IssuedSession, error) {

	var revoked []id.Session
	loc := h.svc.shared.policy.storeClientLocation(client)

	existingSession, err := h.svc.repo.User.Session.GetUnrevokedByInstallationKey(ctx, user.ID, client.InstallationKey)
	if err != nil && !errcore.IsKey(err, errs.SessionNotFoundKey) {
		return domain.IssuedSession{}, err
	}

	if err == nil {
		ids, err := h.svc.repo.User.Session.Revoke(ctx, user.ID, existingSession.ID, now)
		if err != nil {
			return domain.IssuedSession{}, err
		}
		if len(ids) == 0 {
			return domain.IssuedSession{}, errcore.New(ctx, errs.SessionNotFoundKey)
		}
		if err := h.writeRevokeLogs(ctx, user.ID, ids, constant.SessionRevokeReasonReplaced, loc, now); err != nil {
			return domain.IssuedSession{}, err
		}
		revoked = ids
	}

	if err := h.svc.shared.policy.checkSessionLimit(ctx, user.ID, now); err != nil {
		return domain.IssuedSession{}, err
	}

	plain, hash, err := token.NewRefresh()
	if err != nil {
		return domain.IssuedSession{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	session, err := h.svc.repo.User.Session.Create(ctx, &model.UserSession{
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
		ExpiresAt:       h.svc.shared.policy.sessionExpiry(now, now),
	})
	if err != nil {
		return domain.IssuedSession{}, err
	}

	if _, err := h.svc.repo.User.SessionLog.Create(ctx, &model.UserSessionLog{
		SessionID: session.ID, UserID: user.ID, Kind: constant.SessionLogKindLogin,
		IP: loc.IP, Country: loc.Country, City: loc.City, UserAgent: loc.UserAgent, CreatedAt: now,
	}); err != nil {
		return domain.IssuedSession{}, err
	}

	return domain.IssuedSession{SessionID: session.ID, Plain: plain, Revoked: revoked}, nil
}

func (h internalAuth) rotateLiveSession(
	ctx context.Context, session model.UserSession, oldHash string, client input.Client, now timer.Millis,
) (domain.RefreshResult, error) {
	if session.RevokedAt != nil || session.ExpiresAt <= now {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	loaded, err := h.svc.repo.User.GetByIDWithDeleted(ctx, session.UserID)
	if err != nil {
		return domain.RefreshResult{}, err
	}
	if loaded.DeletedAt != nil {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	expiresAt := h.svc.shared.policy.sessionExpiry(session.CreatedAt, now)
	if expiresAt <= now {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	nextPlain, newHash, err := token.NewRefresh()
	if err != nil {
		return domain.RefreshResult{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}
	loc := h.svc.shared.policy.storeClientLocation(client)
	old := oldHash
	if _, err := h.svc.repo.User.SessionLog.Create(ctx, &model.UserSessionLog{
		SessionID: session.ID, UserID: session.UserID, Kind: constant.SessionLogKindRotate,
		TokenHash: &old, IP: loc.IP, Country: loc.Country, City: loc.City, UserAgent: loc.UserAgent, CreatedAt: now,
	}); err != nil {
		return domain.RefreshResult{}, err
	}
	setIP, setCountry, setCity := h.svc.shared.policy.rotationFlags(loc)
	if err := h.svc.repo.User.Session.RotateRefresh(ctx, domain.SessionRotation{
		SessionID: session.ID, OldHash: oldHash, NewHash: newHash, ExpiresAt: expiresAt,
		RotatedAt: now, LastSeenAt: now, UserAgent: loc.UserAgent,
		IP: loc.IP, Country: loc.Country, City: loc.City,
		SetIP: setIP, SetCountry: setCountry, SetCity: setCity,
	}); err != nil {
		return domain.RefreshResult{}, err
	}
	return domain.RefreshResult{User: loaded, Session: session, Plain: nextPlain}, nil
}

func (h internalAuth) refreshReplayPath(
	ctx context.Context, tokenHash string, client input.Client, now timer.Millis,
) (domain.RefreshResult, error) {
	log, err := h.svc.repo.User.SessionLog.GetRotateByHash(ctx, tokenHash)
	if err != nil {
		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return domain.RefreshResult{}, err
	}
	found, err := h.svc.repo.User.Session.GetByID(ctx, log.SessionID)
	if err != nil {
		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return domain.RefreshResult{}, err
	}
	if found.RevokedAt != nil || found.ExpiresAt <= now {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	switch h.svc.shared.policy.refreshReplay(log.CreatedAt, now) {
	case replayGrace:
		return h.rotateLiveSession(ctx, found, found.RefreshHash, client, now)
	case replayReject:
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	default:
		ids, err := h.svc.repo.User.Session.Revoke(ctx, found.UserID, found.ID, now)
		if err != nil {
			return domain.RefreshResult{}, err
		}
		loc := h.svc.shared.policy.storeClientLocation(client)
		reason := string(constant.SessionRevokeReasonReuse)
		if _, err := h.svc.repo.User.SessionLog.Create(ctx, &model.UserSessionLog{
			SessionID: found.ID, UserID: found.UserID, Kind: constant.SessionLogKindReuseDetected,
			Reason: &reason, IP: loc.IP, Country: loc.Country, City: loc.City, UserAgent: loc.UserAgent, CreatedAt: now,
		}); err != nil {
			return domain.RefreshResult{}, err
		}
		return domain.RefreshResult{Session: found, Reused: true, Revoked: ids}, nil
	}
}

func (h internalAuth) writeRevokeLogs(
	ctx context.Context, userID id.User, ids []id.Session, reason constant.SessionRevokeReason, loc domain.StoredClient, now timer.Millis,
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
	_, err := h.svc.repo.User.SessionLog.CreateMany(ctx, rows)
	return err
}

func (h internalAuth) revokeAndKick(userID id.User, ids []id.Session, now timer.Millis) {
	h.svc.cache.Revoked.Add(ids, now)
	for _, sessionID := range ids {
		h.svc.pub.PublishEventToSession(userID, sessionID, h.svc.events.SessionRevoked(sessionID))
		h.svc.sessions.DisconnectSession(userID, sessionID)
	}
}
