package errcore

import (
	"fmt"
	"regexp"
	"sync/atomic"
)

// categoryNamePattern is the public category label: uppercase words and underscores.
var categoryNamePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// Category is one class of error. The application builds each value with NewCategory
// and registers the set before definitions are loaded.
type Category struct {
	categoryName              string
	httpStatus                int
	websocketCloseCode        int
	logLevel                  LogLevel
	rateLimitEnabled          bool
	maskAsInternalServerError bool
}

// NewCategory binds a category name to an HTTP status, a WebSocket close code, and a log level.
// websocketCloseCode is the private-use code (4000–4999) CloseSocket copies onto a definition.
func NewCategory(categoryName string, httpStatus int, websocketCloseCode int, logLevel LogLevel) Category {
	return Category{
		categoryName:       categoryName,
		httpStatus:         httpStatus,
		websocketCloseCode: websocketCloseCode,
		logLevel:           logLevel,
	}
}

// WithRateLimit marks the category so a retry policy other than SendNone fills
// retry_after_ms from the limiter that rejected the call.
func (category Category) WithRateLimit() Category {
	category.rateLimitEnabled = true
	return category
}

// WithInternalServerError marks the category so the client receives the
// registered internal.unexpected_error definition. Logs keep the original error.
func (category Category) WithInternalServerError() Category {
	category.maskAsInternalServerError = true
	return category
}

// Name is the label written on the log line.
func (category Category) Name() string { return category.categoryName }

// Status is the HTTP status bound at construction.
func (category Category) Status() int { return category.httpStatus }

// CloseCode is the WebSocket close code bound at construction.
func (category Category) CloseCode() int { return category.websocketCloseCode }

// Level is the log level bound at construction.
func (category Category) Level() LogLevel { return category.logLevel }

// HasRateLimit reports whether this category fills retry_after_ms from a limiter.
func (category Category) HasRateLimit() bool { return category.rateLimitEnabled }

// HasInternalServerError reports whether client responses in this category are
// replaced by the registered internal.unexpected_error definition.
func (category Category) HasInternalServerError() bool {
	return category.maskAsInternalServerError
}

// checkCategory reports a name, status, close code, or log level that cannot be registered.
func checkCategory(category Category) error {
	if !categoryNamePattern.MatchString(category.categoryName) {
		return fmt.Errorf("invalid name %q", category.categoryName)
	}
	if category.httpStatus < HTTPStatusMin || category.httpStatus > HTTPStatusMax {
		return fmt.Errorf("http status %d for %s", category.httpStatus, category.categoryName)
	}
	if category.websocketCloseCode < WebSocketCloseCodeMin || category.websocketCloseCode > WebSocketCloseCodeMax {
		return fmt.Errorf("close code %d for %s is outside %d-%d", category.websocketCloseCode, category.categoryName, WebSocketCloseCodeMin, WebSocketCloseCodeMax)
	}
	if !validLevel(category.logLevel) {
		return fmt.Errorf("invalid log level %q for %s", category.logLevel, category.categoryName)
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
	for _, category := range categories {
		if err := checkCategory(category); err != nil {
			panic(fmt.Errorf("errcore: category: %w", err))
		}
		if _, ok := byName[category.categoryName]; ok {
			panic("errcore: duplicate category " + category.categoryName)
		}
		byName[category.categoryName] = category
	}
	categorySet.Store(&categoryTable{byName: byName})
}

// RegisteredCategory reports whether category is one of the categories installed by MustRegisterCategories.
func RegisteredCategory(category Category) bool {
	table := categorySet.Load()
	if table == nil {
		return false
	}
	got, ok := table.byName[category.categoryName]
	return ok && got == category
}
