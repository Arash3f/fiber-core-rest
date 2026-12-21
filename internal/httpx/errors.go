package httpx

import (
	"errors"
	"time"

	"fiber-core-rest/internal/errx"
	"fiber-core-rest/internal/identity"
	"fiber-core-rest/internal/logx"

	"github.com/gofiber/fiber/v2"
)

const fallbackCode = 9999

type errorBody struct {
	Path               string `json:"path"`
	StatusCode         int    `json:"statusCode"`
	Module             string `json:"module"`
	Code               int    `json:"code"`
	Message            string `json:"message"`
	PersianTranslation string `json:"persianTranslation"`
	Timestamp          string `json:"timestamp"`
	DeveloperMessage   string `json:"developerMessage,omitempty"`
	DebugError         any    `json:"debugError,omitempty"`
}

// ErrorHandler normalizes every error into the Nest response shape.
func ErrorHandler(production bool, logger *logx.Logger, swaggerPath string) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		body := errorBody{
			Path:       c.OriginalURL(),
			StatusCode: fiber.StatusInternalServerError,
			Module:     errx.ModuleApp,
			Code:       fallbackCode,
			Timestamp:  time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		}
		unhandled := false

		var domain *errx.Error
		var framework *errx.Framework
		var validation *ValidationError
		var fiberErr *fiber.Error
		switch {
		case errors.As(err, &domain):
			body.StatusCode = domain.StatusCode
			body.Module = domain.Module
			body.Code = domain.Code
			body.Message = domain.Message
			body.PersianTranslation = domain.PersianTranslation
			body.DeveloperMessage = domain.DeveloperMessage
		case errors.As(err, &framework):
			body.StatusCode = framework.StatusCode
			body.Message = framework.Message
			body.DebugError = framework.Debug
			unhandled = framework.Unhandled
		case errors.As(err, &validation):
			body.StatusCode = fiber.StatusBadRequest
			body.Message = validation.Message
		case errors.As(err, &fiberErr):
			body.StatusCode = fiberErr.Code
			body.Message = fiberErr.Message
		default:
			unhandled = true
			body.Message = "Internal server error"
			body.DebugError = map[string]any{"message": err.Error()}
		}

		userID := ""
		if principal, _ := c.Locals(identity.LocalKey).(*identity.Principal); principal != nil {
			userID = principal.ID
		}
		fields := []any{
			"message", body.Message,
			"path", body.Path,
			"status", body.StatusCode,
			"module", body.Module,
			"code", body.Code,
			"userId", userID,
			"body", logx.Sanitize(c.Body()),
		}
		if unhandled {
			fields = append(fields, "err", err.Error())
		}
		if logx.Natural(body.Module, body.Path, body.Message, body.StatusCode, swaggerPath) {
			logger.Error("http.error", fields...)
		} else {
			logger.Unnatural("http.unnatural_error", fields...)
		}

		if production {
			body.DeveloperMessage = ""
			body.DebugError = nil
			if unhandled {
				body.Message = "Internal server error"
			}
		}
		return c.Status(body.StatusCode).JSON(body)
	}
}
