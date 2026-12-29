package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
)

type sharedAccess struct{ svc *Service }

func (h sharedAccess) blockedEitherWay(ctx context.Context, userID, otherID id.User) (bool, error) {
	if userID == otherID {
		return false, nil
	}
	rows, err := h.svc.repo.User.Block.ListBetween(ctx, userID, otherID)
	if err != nil {
		return false, err
	}
	return len(rows) > 0, nil
}

func (h sharedAccess) rejectWhenBlocked(ctx context.Context, userID, otherID id.User) error {
	blocked, err := h.blockedEitherWay(ctx, userID, otherID)
	if err != nil {
		return err
	}
	if blocked {
		return errcore.New(ctx, errs.BlockAccessDeniedKey)
	}
	return nil
}
