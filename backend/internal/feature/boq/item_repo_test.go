package boq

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

	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

// Separate database: the volume repo tests migrate boq_items and volumes too,
// and Go runs package tests in parallel.
const testDatabaseName = "musashi_test_boq"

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
	if err := db.AutoMigrate(&model.BoqItem{}, &model.Volume{}); err != nil {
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

func createTestItem(t *testing.T, db *gorm.DB, projectID uint, workItem, group string) domain.BoqItem {
	t.Helper()
	item := domain.BoqItem{ProjectID: projectID, WorkItem: workItem, Unit: "m3", Group: group}
	if err := NewItemRepository().Create(db, &item); err != nil {
		t.Fatalf("create boq item: %v", err)
	}
	return item
}

func TestItemRepository_Find_NoID_ReturnsRequiresIDError(t *testing.T) {
	// Arrange
	repo := NewItemRepository()

	// Act
	_, err := repo.Find(nil, FindOptions{})

	// Assert
	if !errors.Is(err, ErrFindRequiresID) {
		t.Fatalf("expected ErrFindRequiresID, got %v", err)
	}
}

func TestItemRepository_Create_NewItem_PersistsWithID(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	item := domain.BoqItem{ProjectID: 201, WorkItem: "Galian", Unit: "m3"}

	// Act
	err := NewItemRepository().Create(db, &item)

	// Assert
	if err != nil || item.ID == 0 {
		t.Fatalf("unexpected Create result: %+v, err: %v", item, err)
	}
}

func TestItemRepository_Find_ByID_ReturnsExpectedItem(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	created := createTestItem(t, db, 202, "Galian", "Pekerjaan Tanah")

	// Act
	found, err := NewItemRepository().Find(db, FindOptions{ID: &created.ID})

	// Assert
	if err != nil || found.WorkItem != "Galian" || found.Group != "Pekerjaan Tanah" {
		t.Fatalf("unexpected Find result: %+v, err: %v", found, err)
	}
}

func TestItemRepository_Find_WrongProject_ReturnsNotFound(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	created := createTestItem(t, db, 203, "Galian", "Pekerjaan Tanah")
	otherProject := uint(999)

	// Act
	_, err := NewItemRepository().Find(db, FindOptions{ID: &created.ID, ProjectID: &otherProject})

	// Assert
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound, got %v", err)
	}
}

func TestItemRepository_List_IDsProvided_ReturnsOnlyMatches(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	first := createTestItem(t, db, 204, "Galian", "Tanah")
	createTestItem(t, db, 204, "Pengecoran", "Beton")

	// Act
	result, err := NewItemRepository().List(db, ListOptions{IDs: []uint{first.ID}})

	// Assert
	if err != nil || len(result) != 1 || result[0].ID != first.ID {
		t.Fatalf("unexpected List result: %+v, err: %v", result, err)
	}
}

func TestItemRepository_List_ProjectIDProvided_ReturnsOnlyProjectItems(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	createTestItem(t, db, 205, "Galian", "Tanah")
	createTestItem(t, db, 206, "Pengecoran", "Beton")

	// Act
	result, err := NewItemRepository().List(db, ListOptions{ProjectID: 205})

	// Assert
	if err != nil || len(result) != 1 || result[0].ProjectID != 205 {
		t.Fatalf("unexpected List result: %+v, err: %v", result, err)
	}
}

func TestItemRepository_Update_ExistingItem_PersistsGroup(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewItemRepository()
	created := createTestItem(t, db, 207, "Galian", "Tanah")
	created.Group = "Pekerjaan Struktur"

	// Act
	err := repo.Update(db, &created)
	found, findErr := repo.Find(db, FindOptions{ID: &created.ID})

	// Assert
	if err != nil || findErr != nil || found.Group != "Pekerjaan Struktur" {
		t.Fatalf("unexpected Update result: %+v, err: %v, findErr: %v", found, err, findErr)
	}
}

func TestItemRepository_Delete_ExistingItem_RemovesRecord(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewItemRepository()
	created := createTestItem(t, db, 208, "Galian", "Tanah")

	// Act
	deleted, err := repo.Delete(db, created.ID)
	_, findErr := repo.Find(db, FindOptions{ID: &created.ID})

	// Assert
	if err != nil || !deleted || !errors.Is(findErr, gorm.ErrRecordNotFound) {
		t.Fatalf("unexpected Delete result: %v, err: %v, findErr: %v", deleted, err, findErr)
	}
}
