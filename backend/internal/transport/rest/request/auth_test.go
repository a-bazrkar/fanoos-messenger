package request

import (
	"context"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/rules"
)

func TestMain(m *testing.M) {
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	m.Run()
}

func TestRegisterValidation(t *testing.T) {
	v := validation.New(errs.ValidationInvalidInputKey)
	if err := rules.RegisterRules(v); err != nil {
		t.Fatal(err)
	}

	ok := Register{
		Username: "ali_1", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	}
	ok.PrepareForValidation()
	if err := v.Validate(context.Background(), &ok); err != nil {
		t.Fatal(err)
	}

	bad := Register{Username: "a", Email: "nope", Password: "short", InstallationKey: ""}
	bad.PrepareForValidation()
	if err := v.Validate(context.Background(), &bad); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestUpdateSettingsValidation(t *testing.T) {
	v := validation.New(errs.ValidationInvalidInputKey)
	if err := rules.RegisterRules(v); err != nil {
		t.Fatal(err)
	}

	mode := "dnd"
	ok := UpdateSettings{PresenceMode: &mode}
	if err := v.Validate(context.Background(), &ok); err != nil {
		t.Fatal(err)
	}

	badMode := "idle"
	bad := UpdateSettings{PresenceMode: &badMode}
	if err := v.Validate(context.Background(), &bad); err == nil {
		t.Fatal("expected validation error")
	}
}
