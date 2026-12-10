package validation

import "errors"

// RuleBuilder registers a custom tag and optionally a client-facing message.
type RuleBuilder struct {
	v   *Validator
	tag string
	err error
}

// RegisterRule adds a custom validation tag. Chain WithCustomClientErrorMessage
// when the tag should show a fixed client string; otherwise call Err().
func (v *Validator) RegisterRule(tag string, f ValidateFunc, callValidationEvenIfNull ...bool) *RuleBuilder {
	if v == nil || v.validate == nil {
		return &RuleBuilder{err: errors.New("validation: nil validator")}
	}
	if tag == "" {
		return &RuleBuilder{v: v, err: errors.New("validation: empty rule tag")}
	}
	if f == nil {
		return &RuleBuilder{v: v, tag: tag, err: errors.New("validation: nil rule func")}
	}
	err := v.validate.RegisterValidation(tag, validateFuncWrapper(f), callValidationEvenIfNull...)
	return &RuleBuilder{v: v, tag: tag, err: err}
}

// WithCustomClientErrorMessage sets the client metadata value used when this tag fails.
// An empty message is ignored and the playground default stays in place.
func (b *RuleBuilder) WithCustomClientErrorMessage(msg string) *RuleBuilder {
	if b == nil {
		return &RuleBuilder{err: errors.New("validation: nil rule")}
	}
	if b.err != nil || msg == "" || b.v == nil {
		return b
	}
	if b.v.customMessages == nil {
		b.v.customMessages = make(map[string]string)
	}
	b.v.customMessages[b.tag] = msg
	return b
}

// Err returns the registration error, if any.
func (b *RuleBuilder) Err() error {
	if b == nil {
		return errors.New("validation: nil rule")
	}
	return b.err
}
