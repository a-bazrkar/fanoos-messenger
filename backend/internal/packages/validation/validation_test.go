package validation_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"
)

func TestMain(m *testing.M) {
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	m.Run()
}

type sampleRequest struct {
	Username string `validate:"required,min=3"`
	Password string `validate:"required"`
}

func (sampleRequest) PrepareForValidation() {}

func TestValidateCollectsAllFields(t *testing.T) {
	v := validation.New(errs.ValidationInvalidInputKey)
	err := v.Validate(context.Background(), &sampleRequest{Username: "ab"})
	if err == nil {
		t.Fatal("expected validation error")
	}
	class := classify.Classify(err)
	if class.Key != errs.ValidationInvalidInputKey {
		t.Fatalf("key = %s", class.Key)
	}
	username, _ := class.ClientMetadata["username"].(string)
	password, _ := class.ClientMetadata["password"].(string)
	if username == "" || password == "" {
		t.Fatalf("client metadata = %#v", class.ClientMetadata)
	}
	if !strings.Contains(username, "min") && !strings.Contains(username, "Username") {
		t.Fatalf("username message = %q", username)
	}
}

func TestCustomClientErrorMessage(t *testing.T) {
	v := validation.New(errs.ValidationInvalidInputKey)
	if err := v.RegisterRule("alpha_num", func(vl validation.FieldLevel) bool {
		s := vl.Field().String()
		for _, r := range s {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
				return false
			}
		}
		return s != ""
	}).WithCustomClientErrorMessage("letters and numbers only").Err(); err != nil {
		t.Fatal(err)
	}

	type req struct {
		Name string `validate:"alpha_num"`
	}
	err := v.Validate(context.Background(), &req{Name: "bad name"})
	if err == nil {
		t.Fatal("expected validation error")
	}
	class := classify.Classify(err)
	if class.ClientMetadata["name"] != "letters and numbers only" {
		t.Fatalf("client metadata = %#v", class.ClientMetadata)
	}
}
