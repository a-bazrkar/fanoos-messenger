//nolint:all // test file
package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
	"gorm.io/gorm"
)

func TestDBErrSwitch(t *testing.T) {
	ctx := context.Background()
	if err := dbErr(ctx, nil); err != nil {
		t.Fatalf("nil = %v", err)
	}
	if err := dbErr(ctx, context.Canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled = %v", err)
	}
	if err := dbErr(ctx, gorm.ErrRecordNotFound); !errors.Is(err, errcore.New(ctx, errs.DatabaseNotFoundKey)) {
		t.Fatalf("record = %v", err)
	}
	if err := dbErr(ctx, errNilRow); !errors.Is(err, errcore.New(ctx, errs.InternalUnexpectedErrorKey)) {
		t.Fatalf("nil row = %v", err)
	}
	if err := notFound(ctx, gorm.ErrRecordNotFound, errs.UserNotFoundKey); !errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
		t.Fatalf("entity miss = %v", err)
	}
	if err := notFound(ctx, errNilRow, errs.UserNotFoundKey); !errors.Is(err, errcore.New(ctx, errs.InternalUnexpectedErrorKey)) {
		t.Fatalf("entity other = %v", err)
	}
}
