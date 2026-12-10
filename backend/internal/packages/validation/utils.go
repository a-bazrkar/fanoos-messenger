package validation

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

var (
	indexPattern  = regexp.MustCompile(`\[\d+]`)
	camelBoundary = regexp.MustCompile("([a-z0-9])([A-Z])")
)

func cleanKey(key string) string {
	cleaned := indexPattern.ReplaceAllString(key, "")
	return toSnakeCase(cleaned)
}

func toSnakeCase(s string) string {
	snake := camelBoundary.ReplaceAllString(s, "${1}_${2}")
	return strings.ToLower(snake)
}

func kindOfData(data any) reflect.Kind {
	value := reflect.ValueOf(data)
	kind := value.Kind()
	if kind == reflect.Pointer {
		kind = value.Elem().Kind()
	}
	return kind
}

func validateFuncWrapper(f ValidateFunc) validator.Func {
	return func(fl validator.FieldLevel) bool {
		return f(fl)
	}
}
