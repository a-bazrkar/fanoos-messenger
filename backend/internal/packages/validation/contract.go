package validation

import "github.com/go-playground/validator/v10"

// FormRequest can normalize input before struct validation runs.
type FormRequest interface {
	PrepareForValidation()
}

// ValidateFunc is a custom rule callback.
type ValidateFunc func(vl FieldLevel) bool

// FieldLevel is the go-playground field context passed to custom rules.
type FieldLevel interface {
	validator.FieldLevel
}
