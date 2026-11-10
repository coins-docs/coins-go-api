package util

import (
	"fmt"
	"net/url"
	"reflect"
	"sort"
	"strings"
)

// UrlBuilder provides efficient URL building with sorted parameters for signature consistency
type UrlBuilder struct {
	baseURL    string
	parameters map[string]string
}

// NewUrlBuilder creates a new URL builder with the given base URL
func NewUrlBuilder(baseURL string) *UrlBuilder {
	return &UrlBuilder{
		baseURL:    baseURL,
		parameters: make(map[string]string),
	}
}

// AddParameter adds a parameter to the URL builder
func (u *UrlBuilder) AddParameter(name string, value interface{}) *UrlBuilder {
	if value == nil {
		return u
	}
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return u
		}
		value = v.Elem().Interface()
	}
	u.parameters[name] = fmt.Sprintf("%v", value)
	return u
}

// AddParameterIf adds a parameter only if the condition is true
func (u *UrlBuilder) AddParameterIf(condition bool, name string, value interface{}) *UrlBuilder {
	if !condition || value == nil {
		return u
	}
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return u
		}
		value = v.Elem().Interface()
	}
	u.parameters[name] = fmt.Sprintf("%v", value)
	return u
}

// AddParameters adds multiple parameters from a map
func (u *UrlBuilder) AddParameters(params map[string]interface{}) *UrlBuilder {
	for key, value := range params {
		u.AddParameter(key, value)
	}
	return u
}

// Build builds the complete URL with all parameters (URL-encoded values)
func (u *UrlBuilder) Build() string {
	if len(u.parameters) == 0 {
		return u.baseURL
	}

	keys := u.sortedKeys()
	var parts []string
	for _, key := range keys {
		parts = append(parts, key+"="+url.QueryEscape(u.parameters[key]))
	}

	return u.baseURL + "?" + strings.Join(parts, "&")
}

// BuildQueryString builds query string only (without base URL, no URL encoding for signature)
func (u *UrlBuilder) BuildQueryString() string {
	if len(u.parameters) == 0 {
		return ""
	}

	keys := u.sortedKeys()
	var parts []string
	for _, key := range keys {
		parts = append(parts, key+"="+u.parameters[key])
	}

	return strings.Join(parts, "&")
}

// GetParameters returns a copy of the sorted parameters map
func (u *UrlBuilder) GetParameters() map[string]string {
	result := make(map[string]string)
	for k, v := range u.parameters {
		result[k] = v
	}
	return result
}

// ClearParameters clears all parameters
func (u *UrlBuilder) ClearParameters() *UrlBuilder {
	u.parameters = make(map[string]string)
	return u
}

// sortedKeys returns parameter keys in sorted order (consistent with Java TreeMap)
func (u *UrlBuilder) sortedKeys() []string {
	keys := make([]string, 0, len(u.parameters))
	for k := range u.parameters {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
