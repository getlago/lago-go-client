package apiv2

import (
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"time"
)

// Query holds cursor pagination, filters, and supported relationship expansions.
// Arrays become repeated bracketed keys; nested maps use bracket notation.
type Query map[string]any

func (q Query) values() (url.Values, error) {
	result := url.Values{}
	for key, value := range q {
		if err := appendQuery(result, key, reflect.ValueOf(value)); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func appendQuery(result url.Values, key string, value reflect.Value) error {
	if !value.IsValid() {
		return nil
	}
	if value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		if value.IsNil() {
			return nil
		}
		return appendQuery(result, key, value.Elem())
	}
	if optional, ok := value.Interface().(interface{ queryValue() any }); ok {
		return appendQuery(result, key, reflect.ValueOf(optional.queryValue()))
	}
	if instant, ok := value.Interface().(time.Time); ok {
		result.Add(key, instant.Format(time.RFC3339Nano))
		return nil
	}
	switch value.Kind() {
	case reflect.Map:
		if value.Type().Key().Kind() != reflect.String {
			return fmt.Errorf("query map keys must be strings")
		}
		for _, name := range value.MapKeys() {
			if err := appendQuery(result, key+"["+name.String()+"]", value.MapIndex(name)); err != nil {
				return err
			}
		}
	case reflect.Array, reflect.Slice:
		if !strings.HasSuffix(key, "[]") {
			key += "[]"
		}
		for i := 0; i < value.Len(); i++ {
			if err := appendQuery(result, key, value.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Struct, reflect.Func, reflect.Chan, reflect.Complex64, reflect.Complex128:
		return fmt.Errorf("unsupported query value for %s: %s", key, value.Type())
	default:
		result.Add(key, fmt.Sprint(value.Interface()))
	}
	return nil
}
