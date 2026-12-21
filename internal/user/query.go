package user

import "fmt"

// Sortable columns match the public scalar fields of the Users model.
var sortableColumns = map[string]string{
	"id":          `"id"`,
	"username":    `"username"`,
	"name":        `"name"`,
	"active":      `"active"`,
	"role":        `"role"`,
	"createdDate": `"createdDate"`,
	"updatedDate": `"updatedDate"`,
}

// OrderClause returns a safe ORDER BY fragment.
// An empty field uses createdDate then id, both ascending, so pages stay stable.
// An explicit field is used alone, with no tie-breaker, matching the Nest helper.
func OrderClause(field string, descending bool) (string, error) {
	if field == "" {
		return `"createdDate" ASC, "id" ASC`, nil
	}
	column, ok := sortableColumns[field]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrInvalidSort, field)
	}
	direction := "ASC"
	if descending {
		direction = "DESC"
	}
	return column + " " + direction, nil
}

// LikeContains builds an ILIKE pattern that treats % and _ as literals.
func LikeContains(value string) string {
	escaped := make([]byte, 0, len(value))
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '\\', '%', '_':
			escaped = append(escaped, '\\', value[i])
		default:
			escaped = append(escaped, value[i])
		}
	}
	return "%" + string(escaped) + "%"
}
