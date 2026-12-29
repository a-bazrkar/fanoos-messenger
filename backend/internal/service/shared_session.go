package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/helper"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
)

type sharedSession struct{ s *Service }

// getLiveSession gets and validates a session for a user.
func (h sharedSession) getLiveSession(ctx context.Context, userID id.User, sessionID id.Session, now timer.Millis,
) (model.UserSession, error) {

	session, err := h.s.repo.User.Session.GetByID(ctx, sessionID)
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

func (h sharedSession) issueSession(ctx context.Context, user model.User, client input.Client, now timer.Millis,
) (domain.IssuedSession, error) {

	var revoked []id.Session
	loc := h.s.shared.policy.storeClientLocation(client)

	existingSession, err := h.s.repo.User.Session.GetUnrevokedByInstallationKey(ctx, user.ID, client.InstallationKey)
	if err != nil && !errcore.IsKey(err, errs.SessionNotFoundKey) {
		return domain.IssuedSession{}, err
	}

	if err == nil {
		ids, err := h.s.repo.User.Session.Revoke(ctx, user.ID, existingSession.ID, now)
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

	if err := h.s.shared.policy.checkSessionLimit(ctx, user.ID, now); err != nil {
		return domain.IssuedSession{}, err
	}

	plain, hash, err := token.NewRefresh()
	if err != nil {
		return domain.IssuedSession{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}

	session, err := h.s.repo.User.Session.Create(ctx, &model.UserSession{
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
		ExpiresAt:       h.s.shared.policy.sessionExpiry(now, now),
	})
	if err != nil {
		return domain.IssuedSession{}, err
	}

	if _, err := h.s.repo.User.SessionLog.Create(ctx, &model.UserSessionLog{
		SessionID: session.ID, UserID: user.ID, Kind: constant.SessionLogKindLogin,
		IP: loc.IP, Country: loc.Country, City: loc.City, UserAgent: loc.UserAgent, CreatedAt: now,
	}); err != nil {
		return domain.IssuedSession{}, err
	}

	return domain.IssuedSession{SessionID: session.ID, Plain: plain, Revoked: revoked}, nil
}

func (h sharedSession) rotateLiveSession(
	ctx context.Context, session model.UserSession, oldHash string, client input.Client, now timer.Millis,
) (domain.RefreshResult, error) {
	if session.RevokedAt != nil || session.ExpiresAt <= now {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	loaded, err := h.s.repo.User.GetByIDWithDeleted(ctx, session.UserID)
	if err != nil {
		return domain.RefreshResult{}, err
	}
	if loaded.DeletedAt != nil {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	expiresAt := h.s.shared.policy.sessionExpiry(session.CreatedAt, now)
	if expiresAt <= now {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	nextPlain, newHash, err := token.NewRefresh()
	if err != nil {
		return domain.RefreshResult{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
	}
	loc := h.s.shared.policy.storeClientLocation(client)
	old := oldHash
	if _, err := h.s.repo.User.SessionLog.Create(ctx, &model.UserSessionLog{
		SessionID: session.ID, UserID: session.UserID, Kind: constant.SessionLogKindRotate,
		TokenHash: &old, IP: loc.IP, Country: loc.Country, City: loc.City, UserAgent: loc.UserAgent, CreatedAt: now,
	}); err != nil {
		return domain.RefreshResult{}, err
	}
	if err := h.s.repo.User.Session.RotateRefresh(ctx, domain.SessionRotation{
		SessionID: session.ID, OldHash: oldHash, NewHash: newHash, ExpiresAt: expiresAt,
		RotatedAt: now, LastSeenAt: now, UserAgent: loc.UserAgent,
		IP: loc.IP, Country: loc.Country, City: loc.City,
		SetIP:      h.s.policy.StoreIP,
		SetCountry: h.s.policy.StoreCountry && loc.Country != nil,
		SetCity:    h.s.policy.StoreCity && loc.City != nil,
	}); err != nil {
		return domain.RefreshResult{}, err
	}
	return domain.RefreshResult{User: loaded, Session: session, Plain: nextPlain}, nil
}

func (h sharedSession) refreshReplayPath(
	ctx context.Context, tokenHash string, client input.Client, now timer.Millis,
) (domain.RefreshResult, error) {
	log, err := h.s.repo.User.SessionLog.GetRotateByHash(ctx, tokenHash)
	if err != nil {
		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return domain.RefreshResult{}, err
	}
	found, err := h.s.repo.User.Session.GetByID(ctx, log.SessionID)
	if err != nil {
		if errcore.IsKey(err, errs.SessionNotFoundKey) {
			return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
		}
		return domain.RefreshResult{}, err
	}
	if found.RevokedAt != nil || found.ExpiresAt <= now {
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	switch h.s.shared.policy.refreshReplay(log.CreatedAt, now) {
	case replayGrace:
		return h.rotateLiveSession(ctx, found, found.RefreshHash, client, now)
	case replayReject:
		return domain.RefreshResult{}, errcore.New(ctx, errs.AuthInvalidTokenKey)
	default:
		ids, err := h.s.repo.User.Session.Revoke(ctx, found.UserID, found.ID, now)
		if err != nil {
			return domain.RefreshResult{}, err
		}
		loc := h.s.shared.policy.storeClientLocation(client)
		reason := string(constant.SessionRevokeReasonReuse)
		if _, err := h.s.repo.User.SessionLog.Create(ctx, &model.UserSessionLog{
			SessionID: found.ID, UserID: found.UserID, Kind: constant.SessionLogKindReuseDetected,
			Reason: &reason, IP: loc.IP, Country: loc.Country, City: loc.City, UserAgent: loc.UserAgent, CreatedAt: now,
		}); err != nil {
			return domain.RefreshResult{}, err
		}
		return domain.RefreshResult{Session: found, Reused: true, Revoked: ids}, nil
	}
}

func (h sharedSession) writeRevokeLogs(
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
	_, err := h.s.repo.User.SessionLog.CreateMany(ctx, rows)
	return err
}

func (h sharedSession) revokeAndKick(userID id.User, ids []id.Session, now timer.Millis) {
	h.s.cache.Revoked.Add(ids, now)
	for _, sessionID := range ids {
		h.s.pub.PublishEventToSession(userID, sessionID, h.s.events.SessionRevoked(sessionID))
		h.s.sessions.DisconnectSession(userID, sessionID)
	}
}
