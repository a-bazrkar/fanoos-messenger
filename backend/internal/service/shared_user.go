package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
)

type sharedUser struct{ svc *Service }

func (h sharedUser) me(ctx context.Context, userID id.User) (model.User, error) {
	return h.svc.repo.User.GetByID(ctx, userID)
}
