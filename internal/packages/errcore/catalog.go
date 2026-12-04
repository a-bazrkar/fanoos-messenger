package errcore

import (
	"fmt"
	"reflect"
	"strings"
)

// MustLoad reads each catalog struct, calls every exported method, and installs the registry.
// Each exported method must be func() Definition. The catalog name is the struct type name in lower case.
// A bad or duplicate definition panics. The two reserved internal keys must be present.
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
	keys := reg.Keys()
	out := make([]Definition, len(keys))
	for i, key := range keys {
		out[i], _ = reg.Lookup(key)
	}
	return out
}

// readCatalog calls every exported method. Each one must be func() Definition.
// The catalog name is the struct type name in lower case, used only to reject duplicates.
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
	typ := v.Type()
	name := strings.ToLower(typ.Name())
	if name == "" {
		panic(fmt.Sprintf("errcore: catalog %T has no name", catalog))
	}
	defType := reflect.TypeFor[Definition]()
	var defs []Definition
	for i := 0; i < typ.NumMethod(); i++ {
		method := typ.Method(i)
		bound := v.Method(i)
		bt := bound.Type()
		if bt.NumIn() != 0 || bt.NumOut() != 1 || bt.Out(0) != defType {
			panic(fmt.Sprintf("errcore: catalog %s method %s must be func() Definition", name, method.Name))
		}
		defs = append(defs, bound.Call(nil)[0].Interface().(Definition))
	}
	if len(defs) == 0 {
		panic("errcore: catalog " + name + " has no definitions")
	}
	return name, defs
}
