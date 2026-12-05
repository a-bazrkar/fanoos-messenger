package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

var errNilRow = errors.New("repository: nil row")

func dbErr(ctx context.Context, err error) error {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
}
