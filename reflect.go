package gdbc

import (
	"database/sql"
	"reflect"
	"strings"
	"sync"
	"time"
)

var scannerInterface = reflect.TypeFor[sql.Scanner]()
var timeType = reflect.TypeFor[time.Time]()
var rawBytesType = reflect.TypeFor[sql.RawBytes]()

func isRawBytesType(t reflect.Type) bool {
	if t == rawBytesType {
		return true
	}

	return false
}

func isScannable(t reflect.Type) bool {
	if t.Kind() != reflect.Struct {
		return true
	}

	if t == timeType || reflect.PointerTo(t).Implements(scannerInterface) {
		return true
	}

	return false
}

func indirectType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	reflect.Indirect(reflect.New(t))
	return t
}

var structFieldCache sync.Map

func structFields(t reflect.Type) map[string][]int {
	if t.Kind() != reflect.Struct {
		return nil
	}

	if cached, ok := structFieldCache.Load(t); ok {
		return cached.(map[string][]int)
	}

	v := buildStructFields(t)
	actual, _ := structFieldCache.LoadOrStore(t, v)

	return actual.(map[string][]int)
}

func buildStructFields(t reflect.Type) map[string][]int {
	fields := make(map[string][]int, t.NumField())

	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)

		if !f.IsExported() || f.Anonymous {
			continue
		}

		tag, _, _ := strings.Cut(f.Tag.Get("db"), ",")
		if tag == "-" {
			continue
		}

		name := tag
		if name == "" {
			name = f.Name
		}

		fields[name] = []int{i}
	}

	return fields
}

func fieldByIndex(v reflect.Value, index []int) reflect.Value {
	for i, x := range index {
		if i > 0 && v.Kind() == reflect.Pointer {
			if v.IsNil() {
				v.Set(reflect.New(v.Type().Elem()))
			}
			v = v.Elem()
		}
		v = v.Field(x)
	}

	return v
}
