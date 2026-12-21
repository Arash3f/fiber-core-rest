package logx

import "strings"

// Natural reports whether an error is routine noise (auth 401s, root and Swagger 404s).
func Natural(module, path, message string, status int, swaggerPath string) bool {
	path = strings.Split(path, "?")[0]
	if path == "" {
		path = "/"
	}
	if module == "AuthModule" && status == 401 {
		return true
	}
	if status == 404 && (path == "/" || message == "Cannot GET /") {
		return true
	}
	prefix := "/" + strings.Trim(swaggerPath, "/")
	if status == 404 && (strings.HasPrefix(path, prefix) || strings.Contains(message, prefix)) {
		return true
	}
	return false
}
