package errcore

import (
	"fmt"
	"regexp"
	"sync/atomic"
)

// categoryName is the public category label: uppercase words and underscores.
var categoryName = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// Category is one class of error. The application builds each value with NewCategory
// and registers the set before definitions are loaded.
type Category struct {
	name                string
	status              int
	closeCode           int
	level               LogLevel
	rateLimit           bool
	internalServerError bool
}

// NewCategory binds a category name to an HTTP status, a WebSocket close code, and a log level.
// closeCode is the private-use code (4000–4999) CloseSocket copies onto a definition.
func NewCategory(name string, status int, closeCode int, level LogLevel) Category {
	return Category{name: name, status: status, closeCode: closeCode, level: level}
}

// WithRateLimit marks the category so a retry policy other than SendNone fills
// retry_after_ms from the limiter that rejected the call.
func (c Category) WithRateLimit() Category {
	c.rateLimit = true
	return c
}

// WithInternalServerError marks the category so the client receives the
// registered internal.unexpected_error definition. Logs keep the original error.
func (c Category) WithInternalServerError() Category {
	c.internalServerError = true
	return c
}

// Name is the label written on the log line.
func (c Category) Name() string { return c.name }

// Status is the HTTP status bound at construction.
func (c Category) Status() int { return c.status }

// CloseCode is the WebSocket close code bound at construction.
func (c Category) CloseCode() int { return c.closeCode }

// Level is the log level bound at construction.
func (c Category) Level() LogLevel { return c.level }

// HasRateLimit reports whether this category fills retry_after_ms from a limiter.
func (c Category) HasRateLimit() bool { return c.rateLimit }

// HasInternalServerError reports whether client responses in this category are
// replaced by the registered internal.unexpected_error definition.
func (c Category) HasInternalServerError() bool { return c.internalServerError }

// checkCategory reports a name, status, close code, or log level that cannot be registered.
func checkCategory(c Category) error {
	if !categoryName.MatchString(c.name) {
		return fmt.Errorf("invalid name %q", c.name)
	}
	if c.status < 400 || c.status > 599 {
		return fmt.Errorf("http status %d for %s", c.status, c.name)
	}
	if c.closeCode < 4000 || c.closeCode > 4999 {
		return fmt.Errorf("close code %d for %s is outside 4000-4999", c.closeCode, c.name)
	}
	if !validLevel(c.level) {
		return fmt.Errorf("invalid log level %q for %s", c.level, c.name)
	}
	return nil
}

type categoryTable struct {
	byName map[string]Category
}

var categorySet atomic.Pointer[categoryTable]

// MustRegisterCategories installs the only categories definitions may use.
// A duplicate name, an empty set, or an invalid category panics.
func MustRegisterCategories(categories ...Category) {
	if len(categories) == 0 {
		panic("errcore: no categories")
	}
	byName := make(map[string]Category, len(categories))
	for _, c := range categories {
		if err := checkCategory(c); err != nil {
			panic(fmt.Errorf("errcore: category: %w", err))
		}
		if _, ok := byName[c.name]; ok {
			panic("errcore: duplicate category " + c.name)
		}
		byName[c.name] = c
	}
	categorySet.Store(&categoryTable{byName: byName})
}

// RegisteredCategory reports whether c is one of the categories installed by MustRegisterCategories.
func RegisteredCategory(c Category) bool {
	table := categorySet.Load()
	if table == nil {
		return false
	}
	got, ok := table.byName[c.name]
	return ok && got == c
}
