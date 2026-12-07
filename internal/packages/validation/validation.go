package validation

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

// Validator checks struct tags from go-playground/validator.
type Validator struct {
	validate *validator.Validate
}

// New creates a new Validator.
func New() *Validator {
	return &Validator{validate: validator.New()}
}

// Validate checks value using its validate tags.
func (v *Validator) Validate(value any) error {
	if v == nil || v.validate == nil {
		return errors.New("validation: nil validator")
	}
	return v.validate.Struct(value)
}

// Custom validation rules can be registered here later.
// For now this package wraps the default go-playground/validator rules.
