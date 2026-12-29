//nolint:all // test file
package dbutil

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"gorm.io/gorm"
)

func TestMain(m *testing.M) {
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

func TestClassifyErrorAndDatabaseKey(t *testing.T) {
	ctx := context.Background()

	if err := ClassifyError(ctx, context.Canceled); !errors.Is(err, errcore.New(ctx, errs.ContextCanceledKey)) {
		t.Fatalf("canceled = %v", err)
	}
	if err := ClassifyError(ctx, context.DeadlineExceeded); !errors.Is(err, errcore.New(ctx, errs.ContextDeadlineExceededKey)) {
		t.Fatalf("deadline = %v", err)
	}
	if key := DatabaseKey(gorm.ErrRecordNotFound); key != errs.DatabaseNotFoundKey {
		t.Fatalf("record = %s", key)
	}
	if key := DatabaseKey(errNilRow); key != errs.InternalUnexpectedErrorKey {
		t.Fatalf("nil row = %s", key)
	}
}

func TestLikePrefix(t *testing.T) {
	if got := LikePrefix("a_b%c\\d"); got != `a\_b\%c\\d%` {
		t.Fatalf("got %q", got)
	}
	if got := LikePrefix("  hi  "); got != "hi%" {
		t.Fatalf("trim = %q", got)
	}
}
