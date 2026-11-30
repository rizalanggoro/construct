package utils

import "testing"

func TestGenerateCode_NoExistingCodes_ReturnsFirstCandidate(t *testing.T) {
	got := GenerateCode("GRP", func(string) bool { return false })

	if got != "GRP-001" {
		t.Fatalf("expected GRP-001, got %q", got)
	}
}

func TestGenerateCode_ExistingCodes_ReturnsFirstAvailableCandidate(t *testing.T) {
	used := map[string]bool{"GRP-001": true, "GRP-002": true}

	got := GenerateCode("GRP", func(candidate string) bool { return used[candidate] })

	if got != "GRP-003" {
		t.Fatalf("expected GRP-003, got %q", got)
	}
}
