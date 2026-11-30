package volume

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

const testDatabaseName = "musashi_test"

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

	host := get("DB_HOST", "localhost")
	port := get("DB_PORT", "5432")
	user := get("DB_USER", "postgres")
	password := get("DB_PASSWORD", "postgres")
	sslMode := get("DB_SSLMODE", "disable")

	auth := user
	if password != "" {
		auth = user + ":" + url.QueryEscape(password)
	}
	return fmt.Sprintf("postgres://%s@%s:%s/%s?sslmode=%s", auth, host, port, dbName, sslMode)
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
	if err := db.AutoMigrate(&model.Volume{}); err != nil {
		return nil, err
	}
	// Drop the pre-BOQ-removal schema from an existing test database.
	cleanup := []string{
		"DROP TABLE IF EXISTS boq_items CASCADE",
		"ALTER TABLE volumes DROP COLUMN IF EXISTS boq_item_id",
		"DO $$ BEGIN IF to_regclass('rab_items') IS NOT NULL THEN ALTER TABLE rab_items DROP COLUMN IF EXISTS boq_item_id; END IF; END $$",
	}
	for _, stmt := range cleanup {
		if err := db.Exec(stmt).Error; err != nil {
			return nil, err
		}
	}
	return db, nil
}

// openTestDB returns a transaction that is rolled back after the test. Tests
// skip themselves when no test database is reachable, so `go test ./...` stays
// green on machines without Postgres.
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

func createTestVolume(t *testing.T, db *gorm.DB, projectID uint, workItem, unit, group string, plannedVolume float64, description string) domain.Volume {
	t.Helper()
	vol := domain.Volume{
		ProjectID:     projectID,
		Group:         group,
		WorkItem:      workItem,
		Unit:          unit,
		PlannedVolume: plannedVolume,
		Quantity:      1,
		UnitWeight:    1,
		TotalQuantity: 1,
		Description:   description,
	}
	if err := NewRepository().Create(db, &vol); err != nil {
		t.Fatalf("create volume: %v", err)
	}
	return vol
}

func TestVolumeRepository_Find_NoID_ReturnsRequiresIDError(t *testing.T) {
	// Arrange
	repo := NewRepository()

	// Act
	_, err := repo.Find(nil, FindOptions{})

	// Assert
	if !errors.Is(err, ErrFindRequiresID) {
		t.Fatalf("expected ErrFindRequiresID, got %v", err)
	}
}

func TestVolumeRepository_Create_NewVolume_PersistsWithID(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	vol := domain.Volume{ProjectID: 101, WorkItem: "Galian", Unit: "m3", Quantity: 2, UnitWeight: 1, TotalQuantity: 2}

	// Act
	err := NewRepository().Create(db, &vol)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if vol.ID == 0 {
		t.Fatal("expected Create to populate ID")
	}
}

func TestVolumeRepository_Find_ByID_ReturnsExpectedVolume(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	created := createTestVolume(t, db, 102, "Galian", "m3", "Pekerjaan Tanah", 10, "Section 1")

	// Act
	found, err := NewRepository().Find(db, FindOptions{ID: &created.ID})

	// Assert
	if err != nil || found.ID != created.ID || found.Description != "Section 1" || found.WorkItem != "Galian" {
		t.Fatalf("unexpected Find result: %+v, err: %v", found, err)
	}
}

func TestVolumeRepository_Find_WrongProject_ReturnsRecordNotFound(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	created := createTestVolume(t, db, 103, "Galian", "m3", "Pekerjaan Tanah", 10, "Section 1")
	otherProject := uint(999)

	// Act
	_, err := NewRepository().Find(db, FindOptions{ID: &created.ID, ProjectID: &otherProject})

	// Assert
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound, got %v", err)
	}
}

func TestVolumeRepository_Update_ExistingVolume_PersistsChanges(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	created := createTestVolume(t, db, 104, "Galian", "m3", "Pekerjaan Tanah", 10, "Before")
	created.Description = "After"
	created.Quantity = 5

	// Act
	err := repo.Update(db, &created)
	found, findErr := repo.Find(db, FindOptions{ID: &created.ID})

	// Assert
	if err != nil || findErr != nil || found.Description != "After" || found.Quantity != 5 {
		t.Fatalf("unexpected Update result: %+v, err: %v, findErr: %v", found, err, findErr)
	}
}

func TestVolumeRepository_Delete_ExistingVolume_RemovesRecord(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	created := createTestVolume(t, db, 105, "Galian", "m3", "Pekerjaan Tanah", 10, "Section 1")

	// Act
	deleted, err := repo.Delete(db, created.ID)
	_, findErr := repo.Find(db, FindOptions{ID: &created.ID})

	// Assert
	if err != nil || !deleted {
		t.Fatalf("unexpected Delete result: %v, err: %v", deleted, err)
	}
	if !errors.Is(findErr, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound after Delete, got %v", findErr)
	}
}

func TestVolumeRepository_List_ProjectScoped_ReturnsOnlyProjectVolumes(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	createTestVolume(t, db, 106, "Galian", "m3", "Pekerjaan Tanah", 10, "Project 106")
	createTestVolume(t, db, 107, "Pengecoran", "m3", "Pekerjaan Beton", 20, "Project 107")

	// Act
	result, err := repo.List(db, ListOptions{ProjectID: 106})

	// Assert
	if err != nil || len(result) != 1 || result[0].ProjectID != 106 {
		t.Fatalf("unexpected List result: %+v, err: %v", result, err)
	}
}

func TestVolumeRepository_List_KeywordMatchesWorkItemOrDescription_ReturnsMatchingVolumes(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	createTestVolume(t, db, 108, "Galian Tanah", "m3", "Pekerjaan Tanah", 10, "Section 1")
	createTestVolume(t, db, 108, "Pengecoran", "m3", "Pekerjaan Beton", 20, "Galian dalam")

	// Act
	result, err := repo.List(db, ListOptions{ProjectID: 108, Keyword: "galian"})

	// Assert
	if err != nil || len(result) != 2 {
		t.Fatalf("unexpected List result: %+v, err: %v", result, err)
	}
}

func TestVolumeRepository_List_SoftDeletedVolume_ExcludesFromResult(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	created := createTestVolume(t, db, 109, "Galian", "m3", "Pekerjaan Tanah", 10, "Deleted")
	if err := db.Delete(&model.Volume{}, created.ID).Error; err != nil {
		t.Fatalf("soft delete volume: %v", err)
	}

	// Act
	result, err := repo.List(db, ListOptions{ProjectID: 109})

	// Assert
	if err != nil || len(result) != 0 {
		t.Fatalf("expected soft-deleted volume to be excluded, got %+v, err: %v", result, err)
	}
}

func TestVolumeRepository_List_MultipleVolumes_OrdersByCreatedAt(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	earlier := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	later := earlier.Add(time.Hour)
	repo.Create(db, &domain.Volume{
		ProjectID: 110, WorkItem: "First", Unit: "m3", CreatedAt: earlier,
		Quantity: 1, UnitWeight: 1, TotalQuantity: 1,
	})
	repo.Create(db, &domain.Volume{
		ProjectID: 110, WorkItem: "Second", Unit: "m3", CreatedAt: later,
		Quantity: 1, UnitWeight: 1, TotalQuantity: 1,
	})

	// Act
	result, err := repo.List(db, ListOptions{ProjectID: 110})

	// Assert
	if err != nil || len(result) != 2 || result[0].WorkItem != "First" || result[1].WorkItem != "Second" {
		t.Fatalf("unexpected List order: %+v, err: %v", result, err)
	}
}
