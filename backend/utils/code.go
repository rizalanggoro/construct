package utils

import "fmt"

// GenerateCode returns the first unused code in the "PREFIX-001" format.
// exists reports whether a candidate code is already in use.
func GenerateCode(prefix string, exists func(candidate string) bool) string {
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s-%03d", prefix, i)
		if !exists(candidate) {
			return candidate
		}
	}
}
