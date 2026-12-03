// Package httpquery provides reusable HTTP query parsing helpers.
package httpquery

import (
	"strings"

	"github.com/gofiber/fiber/v3"
)

// ParseIncludes reads the repeatable/comma-separated `includes` query param.
// Example: ?includes=workspace&includes=role or ?includes=workspace,role
func ParseIncludes(c fiber.Ctx) []string {
	var includes []string
	seen := make(map[string]bool)

	for _, raw := range c.RequestCtx().QueryArgs().PeekMulti("includes") {
		for _, part := range strings.Split(string(raw), ",") {
			value := strings.TrimSpace(part)
			if value == "" || seen[value] {
				continue
			}
			seen[value] = true
			includes = append(includes, value)
		}
	}
	return includes
}
