package rbac

import (
	"fmt"
	"strings"
)

func (s *Store) rewritePlaceholders(q string) string {
	if s.driver != "postgres" {
		return q
	}

	i := 1
	for strings.Contains(q, "?") {
		q = strings.Replace(q, "?", fmt.Sprintf("$%d", i), 1)
		i++
	}
	return q
}
