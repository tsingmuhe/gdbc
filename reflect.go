package gdbc

import (
	"database/sql"
	"reflect"
	"strings"
	"time"
)

var scannerType = reflect.TypeFor[sql.Scanner]()
var timeType = reflect.TypeFor[time.Time]()

type columnField struct {
	Name  string
	Index []int
}

func columnFields(t reflect.Type) ([]columnField, bool) {
	if t == nil {
		return nil, false
	}

	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct || t == timeType || reflect.PointerTo(t).Implements(scannerType) {
		return nil, false
	}

	fields := make([]columnField, 0, t.NumField())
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

		fields = append(fields, columnField{Name: name, Index: []int{i}})
	}

	return fields, true
}

func field(v reflect.Value, index []int) reflect.Value {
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

func pointer(v reflect.Value) any {
	return v.Addr().Interface()
}
