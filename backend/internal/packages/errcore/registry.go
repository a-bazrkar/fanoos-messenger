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

// Keys returns the registered keys in lexical order.
func (r *Registry) Keys() []Key {
	if r == nil {
		return nil
	}
	keys := make([]Key, 0, len(r.byKey))
	for key := range r.byKey {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// defaultRegistry is the process registry installed by SetDefault.
// Lookups load the pointer. The map behind it is never written.
var defaultRegistry atomic.Pointer[Registry]

// SetDefault installs r as the process registry used by Lookup, New, and Classify.
// A nil registry panics. The registry must contain InternalUnexpectedErrorKey and
// InternalPanicRecoveredKey. r is not modified by later calls.
func SetDefault(r *Registry) {
	if r == nil {
		panic("errcore: nil registry")
	}
	if _, ok := r.Lookup(InternalUnexpectedErrorKey); !ok {
		panic("errcore: " + string(InternalUnexpectedErrorKey) + " is not registered")
	}
	if _, ok := r.Lookup(InternalPanicRecoveredKey); !ok {
		panic("errcore: " + string(InternalPanicRecoveredKey) + " is not registered")
	}
	defaultRegistry.Store(r)
}

// Lookup returns the definition for key from the process registry.
func Lookup(key Key) (Definition, bool) {
	return defaultRegistry.Load().Lookup(key)
}

// Keys returns the process registry keys in lexical order.
func Keys() []Key {
	return defaultRegistry.Load().Keys()
}

// Fallback is the registered definition for an unrecognized failure.
// It panics when InternalUnexpectedErrorKey is not in the process registry.
func Fallback() Definition {
	def, ok := Lookup(InternalUnexpectedErrorKey)
	if !ok {
		panic("errcore: " + string(InternalUnexpectedErrorKey) + " is not registered")
	}
	return def
}

// Validate reports duplicate codes and definitions that break the public contract.
// It does not mutate a registry.
func Validate(defs []Definition) error {
	seenKey := make(map[Key]struct{}, len(defs))
	seenCode := make(map[Code]struct{}, len(defs))
	for i, def := range defs {
		if err := validateOne(def); err != nil {
			return fmt.Errorf("errcore: definition %d: %w", i, err)
		}
		if _, ok := seenKey[def.Key]; ok {
			return fmt.Errorf("errcore: duplicate key %q", def.Key)
		}
		seenKey[def.Key] = struct{}{}
		if _, ok := seenCode[def.Code]; ok {
			return fmt.Errorf("errcore: duplicate code %d", def.Code)
		}
		seenCode[def.Code] = struct{}{}
	}
	return nil
}

// validateOne checks one definition against the public contract.
func validateOne(def Definition) error {
	if def.Code < AppErrorCodeMin || def.Code > AppErrorCodeMax {
		return fmt.Errorf("code %d for %s is outside %d-%d", def.Code, def.Key, AppErrorCodeMin, AppErrorCodeMax)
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
	if err := validateRetry(def); err != nil {
		return err
	}
	return nil
}

// validateRetry rejects an unknown policy and a Retryable flag that disagrees with it.
func validateRetry(def Definition) error {
	switch def.RetrySend {
	case SendNone, SendServerOnly, SendClientAndServer:
	default:
		return fmt.Errorf("invalid retry policy %q for %s", def.RetrySend, def.Key)
	}
	if def.Retryable != (def.RetrySend != SendNone) {
		return fmt.Errorf("retryable %v does not match policy %q for %s", def.Retryable, def.RetrySend, def.Key)
	}
	return nil
}

// validateSocket requires a private-use close code only when the policy closes the socket.
func validateSocket(def Definition) error {
	switch def.Socket {
	case sendEvent:
		if def.CloseCode != 0 {
			return fmt.Errorf("close code %d set without a close policy for %s", def.CloseCode, def.Key)
		}
	case CloseWithoutEvent, CloseWithEvent:
		if def.CloseCode < WebSocketCloseCodeMin || def.CloseCode > WebSocketCloseCodeMax {
			return fmt.Errorf("close code %d for %s is outside %d-%d", def.CloseCode, def.Key, WebSocketCloseCodeMin, WebSocketCloseCodeMax)
		}
	default:
		return fmt.Errorf("invalid socket policy %q for %s", def.Socket, def.Key)
	}
	return nil
}

// validLevel reports whether level is one of the four definition levels.
func validLevel(level LogLevel) bool {
	switch level {
	case LogDebug, LogInfo, LogWarn, LogError:
		return true
	default:
		return false
	}
}
