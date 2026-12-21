package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"fiber-core-rest/internal/errx"

	"github.com/gofiber/fiber/v2"
)

// ValidationError is a 400 whose message is safe to show the client.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(messages ...string) error {
	if len(messages) == 0 {
		return nil
	}
	return &ValidationError{Message: strings.Join(messages, ", ")}
}

// Decode reads a single JSON object, rejects unknown fields, and leaves dst populated.
// An empty body decodes as {}.
func Decode(c *fiber.Ctx, dst any) error {
	body := bytes.TrimSpace(c.Body())
	if len(body) == 0 {
		body = []byte("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return &ValidationError{Message: humanizeJSON(err)}
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return &ValidationError{Message: "Request body must be a single JSON value"}
	}
	return nil
}

func humanizeJSON(err error) string {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		field := typeErr.Field
		if field == "" {
			field = "body"
		}
		return fmt.Sprintf("%s must be a %s", field, jsonKind(typeErr.Type.Kind().String()))
	}
	msg := err.Error()
	const prefix = `json: unknown field "`
	if strings.HasPrefix(msg, prefix) {
		field := strings.TrimSuffix(strings.TrimPrefix(msg, prefix), `"`)
		return "property " + field + " should not exist"
	}
	if strings.Contains(msg, "unexpected EOF") || strings.Contains(msg, "invalid character") {
		return "Invalid JSON body"
	}
	return "Invalid JSON body"
}

func jsonKind(kind string) string {
	switch kind {
	case "string":
		return "string"
	case "bool":
		return "boolean"
	case "slice":
		return "array"
	case "map", "struct":
		return "object"
	default:
		return "number"
	}
}

// RequireString reports a class-validator style message when the field is missing or null.
func RequireString(name string, value *string) string {
	if value == nil {
		return name + " must be a string"
	}
	return ""
}

// MaxStringLength rejects overly long strings (e.g. login password Argon2 DoS).
func MaxStringLength(name string, value *string, max int) string {
	if value == nil || len(*value) <= max {
		return ""
	}
	return fmt.Sprintf("%s must be shorter than or equal to %d characters", name, max)
}

// PasswordLength enforces the shared 8–128 bound.
func PasswordLength(name string, value *string, min, max int) string {
	if value == nil {
		return name + " must be a string"
	}
	if len(*value) < min {
		return fmt.Sprintf("%s must be longer than or equal to %d characters", name, min)
	}
	if len(*value) > max {
		return fmt.Sprintf("%s must be shorter than or equal to %d characters", name, max)
	}
	return ""
}

// Collect returns one validation error, or nil when every message is empty.
func Collect(messages ...string) error {
	var kept []string
	for _, message := range messages {
		if message != "" {
			kept = append(kept, message)
		}
	}
	return invalid(kept...)
}

// AsValidation unwraps a validation error.
func AsValidation(err error) (*ValidationError, bool) {
	var target *ValidationError
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}

// AsApp unwraps a domain error.
func AsApp(err error) (*errx.Error, bool) {
	var target *errx.Error
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}
