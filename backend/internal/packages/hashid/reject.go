package hashid

import (
	"errors"
	"reflect"
)

func (ID[K]) isID() {}

var idType = reflect.TypeOf((*interface{ isID() })(nil)).Elem()

func isID(t reflect.Type) bool {
	return t.Kind() == reflect.Int64 && t.Implements(idType)
}

// IsInvalid reports whether err came from decoding a public id.
func IsInvalid(err error) bool {
	return errors.Is(err, ErrInvalid)
}

// RejectZero reports ErrInvalid when a non-pointer ID field is still zero after binding.
// A nil pointer ID is optional. Models loaded from the database are not passed here.
func RejectZero(dst any) error {
	return rejectZero(reflect.ValueOf(dst))
}

func rejectZero(v reflect.Value) error {
	if !v.IsValid() {
		return nil
	}
	if isID(v.Type()) {
		if v.Int() == 0 {
			return ErrInvalid
		}
		return nil
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		return rejectZero(v.Elem())
	case reflect.Struct:
		t := v.Type()
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() && !f.Anonymous {
				continue
			}
			if err := rejectZero(v.Field(i)); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if err := rejectZero(v.Index(i)); err != nil {
				return err
			}
		}
	}
	return nil
}
