package errcore

import (
	"fmt"
	"reflect"
	"strings"
)

// MustLoad reads each catalog struct, calls every exported method that returns a Definition, and installs the registry.
// The catalog name is the struct type name in lower case. A bad or duplicate definition panics.
func MustLoad(catalogs ...any) {
	defs := make([]Definition, 0)
	seen := make(map[string]struct{}, len(catalogs))
	for _, catalog := range catalogs {
		name, group := readCatalog(catalog)
		if _, ok := seen[name]; ok {
			panic("errcore: duplicate catalog " + name)
		}
		seen[name] = struct{}{}
		defs = append(defs, group...)
	}
	for _, def := range defs {
		if !RegisteredCategory(def.Category) {
			panic(fmt.Sprintf("errcore: category %s is not registered", def.Category.Name()))
		}
	}
	reg, err := NewRegistry(defs)
	if err != nil {
		panic(err)
	}
	SetDefault(reg)
}

// Definitions returns a copy of the definitions in the process registry.
func Definitions() []Definition {
	reg := defaultRegistry.Load()
	if reg == nil {
		return nil
	}
	codes := reg.Codes()
	out := make([]Definition, len(codes))
	for i, code := range codes {
		out[i], _ = reg.Lookup(code)
	}
	return out
}

func readCatalog(catalog any) (string, []Definition) {
	if catalog == nil {
		panic("errcore: nil catalog")
	}
	v := reflect.ValueOf(catalog)
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			panic("errcore: nil catalog")
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		panic(fmt.Sprintf("errcore: catalog %T is not a struct", catalog))
	}
	name := strings.ToLower(v.Type().Name())
	if name == "" {
		panic(fmt.Sprintf("errcore: catalog %T has no name", catalog))
	}
	defType := reflect.TypeFor[Definition]()
	var defs []Definition
	for i := 0; i < v.NumMethod(); i++ {
		method := v.Method(i)
		mt := method.Type()
		if mt.NumIn() != 0 || mt.NumOut() != 1 || mt.Out(0) != defType {
			continue
		}
		defs = append(defs, method.Call(nil)[0].Interface().(Definition))
	}
	if len(defs) == 0 {
		panic("errcore: catalog " + name + " has no definitions")
	}
	return name, defs
}
