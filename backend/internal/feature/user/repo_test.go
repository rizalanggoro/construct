package user

import (
	"errors"
	"testing"
)

func TestUserRepository_Find_NeitherIDNorEmail_ReturnsError(t *testing.T) {
	// Arrange
	repo := NewRepository()

	// Act
	_, err := repo.Find(nil, FindOptions{})

	// Assert
	if !errors.Is(err, ErrFindRequiresIDOrEmail) {
		t.Fatalf("expected ErrFindRequiresIDOrEmail, got %v", err)
	}
}

func TestUserRepository_Find_IDAndEmailProvided_ReturnsError(t *testing.T) {
	// Arrange
	repo := NewRepository()
	id := uint(1)
	email := "admin@construct.local"

	// Act
	_, err := repo.Find(nil, FindOptions{ID: &id, Email: &email})

	// Assert
	if !errors.Is(err, ErrFindAmbiguousUser) {
		t.Fatalf("expected ErrFindAmbiguousUser, got %v", err)
	}
}
