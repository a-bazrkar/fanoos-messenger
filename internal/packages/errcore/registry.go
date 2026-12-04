package errcore

import (
	"fmt"
	"regexp"
	"slices"
	"sync/atomic"
)

// codePattern is the stable public format: lowercase segments separated by dots.
var codePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// Registry is an immutable set of error definitions.
// Build one with NewRegistry and publish it with SetDefault.
// The map is not modified after NewRegistry returns.
type Registry struct {
	byKey map[Key]Definition
}

// NewRegistry validates defs and returns a registry that holds them.
// A duplicate code or an invalid definition returns an error.
// The returned registry cannot be changed.
func NewRegistry(defs []Definition) (*Registry, error) {
	if err := Validate(defs); err != nil {
		return nil, err
	}
	byKey := make(map[Key]Definition, len(defs))
	for _, def := range defs {
		byKey[def.Key] = def
	}
	return &Registry{byKey: byKey}, nil
}

// Lookup returns the definition for key.
func (r *Registry) Lookup(key Key) (Definition, bool) {
	if r == nil {
		return Definition{}, false
	}
	def, ok := r.byKey[key]
	return def, ok
}

// Codes returns the registered keys in lexical order.
func (r *Registry) Codes() []Key {
	if r == nil {
		return nil
	}
	out := make([]Key, 0, len(r.byKey))
	for key := range r.byKey {
		out = append(out, key)
	}
	slices.Sort(out)
	return out
}

// defaultRegistry is the process registry installed by SetDefault.
// Lookups load the pointer. The map behind it is never written.
var defaultRegistry atomic.Pointer[Registry]

// SetDefault installs r as the process registry used by Lookup, New, and Classify.
// A nil registry panics. r is not modified by later calls.
func SetDefault(r *Registry) {
	if r == nil {
		panic("errors: nil registry")
	}
	defaultRegistry.Store(r)
}

// Lookup returns the definition for code from the process registry.
func Lookup(key Key) (Definition, bool) {
	return defaultRegistry.Load().Lookup(key)
}

// Codes returns the process registry keys in lexical order.
func Codes() []Key {
	return defaultRegistry.Load().Codes()
}

// Fallback is the public definition used when an error is unknown.
func Fallback() Definition {
	if def, ok := Lookup(InternalUnexpectedErrorKey); ok {
		return def
	}
	return Definition{
		Code:        InternalUnexpectedErrorCode,
		Key:         InternalUnexpectedErrorKey,
		Category:    NewCategory("INTERNAL", 500, LogError),
		Message:     "An unexpected error occurred",
		HTTPStatus:  500,
		LogLevel:    LogError,
		ShouldAlert: true,
	}
}

// Validate reports duplicate codes and definitions that break the public contract.
// It does not mutate a registry.
func Validate(defs []Definition) error {
	seenKey := make(map[Key]struct{}, len(defs))
	seenCode := make(map[Code]struct{}, len(defs))
	for i, def := range defs {
		if err := validateOne(def); err != nil {
			return fmt.Errorf("errors: definition %d: %w", i, err)
		}
		if _, ok := seenKey[def.Key]; ok {
			return fmt.Errorf("errors: duplicate key %q", def.Key)
		}
		seenKey[def.Key] = struct{}{}
		if _, ok := seenCode[def.Code]; ok {
			return fmt.Errorf("errors: duplicate code %d", def.Code)
		}
		seenCode[def.Code] = struct{}{}
	}
	return nil
}

func validateOne(def Definition) error {
	if def.Code < 10000 || def.Code > 19999 {
		return fmt.Errorf("code %d for %s is outside 10000-19999", def.Code, def.Key)
	}
	if !codePattern.MatchString(string(def.Key)) {
		return fmt.Errorf("invalid key %q", def.Key)
	}
	if err := checkCategory(def.Category); err != nil {
		return fmt.Errorf("category for %s: %w", def.Key, err)
	}
	if def.HTTPStatus != def.Category.Status() {
		return fmt.Errorf("http status %d does not match category %s for %s", def.HTTPStatus, def.Category.Name(), def.Key)
	}
	if def.Message == "" {
		return fmt.Errorf("empty message for %s", def.Key)
	}
	if !validLevel(def.LogLevel) {
		return fmt.Errorf("invalid log level %q for %s", def.LogLevel, def.Key)
	}
	if err := validateSocket(def); err != nil {
		return err
	}
	return nil
}

func validateSocket(def Definition) error {
	switch def.Socket {
	case SocketEvent:
		if def.CloseCode != 0 {
			return fmt.Errorf("close code %d set without a close policy for %s", def.CloseCode, def.Key)
		}
	case SocketClose, SocketEventClose:
		if def.CloseCode < 4000 || def.CloseCode > 4999 {
			return fmt.Errorf("close code %d for %s is outside 4000-4999", def.CloseCode, def.Key)
		}
	default:
		return fmt.Errorf("invalid socket policy %q for %s", def.Socket, def.Key)
	}
	return nil
}

func validLevel(level LogLevel) bool {
	switch level {
	case LogDebug, LogInfo, LogWarn, LogError:
		return true
	default:
		return false
	}
}
