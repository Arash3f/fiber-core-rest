package errx

import "net/http"

// ModuleApp is the Nest fallback module name for non-domain HTTP failures.
const ModuleApp = "AppModule"

// Error is a domain failure with a stable (module, code) pair.
// Code restarts at 1 inside each module; it is not globally unique.
type Error struct {
	Code               int
	StatusCode         int
	Module             string
	Message            string
	PersianTranslation string
	DeveloperMessage   string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// Is matches another domain error with the same module and code.
// Copies made by WithDeveloper still match the original sentinel.
func (e *Error) Is(target error) bool {
	other, ok := target.(*Error)
	if !ok || e == nil || other == nil {
		return false
	}
	return e.Module == other.Module && e.Code == other.Code
}

// WithDeveloper returns a copy that carries extra context for non-production responses.
func (e *Error) WithDeveloper(message string) *Error {
	clone := *e
	clone.DeveloperMessage = message
	return &clone
}

// New builds a domain error sentinel for a module.
func New(module string, code, status int, message, persian string) *Error {
	return &Error{
		Module:             module,
		Code:               code,
		StatusCode:         status,
		Message:            message,
		PersianTranslation: persian,
	}
}

// Framework is a non-domain HTTP failure (validation, 404, 429, 500).
// Code 9999 and AppModule match the Nest exception filter fallback.
type Framework struct {
	StatusCode int
	Message    string
	Debug      any
	Unhandled  bool
}

func (e *Framework) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func Validation(message string) *Framework {
	return &Framework{StatusCode: http.StatusBadRequest, Message: message}
}

func NotFound(message string) *Framework {
	return &Framework{StatusCode: http.StatusNotFound, Message: message}
}

func TooManyRequests() *Framework {
	return &Framework{StatusCode: http.StatusTooManyRequests, Message: "Too Many Requests"}
}

func ServiceUnavailable(debug any) *Framework {
	return &Framework{StatusCode: http.StatusServiceUnavailable, Message: "Service Unavailable", Debug: debug}
}
