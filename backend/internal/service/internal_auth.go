package service

import (
	"context"
	"strings"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/password"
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
