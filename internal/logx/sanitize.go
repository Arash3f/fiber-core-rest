package logx

import (
	"bytes"
	"encoding/json"
	"strings"
)

const maxLogChars = 8000

var sensitive = map[string]struct{}{
	"password": {}, "currentpassword": {}, "newpassword": {}, "passwordhash": {},
	"refreshtoken": {}, "refreshtokenhash": {}, "accesstoken": {}, "token": {},
	"secret": {}, "authorization": {},
}

// Sanitize redacts secret keys and truncates large payloads before they hit a log file.
func Sanitize(body []byte) any {
	if len(body) == 0 {
		return nil
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return map[string]any{"omitted": true, "originalLength": len(body)}
	}
	redacted := redact(value)
	encoded, err := json.Marshal(redacted)
	if err != nil || len(encoded) <= maxLogChars {
		return redacted
	}
	return map[string]any{
		"truncated":      true,
		"preview":        string(encoded[:maxLogChars]) + "…",
		"originalLength": len(encoded),
	}
}

func redact(value any) any {
	switch typed := value.(type) {
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = redact(item)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, child := range typed {
			if _, ok := sensitive[strings.ToLower(key)]; ok {
				out[key] = "[REDACTED]"
				continue
			}
			out[key] = redact(child)
		}
		return out
	default:
		return value
	}
}

// ContainsNUL reports whether raw request text contains a NUL byte.
func ContainsNUL(b []byte) bool {
	return bytes.IndexByte(b, 0) >= 0
}
