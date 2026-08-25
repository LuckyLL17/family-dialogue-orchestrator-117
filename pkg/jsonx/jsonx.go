package jsonx

import (
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"unicode"
)

// Marshal converts Go structs to JSON while keeping map keys intact. The API
// uses snake_case names even when domain structs intentionally stay free of
// transport tags, which keeps persistence and browser contracts independent.
func Marshal(value any) ([]byte, error) {
	normalized := normalize(reflect.ValueOf(value))
	return json.Marshal(normalized)
}

// Encode writes one JSON document and is the response boundary used by HTTP.
func Encode(w io.Writer, value any) error {
	data, err := Marshal(value)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = w.Write(data)
	return err
}

func normalize(value reflect.Value) any {
	if !value.IsValid() {
		return nil
	}
	for value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		value = value.Elem()
	}
	if value.Type().PkgPath() == "time" && value.Type().Name() == "Time" {
		return value.Interface()
	}
	switch value.Kind() {
	case reflect.Struct:
		return normalizeStruct(value)
	case reflect.Map:
		return normalizeMap(value)
	case reflect.Slice, reflect.Array:
		items := make([]any, value.Len())
		for index := range items {
			items[index] = normalize(value.Index(index))
		}
		return items
	default:
		return value.Interface()
	}
}

func normalizeStruct(value reflect.Value) map[string]any {
	result := make(map[string]any, value.NumField())
	typeInfo := value.Type()
	for index := 0; index < value.NumField(); index++ {
		field := typeInfo.Field(index)
		if field.PkgPath != "" {
			continue
		}
		name := field.Name
		if tag := field.Tag.Get("json"); tag != "" {
			name = strings.Split(tag, ",")[0]
			if name == "-" {
				continue
			}
		}
		if name == field.Name {
			name = snake(name)
		}
		result[name] = normalize(value.Field(index))
	}
	return result
}

func normalizeMap(value reflect.Value) map[string]any {
	result := make(map[string]any, value.Len())
	for _, key := range value.MapKeys() {
		if key.Kind() != reflect.String {
			continue
		}
		result[key.String()] = normalize(value.MapIndex(key))
	}
	return result
}

func snake(value string) string {
	var out strings.Builder
	for index, char := range value {
		if unicode.IsUpper(char) {
			if index > 0 {
				out.WriteByte('_')
			}
			out.WriteRune(unicode.ToLower(char))
			continue
		}
		out.WriteRune(char)
	}
	return out.String()
}
