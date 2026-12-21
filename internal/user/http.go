package user

import (
	"strconv"
	"strings"

	"fiber-core-rest/internal/config"
	"fiber-core-rest/internal/httpx"
	"fiber-core-rest/internal/identity"

	"github.com/gofiber/fiber/v2"
)

const defaultTake = 10

func principalID(c *fiber.Ctx) string {
	principal, _ := c.Locals(identity.LocalKey).(*identity.Principal)
	if principal == nil {
		return ""
	}
	return principal.ID
}

func validateCreate(body createInput) error {
	roleMsg := ""
	if body.Role == nil {
		roleMsg = "role must be one of the following values: Admin, Member"
	} else if !ValidRole(*body.Role) {
		roleMsg = "role must be one of the following values: Admin, Member"
	}
	return httpx.Collect(
		httpx.RequireString("name", body.Name),
		httpx.RequireString("username", body.Username),
		httpx.PasswordLength("password", body.Password, config.PasswordMinLength, config.PasswordMaxLength),
		roleMsg,
	)
}

func validateUpdate(body updateUserInput) error {
	messages := make([]string, 0, 3)
	if body.Where == nil {
		messages = append(messages, "where should not be empty")
	} else if body.Where.ID == nil || !ValidID(*body.Where.ID) {
		messages = append(messages, "where.id must be a UUID")
	}
	if body.Data == nil {
		messages = append(messages, "data should not be empty")
	} else if body.Data.Role != nil && !ValidRole(*body.Data.Role) {
		messages = append(messages, "data.role must be one of the following values: Admin, Member")
	}
	return httpx.Collect(messages...)
}

func parseListQuery(c *fiber.Ctx) (ListFilter, error) {
	allowed := map[string]struct{}{
		"id": {}, "username": {}, "name": {}, "role": {}, "active": {},
		"take": {}, "skip": {}, "sortField": {}, "sortDescending": {},
	}
	for key := range c.Queries() {
		if _, ok := allowed[key]; !ok {
			return ListFilter{}, &httpx.ValidationError{Message: "property " + key + " should not exist"}
		}
	}
	filter := ListFilter{Take: defaultTake, Skip: 0, SortDescending: true}
	var messages []string
	if raw, ok := query(c, "id"); ok {
		if !ValidID(raw) {
			messages = append(messages, "id must be a UUID")
		} else {
			filter.ID = &raw
		}
	}
	if raw, ok := query(c, "username"); ok {
		filter.Username = &raw
	}
	if raw, ok := query(c, "name"); ok {
		filter.Name = &raw
	}
	if raw, ok := query(c, "role"); ok {
		if !ValidRole(raw) {
			messages = append(messages, "role must be one of the following values: Admin, Member")
		} else {
			filter.Role = &raw
		}
	}
	if raw, ok := query(c, "active"); ok {
		value, err := parseBool(raw)
		if err != nil {
			messages = append(messages, "active must be a boolean")
		} else {
			filter.Active = &value
		}
	}
	if raw, ok := query(c, "take"); ok {
		n, err := parseBoundedInt(raw, 0, 200)
		if err != nil {
			messages = append(messages, "take must be a number between 0 and 200")
		} else {
			filter.Take = n
		}
	}
	if raw, ok := query(c, "skip"); ok {
		n, err := parseMinInt(raw, 0)
		if err != nil {
			messages = append(messages, "skip must be a number conforming to the specified constraints")
		} else {
			filter.Skip = n
		}
	}
	if raw, ok := query(c, "sortField"); ok && raw != "" {
		filter.SortField = raw
	}
	if raw, ok := query(c, "sortDescending"); ok {
		value, err := parseBool(raw)
		if err != nil {
			messages = append(messages, "sortDescending must be a boolean")
		} else {
			filter.SortDescending = value
		}
	}
	if err := httpx.Collect(messages...); err != nil {
		return ListFilter{}, err
	}
	return filter, nil
}

func query(c *fiber.Ctx, key string) (string, bool) {
	if _, ok := c.Queries()[key]; !ok {
		return "", false
	}
	return c.Query(key), true
}

func parseBool(raw string) (bool, error) {
	switch raw {
	case "true", "1":
		return true, nil
	case "false", "0":
		return false, nil
	default:
		return false, strconv.ErrSyntax
	}
}

func parseBoundedInt(raw string, min, max int) (int, error) {
	if strings.ContainsAny(raw, ".eE") {
		return 0, strconv.ErrSyntax
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < min || n > max {
		return 0, strconv.ErrSyntax
	}
	return n, nil
}

func parseMinInt(raw string, min int) (int, error) {
	if strings.ContainsAny(raw, ".eE") {
		return 0, strconv.ErrSyntax
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < min {
		return 0, strconv.ErrSyntax
	}
	return n, nil
}
