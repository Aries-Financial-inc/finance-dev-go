// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"encoding/json"
	"reflect"
	"strings"
	"sync"
)

// Extra holds JSON fields that a model does not declare. Fields the server
// adds in future are kept when decoding and written back when encoding, so
// models stay forward compatible. Extra never overrides a declared field.
type Extra map[string]any

var knownFieldsCache sync.Map // reflect.Type -> map[string]struct{}

// knownFields returns the JSON names of the declared fields of struct type t.
func knownFields(t reflect.Type) map[string]struct{} {
	if cached, ok := knownFieldsCache.Load(t); ok {
		return cached.(map[string]struct{})
	}
	names := make(map[string]struct{}, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			continue
		}
		if name == "" {
			name = field.Name
		}
		names[name] = struct{}{}
	}
	knownFieldsCache.Store(t, names)
	return names
}

// decodeWithExtra unmarshals data into target, a pointer to a struct without
// custom JSON methods, and returns the fields that target does not declare.
func decodeWithExtra(data []byte, target any) (Extra, error) {
	if err := json.Unmarshal(data, target); err != nil {
		return nil, err
	}
	var all map[string]any
	if err := json.Unmarshal(data, &all); err != nil || len(all) == 0 {
		return nil, nil
	}
	known := knownFields(reflect.TypeOf(target).Elem())
	var extra Extra
	for key, value := range all {
		if _, ok := known[key]; ok {
			continue
		}
		if extra == nil {
			extra = Extra{}
		}
		extra[key] = value
	}
	return extra, nil
}

// encodeWithExtra marshals source, a struct without custom JSON methods, and
// adds the extra fields that source does not declare.
func encodeWithExtra(source any, extra Extra) ([]byte, error) {
	encoded, err := json.Marshal(source)
	if err != nil || len(extra) == 0 {
		return encoded, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return nil, err
	}
	known := knownFields(reflect.TypeOf(source))
	for key, value := range extra {
		if _, ok := known[key]; ok {
			continue
		}
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		fields[key] = raw
	}
	return json.Marshal(fields)
}

// toGeneric converts a value to its JSON-equivalent maps, slices and scalars.
func toGeneric(value any) (any, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var generic any
	err = json.Unmarshal(encoded, &generic)
	return generic, err
}
