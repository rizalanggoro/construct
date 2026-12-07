package ahsp

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// Separate database: other package tests migrate their own tables in parallel.
const testDatabaseName = "construct_test_ahsp"

func readEnvFile(path string) map[string]string {
	values := map[string]string{}
	data, err := os.ReadFile(path)
	if err != nil {
		return values
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			values[strings.TrimSpace(parts[0])] = strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		}
	}
	return values
}

func buildTestDSN(values map[string]string, dbName string) string {
	get := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		if v := values[key]; v != "" {
			return v
		}
		return fallback
	}

	auth := get("DB_USER", "postgres")
	if password := get("DB_PASSWORD", "postgres"); password != "" {
		auth += ":" + url.QueryEscape(password)
	}
	return fmt.Sprintf("postgres://%s@%s:%s/%s?sslmode=%s",
		auth,
		get("DB_HOST", "localhost"),
		get("DB_PORT", "5432"),
		dbName,
		get("DB_SSLMODE", "disable"),
	)
}

var (
	sharedTestDBOnce sync.Once
	sharedTestDB     *gorm.DB
	sharedTestDBErr  error
)

func connectTestDB() (*gorm.DB, error) {
	config := &gorm.Config{
		Logger:      logger.Default.LogMode(logger.Silent),
		PrepareStmt: true,
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		values := readEnvFile("../../.env")
		dsn = buildTestDSN(values, testDatabaseName)

		admin, err := gorm.Open(postgres.Open(buildTestDSN(values, "postgres")), config)
		if err == nil {
			var exists bool
			err = admin.Raw("SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = ?)", testDatabaseName).Scan(&exists).Error
			if err == nil && !exists {
				_ = admin.Exec("CREATE DATABASE " + testDatabaseName).Error
			}
		}
	}

	db, err := gorm.Open(postgres.Open(dsn), config)
	if err != nil {
		return nil, err
	}
	if err := db.Exec("SELECT 1").Error; err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&model.Ahsp{}, &model.AhspItem{}); err != nil {
		return nil, err
	}
	return db, nil
}

// openTestDB returns a transaction that is rolled back after the test. Tests
// skip themselves when no test database is reachable.
func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	sharedTestDBOnce.Do(func() {
		sharedTestDB, sharedTestDBErr = connectTestDB()
	})
	if sharedTestDBErr != nil {
		t.Skipf("skip repo test: test database unavailable: %v", sharedTestDBErr)
	}

	tx := sharedTestDB.Begin()
	if tx.Error != nil {
		t.Fatalf("begin transaction: %v", tx.Error)
	}
	t.Cleanup(func() { _ = tx.Rollback() })
	return tx
}

func strPtr(s string) *string {
	return &s
}

func createTestAhsp(t *testing.T, db *gorm.DB, code string) domain.Ahsp {
	t.Helper()
	a := domain.Ahsp{WorkspaceID: 1, Code: code, WorkItem: "Galian", Unit: "m3"}
	if err := NewRepository().Create(db, &a); err != nil {
		t.Fatalf("create ahsp: %v", err)
	}
	return a
}

func TestAhspRepository_Find_EmptyOptions_ReturnsRequiresIDOrCodeError(t *testing.T) {
	// Arrange
	repo := NewRepository()

	// Act
	_, err := repo.Find(nil, FindOptions{})

	// Assert
	if !errors.Is(err, ErrFindRequiresIDOrCode) {
		t.Fatalf("expected ErrFindRequiresIDOrCode, got %v", err)
	}
}

func TestAhspRepository_Find_ByCode_ReturnsExpectedAhsp(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	created := createTestAhsp(t, db, "AHSP-FIND")

	// Act
	found, err := NewRepository().Find(db, FindOptions{WorkspaceID: 1, Code: strPtr("ahsp-find")})

	// Assert
	if err != nil || found.ID != created.ID {
		t.Fatalf("unexpected Find result: %+v, err: %v", found, err)
	}
}

func TestAhspRepository_Find_ByCodeWithExcludeID_ReturnsNotFound(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	created := createTestAhsp(t, db, "AHSP-EXCLUDE")

	// Act
	_, err := NewRepository().Find(db, FindOptions{WorkspaceID: 1, Code: strPtr("AHSP-EXCLUDE"), ExcludeID: &created.ID})

	// Assert
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound, got %v", err)
	}
}

func TestAhspRepository_CreateItems_NewItems_PersistWithIDs(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	created := createTestAhsp(t, db, "AHSP-ITEMS")
	items := []domain.AhspItem{{Category: domain.CategoryLabor, Description: "Pekerja", Sort: 1}}

	// Act
	err := repo.CreateItems(db, created.ID, items)

	// Assert
	if err != nil || items[0].ID == 0 || items[0].AhspID != created.ID {
		t.Fatalf("unexpected CreateItems result: %+v, err: %v", items, err)
	}
}

func TestAhspRepository_FindWithItems_WithItems_ReturnsOrderedItems(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	created := createTestAhsp(t, db, "AHSP-ORDER")
	items := []domain.AhspItem{
		{Category: domain.CategoryLabor, Description: "Second", Sort: 2},
		{Category: domain.CategoryLabor, Description: "First", Sort: 1},
	}
	if err := repo.CreateItems(db, created.ID, items); err != nil {
		t.Fatalf("create items: %v", err)
	}

	// Act
	found, err := repo.FindWithItems(db, created.ID, 1)

	// Assert
	if err != nil || len(found.Items) != 2 {
		t.Fatalf("unexpected FindWithItems result: %+v, err: %v", found, err)
	}
	if found.Items[0].Description != "First" {
		t.Fatalf("expected items ordered by sort, got %q first", found.Items[0].Description)
	}
}

func TestAhspRepository_ReplaceItems_ExistingItems_ReplacesSet(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	created := createTestAhsp(t, db, "AHSP-REPLACE")
	original := []domain.AhspItem{{Category: domain.CategoryLabor, Description: "Old", Sort: 1}}
	if err := repo.CreateItems(db, created.ID, original); err != nil {
		t.Fatalf("create items: %v", err)
	}
	replacement := []domain.AhspItem{{Category: domain.CategoryMaterials, Description: "New", Sort: 1}}

	// Act
	err := repo.ReplaceItems(db, created.ID, replacement)

	// Assert
	found, findErr := repo.FindWithItems(db, created.ID, 1)
	if err != nil || findErr != nil || len(found.Items) != 1 || found.Items[0].Description != "New" {
		t.Fatalf("unexpected ReplaceItems result: %+v, err: %v, findErr: %v", found, err, findErr)
	}
}

func TestAhspRepository_Update_ExistingAhsp_PersistsCode(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	created := createTestAhsp(t, db, "AHSP-UPDATE")
	created.Code = "AHSP-UPDATED"

	// Act
	err := repo.Update(db, &created)

	// Assert
	found, findErr := repo.Find(db, FindOptions{WorkspaceID: 1, ID: &created.ID})
	if err != nil || findErr != nil || found.Code != "AHSP-UPDATED" {
		t.Fatalf("unexpected Update result: %+v, err: %v, findErr: %v", found, err, findErr)
	}
}

func TestAhspRepository_List_KeywordFiltersRows(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	createTestAhsp(t, db, "AHSP-LIST-A")
	createTestAhsp(t, db, "OTHER-B")

	// Act
	result, err := repo.List(db, ListOptions{WorkspaceID: 1, Keyword: "list"})

	// Assert
	if err != nil || len(result) != 1 || result[0].Code != "AHSP-LIST-A" {
		t.Fatalf("unexpected List result: %+v, err: %v", result, err)
	}
}

func TestAhspRepository_Delete_ExistingAhsp_RemovesRecord(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	created := createTestAhsp(t, db, "AHSP-DELETE")

	// Act
	deleted, err := repo.Delete(db, created.ID, 1)
	_, findErr := repo.Find(db, FindOptions{WorkspaceID: 1, ID: &created.ID})

	// Assert
	if err != nil || !deleted || !errors.Is(findErr, gorm.ErrRecordNotFound) {
		t.Fatalf("unexpected Delete result: %v, err: %v, findErr: %v", deleted, err, findErr)
	}
}
