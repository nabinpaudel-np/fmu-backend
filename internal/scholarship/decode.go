package scholarship

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"sort"
	"time"

	"fmu-backend/internal/response"
)

// NullableTime is a timestamp in a request body that can be cleared. An RFC
// 3339 value sets it; "" decodes to the zero value, which means "no date".
//
// On PATCH the field is a *NullableTime, so it has three states: left out or
// null (pointer stays nil, column untouched), "" (non-nil, Valid false, column
// set to NULL), or a timestamp (non-nil, Valid true).
type NullableTime struct {
	Time  time.Time
	Valid bool
}

// errBadTimestamp is returned for a value that is neither "" nor RFC 3339.
var errBadTimestamp = errors.New(`must be a timestamp like 2027-01-15T17:00:00Z, or "" to clear it`)

func (t *NullableTime) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*t = NullableTime{}
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return errBadTimestamp
	}
	if s == "" {
		*t = NullableTime{}
		return nil
	}
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return errBadTimestamp
	}
	*t = NullableTime{Time: v, Valid: true}
	return nil
}

func (t NullableTime) MarshalJSON() ([]byte, error) {
	if !t.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(t.Time)
}

// Ptr returns the time, or nil when it is unset.
func (t NullableTime) Ptr() *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

// nullableTimeOf wraps an optional time (used by the CSV import).
func nullableTimeOf(t *time.Time) NullableTime {
	if t == nil {
		return NullableTime{}
	}
	return NullableTime{Time: *t, Valid: true}
}

// sqlValue is the value to bind for a timestamptz column: nil writes NULL.
func (t NullableTime) sqlValue() any {
	if !t.Valid {
		return nil
	}
	return t.Time
}

// maxBodyBytes caps a create/update body.
const maxBodyBytes = 2 << 20

// decodeBody decodes a JSON request body into dst. When it fails, it returns
// the problem as field errors, naming the JSON key that could not be read
// wherever that can be worked out, so the admin form can show the message
// next to the field.
func decodeBody(r *http.Request, dst any) []response.ErrorDetail {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes+1))
	if err != nil {
		return []response.ErrorDetail{{Field: "body", Message: "could not read the request body"}}
	}
	if len(body) > maxBodyBytes {
		return []response.ErrorDetail{{Field: "body", Message: fmt.Sprintf("request body is larger than %d bytes", maxBodyBytes)}}
	}
	return decodeJSON(body, dst)
}

func decodeJSON(body []byte, dst any) []response.ErrorDetail {
	err := json.Unmarshal(body, dst)
	if err == nil {
		return nil
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) || errors.Is(err, io.ErrUnexpectedEOF) || len(bytes.TrimSpace(body)) == 0 {
		return []response.ErrorDetail{{Field: "body", Message: "request body is not valid JSON"}}
	}

	// Decode each top-level key on its own to find every one that fails.
	// encoding/json stops at the first bad field, and errors from a custom
	// UnmarshalJSON (the dates) carry no field name at all.
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return []response.ErrorDetail{{Field: "body", Message: "request body must be a JSON object"}}
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	typ := reflect.TypeOf(dst).Elem()
	var details []response.ErrorDetail
	for _, k := range keys {
		one, _ := json.Marshal(map[string]json.RawMessage{k: fields[k]})
		if ferr := json.Unmarshal(one, reflect.New(typ).Interface()); ferr != nil {
			details = append(details, response.ErrorDetail{Field: fieldName(k, ferr), Message: decodeMessage(ferr)})
		}
	}
	if len(details) == 0 {
		details = []response.ErrorDetail{{Field: "body", Message: "invalid request body"}}
	}
	return details
}

// fieldName prefers the full path from a type error ("coverage.status") over
// the top-level key.
func fieldName(key string, err error) string {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) && typeErr.Field != "" {
		return typeErr.Field
	}
	return key
}

func decodeMessage(err error) string {
	if errors.Is(err, errBadTimestamp) {
		return errBadTimestamp.Error()
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return fmt.Sprintf("must be %s, not %s", jsonKind(typeErr.Type), typeErr.Value)
	}
	return "has an invalid value"
}

// jsonKind names a Go type the way a JSON client thinks of it.
func jsonKind(t reflect.Type) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "true or false"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "a whole number"
	case reflect.Float32, reflect.Float64:
		return "a number"
	case reflect.Slice, reflect.Array:
		return "a list"
	case reflect.Struct, reflect.Map:
		return "an object"
	}
	return "a different type"
}
