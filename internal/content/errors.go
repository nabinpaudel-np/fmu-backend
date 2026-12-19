package content

import (
	"regexp"
	"strings"

	"fmu-backend/internal/response"
)

// FieldError is one problem the struct tags can't express, reported with
// the request field name.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// FieldErrors is returned by services for cross-field rules. Handlers map it
// to a 400 with the same {field, message} list the validator produces.
type FieldErrors []FieldError

func (e FieldErrors) Error() string {
	parts := make([]string, len(e))
	for i, fe := range e {
		parts[i] = fe.Field + ": " + fe.Message
	}
	return "invalid request: " + strings.Join(parts, "; ")
}

// Details converts the errors to the API's validation error shape.
func (e FieldErrors) Details() []response.ErrorDetail {
	out := make([]response.ErrorDetail, len(e))
	for i, fe := range e {
		out[i] = response.ErrorDetail{Field: fe.Field, Message: fe.Message}
	}
	return out
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify lower-cases, drops apostrophes and joins words with "-".
func Slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.NewReplacer("'", "", "’", "").Replace(s)
	s = nonSlug.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}
