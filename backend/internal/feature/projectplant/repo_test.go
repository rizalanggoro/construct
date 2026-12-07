package projectplant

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

const testDatabaseName = "construct_test"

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
	for _, column := range []string{
		"progress_ppt",
		"progress_drawing",
		"progress_rab",
		"progress_vendor",
		"progress_spb",
		"progress_pr",
		"progress_ringi",
		"progress_po",
		"progress_construction",
		"progress_bast",
	} {
		stmt := fmt.Sprintf(`
			DO $$
			BEGIN
				IF EXISTS (
					SELECT 1 FROM information_schema.columns
					WHERE table_name = 'projects' AND column_name = '%[1]s' AND data_type = 'text'
				) THEN
					EXECUTE 'ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_%[1]s_check';
					EXECUTE 'ALTER TABLE projects ALTER COLUMN %[1]s DROP DEFAULT';
					EXECUTE 'ALTER TABLE projects ALTER COLUMN %[1]s TYPE boolean USING %[1]s = ''done''';
					EXECUTE 'ALTER TABLE projects ALTER COLUMN %[1]s SET DEFAULT false';
				END IF;
			END $$;
		`, column)
		if err := db.Exec(stmt).Error; err != nil {
			return nil, err
		}
	}
	if err := db.AutoMigrate(&model.ProjectPlant{}, &model.Project{}); err != nil {
		return nil, err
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

func createTestPlant(t *testing.T, db *gorm.DB, code, name string) domain.ProjectPlantRecord {
	t.Helper()
	plant := domain.ProjectPlantRecord{Code: code, Name: name}
	if err := NewRepository().Create(db, &plant); err != nil {
		t.Fatal(err)
	}
	return plant
}

func createTestProject(t *testing.T, db *gorm.DB, name, plant string) model.Project {
	t.Helper()
	project := model.Project{
		Name:    name,
		Section: "EHS",
		Plant:   plant,
		Status:  domain.ProjectStatusPlanning,
	}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project
}

func stringPtr(value string) *string {
	return &value
}

func TestProjectPlantRepository_Find_EmptyOptions_ReturnsRequiresIDOrCodeError(t *testing.T) {
	// Arrange
	repo := NewRepository()

	// Act
	_, err := repo.Find(nil, FindOptions{})

	// Assert
	if !errors.Is(err, ErrFindRequiresIDOrCode) {
		t.Fatalf("expected ErrFindRequiresIDOrCode, got %v", err)
	}
}

func TestProjectPlantRepository_Find_IdAndCodeProvided_ReturnsAmbiguousError(t *testing.T) {
	// Arrange
	repo := NewRepository()
	id, code := uint(1), "Cikarang"

	// Act
	_, err := repo.Find(nil, FindOptions{ID: &id, Code: &code})

	// Assert
	if !errors.Is(err, ErrFindAmbiguous) {
		t.Fatalf("expected ErrFindAmbiguous, got %v", err)
	}
}

func TestProjectPlantRepository_Create_NewPlant_PersistsWithID(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	plant := domain.ProjectPlantRecord{Code: "Cikarang", Name: "Cikarang Plant"}

	// Act
	err := NewRepository().Create(db, &plant)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if plant.ID == 0 {
		t.Fatal("expected Create to populate ID")
	}
}

func TestProjectPlantRepository_Find_ByID_ReturnsExpectedPlant(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	created := createTestPlant(t, db, "Cikarang", "Cikarang Plant")

	// Act
	found, err := NewRepository().Find(db, FindOptions{ID: &created.ID})

	// Assert
	if err != nil || found.Code != "Cikarang" || found.Name != "Cikarang Plant" {
		t.Fatalf("unexpected Find result: %+v, err: %v", found, err)
	}
}

func TestProjectPlantRepository_Find_ByCode_ReturnsExpectedPlant(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	created := createTestPlant(t, db, "Cikarang", "Cikarang Plant")

	// Act
	found, err := NewRepository().Find(db, FindOptions{Code: stringPtr("cikarang")})

	// Assert
	if err != nil || found.ID != created.ID {
		t.Fatalf("unexpected Find result: %+v, err: %v", found, err)
	}
}

func TestProjectPlantRepository_Find_ByCodeWithExcludeID_ReturnsNotFound(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	created := createTestPlant(t, db, "Cikarang", "Cikarang Plant")

	// Act
	_, err := NewRepository().Find(db, FindOptions{
		Code:      stringPtr("Cikarang"),
		ExcludeID: &created.ID,
	})

	// Assert
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound, got %v", err)
	}
}

func TestProjectPlantRepository_Update_ExistingPlant_PersistsChanges(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	created := createTestPlant(t, db, "Cikarang", "Cikarang Plant")
	created.Code = "Karawang"
	created.Name = "Karawang Plant"

	// Act
	err := repo.Update(db, &created)
	found, findErr := repo.Find(db, FindOptions{ID: &created.ID})

	// Assert
	if err != nil || findErr != nil || found.Code != "Karawang" || found.Name != "Karawang Plant" {
		t.Fatalf("unexpected Update result: %+v, err: %v, findErr: %v", found, err, findErr)
	}
}

func TestProjectPlantRepository_Delete_ExistingPlant_RemovesRecord(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	created := createTestPlant(t, db, "Cikarang", "Cikarang Plant")

	// Act
	deleted, err := repo.Delete(db, created.ID, 0)
	_, findErr := repo.Find(db, FindOptions{ID: &created.ID})

	// Assert
	if err != nil || !deleted {
		t.Fatalf("unexpected Delete result: %v, err: %v", deleted, err)
	}
	if !errors.Is(findErr, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound after Delete, got %v", findErr)
	}
}

func TestProjectPlantRepository_List_KeywordProvided_ReturnsMatchingPlant(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	createTestPlant(t, db, "B", "Beta")
	createTestPlant(t, db, "A", "Alpha")

	// Act
	result, err := repo.List(db, ListOptions{Keyword: "alpha"})

	// Assert
	if err != nil || len(result) != 1 || result[0].Code != "A" {
		t.Fatalf("unexpected List result: %+v, err: %v", result, err)
	}
}

func TestProjectPlantRepository_List_SortByCodeDescending_ReturnsDescendingOrder(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	createTestPlant(t, db, "A", "Alpha")
	createTestPlant(t, db, "B", "Beta")

	// Act
	result, err := repo.List(db, ListOptions{SortBy: "code", SortDir: "desc"})

	// Assert
	if err != nil || len(result) < 2 || result[0].Code != "B" {
		t.Fatalf("unexpected List result: %+v, err: %v", result, err)
	}
}

func TestProjectPlantRepository_List_InvalidSortBy_FallsBackToCodeAscending(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	repo := NewRepository()
	createTestPlant(t, db, "B", "Beta")
	createTestPlant(t, db, "A", "Alpha")

	// Act
	result, err := repo.List(db, ListOptions{SortBy: "unknown"})

	// Assert
	if err != nil || len(result) < 2 || result[0].Code != "A" {
		t.Fatalf("unexpected List result: %+v, err: %v", result, err)
	}
}

func TestProjectPlantRepository_CountReferences_SoftDeletedProject_ExcludesFromCount(t *testing.T) {
	// Arrange
	db := openTestDB(t)
	createTestProject(t, db, "Active One", "TestPlantRef")
	createTestProject(t, db, "Active Two", "TestPlantRef")
	deleted := createTestProject(t, db, "Deleted", "TestPlantRef")
	if err := db.Delete(&deleted).Error; err != nil {
		t.Fatalf("soft delete project: %v", err)
	}

	// Act
	count, err := NewRepository().CountReferences(db, 0, "testplantref")

	// Assert
	if err != nil || count != 2 {
		t.Fatalf("expected 2 references, got %d, err: %v", count, err)
	}
}

func TestProjectPlantRepository_CountReferences_NoProjects_ReturnsZero(t *testing.T) {
	// Arrange
	db := openTestDB(t)

	// Act
	count, err := NewRepository().CountReferences(db, 0, "TestPlantNoRef")

	// Assert
	if err != nil || count != 0 {
		t.Fatalf("expected 0 references, got %d, err: %v", count, err)
	}
}
