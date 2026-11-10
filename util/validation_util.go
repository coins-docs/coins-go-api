package util

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/coins-docs/coins-go-api/exception"
)

// Validate validates a struct using the "validate" tag
// Supports "required" validation rule
func Validate(obj interface{}) error {
	if obj == nil {
		return nil
	}

	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil
	}

	t := v.Type()
	var violations []string

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)
		tag := field.Tag.Get("validate")

		if tag == "" {
			continue
		}

		rules := strings.Split(tag, ",")
		for _, rule := range rules {
			rule = strings.TrimSpace(rule)
			if rule == "required" {
				if isZeroValue(fieldValue) {
					jsonTag := field.Tag.Get("json")
					fieldName := field.Name
					if jsonTag != "" {
						parts := strings.Split(jsonTag, ",")
						if parts[0] != "" {
							fieldName = parts[0]
						}
					}
					violations = append(violations, fmt.Sprintf("%s: is required", fieldName))
				}
			}
		}
	}

	if len(violations) > 0 {
		return exception.NewCoinsApiExceptionMsg("Validation failed: " + strings.Join(violations, ", "))
	}

	return nil
}

// isZeroValue checks if a reflect.Value is the zero value for its type
func isZeroValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}
