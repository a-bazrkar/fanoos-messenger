package validation

import (
	"context"
	"errors"
	"reflect"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/go-playground/validator/v10"
)

// Validator checks struct tags from go-playground/validator and maps failures
// onto a default errcore key with client metadata (field → message).
type Validator struct {
	validate       *validator.Validate
	defaultKey     errcore.Key
	customMessages map[string]string
}

// New creates a Validator that reports failures under defaultKey.
func New(defaultKey errcore.Key) *Validator {
	v := validator.New()
	v.SetTagName("validate")
	return &Validator{
		validate:       v,
		defaultKey:     defaultKey,
		customMessages: make(map[string]string),
	}
}

// Validate runs PrepareForValidation when req implements FormRequest, then
// validates struct tags. Failures become one errcore error with client metadata
// for every failed field. Non-struct values are accepted without checks.
func (v *Validator) Validate(ctx context.Context, req any) error {
	if v == nil || v.validate == nil {
		return errors.New("validation: nil validator")
	}
	if req == nil {
		return nil
	}
	if kindOfData(req) != reflect.Struct {
		return nil
	}

	if form, ok := req.(FormRequest); ok {
		form.PrepareForValidation()
	}

	if err := v.validate.Struct(req); err != nil {
		var er validator.ValidationErrors
		if !errors.As(err, &er) {
			return errcore.Wrap(ctx, v.defaultKey, err)
		}
		return errcore.New(ctx, v.defaultKey).WithClientMetadata(v.fieldMessages(er))
	}
	return nil
}

func (v *Validator) fieldMessages(errs validator.ValidationErrors) map[string]any {
	result := make(map[string]any, len(errs))
	for _, e := range errs {
		key := cleanKey(e.Field())
		if msg, ok := v.customMessages[e.Tag()]; ok && msg != "" {
			result[key] = msg
			continue
		}
		result[key] = e.Error()
	}
	return result
}
