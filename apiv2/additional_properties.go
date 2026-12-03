package apiv2

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

func jsonFields(value any) map[string]bool {
	t := reflect.TypeOf(value)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	fields := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if name != "" && name != "-" {
			fields[name] = true
		}
	}
	return fields
}

func decodeAdditional(data []byte, target any, forbidden ...string) (map[string]json.RawMessage, error) {
	if err := decodeJSON(data, target); err != nil {
		return nil, err
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, err
	}
	for _, key := range forbidden {
		if _, ok := values[key]; ok {
			return nil, fmt.Errorf("%s is not supported", key)
		}
	}
	for key := range jsonFields(target) {
		delete(values, key)
	}
	return values, nil
}

func encodeAdditional(value any, additional map[string]json.RawMessage, forbidden ...string) ([]byte, error) {
	for _, key := range forbidden {
		if _, ok := additional[key]; ok {
			return nil, fmt.Errorf("%s is not supported", key)
		}
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, err
	}
	fields := jsonFields(value)
	for key, item := range additional {
		if fields[key] {
			return nil, fmt.Errorf("additional property %s conflicts with a declared field", key)
		}
		values[key] = item
	}
	return json.Marshal(values)
}
