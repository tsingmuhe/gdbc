package gdbc

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
)

type fieldInfo struct {
	fields map[string][]int
}

func (f *fieldInfo) matchIndexes(columns []string) ([][]int, error) {
	indexes := make([][]int, len(columns))

	for i, column := range columns {
		if index, ok := f.fields[column]; ok {
			indexes[i] = index
			continue
		}

		return nil, fmt.Errorf("sql: expected %d destination arguments in Scan, column %s not found", len(columns), column)
	}

	return indexes, nil
}

var lookupFieldInfoCache sync.Map // map[reflect.Type]*fieldInfo

func lookupFieldInfo(t reflect.Type) *fieldInfo {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if v, ok := lookupFieldInfoCache.Load(t); ok {
		return v.(*fieldInfo)
	}

	info := makeFieldInfo(t)

	v, _ := lookupFieldInfoCache.LoadOrStore(t, info)
	return v.(*fieldInfo)
}

var scannerInterface = reflect.TypeFor[sql.Scanner]()
var timeType = reflect.TypeFor[time.Time]()

func makeFieldInfo(t reflect.Type) *fieldInfo {
	if t.Kind() != reflect.Struct || t == timeType || reflect.PointerTo(t).Implements(scannerInterface) {
		return &fieldInfo{}
	}

	fields := make(map[string][]int, t.NumField())
	for f := range t.Fields() {
		if !f.IsExported() || f.Anonymous {
			continue
		}

		tag, _, _ := strings.Cut(f.Tag.Get("db"), ",")
		if tag == "-" {
			continue
		}

		column := tag
		if column == "" {
			column = strings.ToLower(f.Name)
		}

		fields[column] = f.Index
	}

	return &fieldInfo{fields: fields}
}
