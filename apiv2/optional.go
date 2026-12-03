package apiv2

import (
	"bytes"
	"encoding/json"
)

// Optional distinguishes an omitted request field from an explicit null or value.
// Its zero value is omitted from fields tagged with json:",omitzero".
type Optional[T any] struct {
	value T
	set   bool
	null  bool
}

func Value[T any](value T) Optional[T] { return Optional[T]{value: value, set: true} }
func Null[T any]() Optional[T]         { return Optional[T]{set: true, null: true} }
func (o Optional[T]) IsZero() bool     { return !o.set }
func (o Optional[T]) IsSet() bool      { return o.set }
func (o Optional[T]) IsNull() bool     { return o.set && o.null }
func (o Optional[T]) Get() (T, bool)   { return o.value, o.set && !o.null }
func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.set || o.null {
		return []byte("null"), nil
	}
	return json.Marshal(o.value)
}
func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	var value T
	null := bytes.Equal(bytes.TrimSpace(data), []byte("null"))
	if !null {
		if err := decodeJSON(data, &value); err != nil {
			return err
		}
	}
	*o = Optional[T]{value: value, set: true, null: null}
	return nil
}

func (o Optional[T]) queryValue() any {
	if !o.set || o.null {
		return nil
	}
	return o.value
}
