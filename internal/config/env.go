package config

import (
	"fmt"
	"strconv"
	"strings"
)

// env accumulates getenv lookups and validation problems for one Load.
type env struct {
	get      func(string) string
	problems []string
}

func (e *env) need(key string) string {
	value := e.get(key)
	if strings.TrimSpace(value) == "" {
		e.problems = append(e.problems, key+" should not be empty")
		return ""
	}
	return value
}

func (e *env) needInt(key string) int {
	raw := e.need(key)
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		e.problems = append(e.problems, key+" must be an integer number")
		return 0
	}
	return n
}

func (e *env) needBool(key string) bool {
	raw := e.need(key)
	switch raw {
	case "true", "1":
		return true
	case "false", "0":
		return false
	default:
		if raw != "" {
			e.problems = append(e.problems, key+" must be a boolean")
		}
		return false
	}
}

func (e *env) add(problem string) {
	e.problems = append(e.problems, problem)
}

func (e *env) err() error {
	if len(e.problems) == 0 {
		return nil
	}
	return fmt.Errorf("invalid environment:\n- %s", strings.Join(e.problems, "\n- "))
}
