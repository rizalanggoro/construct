package seeder

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// SeedParams controls database seeding.
type SeedParams struct {
	DB            *gorm.DB
	IsDev         bool
	AdminEmail    string
	AdminPassword string
}

// Seed populates the database with data extracted from
// docs/Renovasi Beton Bertulang.xlsx. Idempotent: existing rows are kept.
// The administrator comes from SeedParams; demo manager/member accounts are
// only created when IsDev is true.
func Seed(params SeedParams) error {
	slog.Info("starting database seeder...")

	db := params.DB

	if err := seedAdmin(db, params.AdminEmail, params.AdminPassword); err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}

	if !params.IsDev {
		slog.Info("development seed data skipped (APP_ENV is not development)")
		return nil
	}

	if err := seedWorkspace(db); err != nil {
		return fmt.Errorf("seed workspace: %w", err)
	}

	if err := seedUnitPriceCategories(db); err != nil {
		return fmt.Errorf("seed unit price categories: %w", err)
	}

	if err := seedDevUsers(db); err != nil {
		return fmt.Errorf("seed dev users: %w", err)
	}

	if err := seedGroups(db); err != nil {
		return fmt.Errorf("seed groups: %w", err)
	}

	if err := seedProjectSections(db); err != nil {
		return fmt.Errorf("seed project sections: %w", err)
	}
	if err := seedProjectPlants(db); err != nil {
		return fmt.Errorf("seed project plants: %w", err)
	}

	upMap, err := seedUnitPrices(db)
	if err != nil {
		return fmt.Errorf("seed unit prices: %w", err)
	}

	ahspMap, err := seedAhsps(db, upMap)
	if err != nil {
		return fmt.Errorf("seed ahsps: %w", err)
	}

	if err := seedProject(db, ahspMap); err != nil {
		return fmt.Errorf("seed project: %w", err)
	}

	slog.Info("database seeding completed successfully")
	return nil
}

const defaultWorkspaceID uint = 1

func f(v float64) *float64 { return &v }

// seedWorkspace creates the default tenant used by seed data.
// Idempotent: an existing workspace is kept.
func seedWorkspace(db *gorm.DB) error {
	var workspace model.Workspace
	err := db.Where("id = ? AND deleted_at IS NULL", defaultWorkspaceID).First(&workspace).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		workspace = model.Workspace{Name: "PT Construct"}
		workspace.ID = defaultWorkspaceID
		if err := db.Create(&workspace).Error; err != nil {
			return err
		}
		slog.Info("seeded workspace", "id", workspace.ID, "name", workspace.Name)
	} else if err != nil {
		return err
	}
	return nil
}

// seedAdmin creates the global administrator from the environment. It is
// skipped when SEED_ADMIN_EMAIL or SEED_ADMIN_PASSWORD is not set.
// Idempotent: an existing email is kept so a changed password is not overwritten.
func seedAdmin(db *gorm.DB, email, password string) error {
	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		slog.Warn("skipping admin seed: SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD must be set")
		return nil
	}

	var existing model.User
	err := db.Where("lower(email) = lower(?) AND deleted_at IS NULL", email).First(&existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := model.User{
		Email:        email,
		Name:         "Administrator",
		PasswordHash: string(hash),
		Role:         domain.RoleAdmin,
	}
	if err := db.Create(&user).Error; err != nil {
		return err
	}
	slog.Info("seeded admin", "email", user.Email)
	return nil
}

// devSeedUser is a non-admin demo account. These are only created in
// development and always belong to the default workspace.
type devSeedUser struct {
	Email    string
	Name     string
	Password string
	Role     domain.UserRole
}

var devSeedUsers = []devSeedUser{
	{
		Email:    "manager@construct.local",
		Name:     "Workspace Manager",
		Password: "admin123",
		Role:     domain.RoleManager,
	},
	{
		Email:    "staff@construct.local",
		Name:     "Staff Estimator",
		Password: "staff123",
		Role:     domain.RoleMember,
	},
	{
		Email:    "staff2@construct.local",
		Name:     "Staff Estimator 2",
		Password: "staff123",
		Role:     domain.RoleMember,
	},
	{
		Email:    "staff3@construct.local",
		Name:     "Staff Estimator 3",
		Password: "staff123",
		Role:     domain.RoleMember,
	},
}

// seedDevUsers creates the demo accounts in the default workspace. It is only
// called in development. Idempotent: an existing email is kept as-is.
func seedDevUsers(db *gorm.DB) error {
	workspaceID := defaultWorkspaceID
	for _, seed := range devSeedUsers {
		var existing model.User
		err := db.Where("lower(email) = lower(?) AND deleted_at IS NULL", seed.Email).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(seed.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user := model.User{
			Email:        seed.Email,
			Name:         seed.Name,
			PasswordHash: string(hash),
			Role:         seed.Role,
			WorkspaceID:  &workspaceID,
		}
		if err := db.Create(&user).Error; err != nil {
			return err
		}
		slog.Info("seeded dev user", "email", user.Email, "role", user.Role)
	}
	return nil
}

func seedGroups(db *gorm.DB) error {
	groups := []model.Group{
		{WorkspaceID: defaultWorkspaceID, Code: "A", Name: "Pekerjaan Persiapan"},
		{WorkspaceID: defaultWorkspaceID, Code: "B", Name: "Pekerjaan Struktur"},
	}
	for _, g := range groups {
		var existing model.Group
		err := db.Where("workspace_id = ? AND lower(code) = lower(?)", defaultWorkspaceID, g.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&g).Error; err != nil {
				return err
			}
			slog.Info("seeded group", "code", g.Code, "name", g.Name)
		} else if err != nil {
			return err
		}
	}
	return nil
}

func seedUnitPriceCategories(db *gorm.DB) error {
	categories := []model.UnitPriceCategory{
		{WorkspaceID: defaultWorkspaceID, Code: string(domain.CategoryLabor), Name: "Labor", CodePrefix: "LBR"},
		{WorkspaceID: defaultWorkspaceID, Code: string(domain.CategoryMaterials), Name: "Materials", CodePrefix: "MTR"},
		{WorkspaceID: defaultWorkspaceID, Code: string(domain.CategoryEquipment), Name: "Equipment", CodePrefix: "EQP"},
		{WorkspaceID: defaultWorkspaceID, Code: string(domain.CategoryOther), Name: "Other", CodePrefix: "OTH"},
	}
	for _, c := range categories {
		var existing model.UnitPriceCategory
		err := db.Where("workspace_id = ? AND lower(code) = lower(?)", defaultWorkspaceID, c.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&c).Error; err != nil {
				return err
			}
			slog.Info("seeded unit price category", "code", c.Code, "name", c.Name)
		} else if err != nil {
			return err
		}
	}
	return nil
}

func seedProjectSections(db *gorm.DB) error {
	sections := []model.ProjectSection{
		{WorkspaceID: defaultWorkspaceID, Code: "GA Building", Name: "GA Building"},
		{WorkspaceID: defaultWorkspaceID, Code: "EHS", Name: "EHS"},
		{WorkspaceID: defaultWorkspaceID, Code: "Wellfare", Name: "Wellfare"},
	}
	for _, s := range sections {
		var existing model.ProjectSection
		err := db.Where("workspace_id = ? AND lower(code) = lower(?)", defaultWorkspaceID, s.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&s).Error; err != nil {
				return err
			}
			slog.Info("seeded project section", "code", s.Code, "name", s.Name)
		} else if err != nil {
			return err
		}
	}
	return nil
}

func seedProjectPlants(db *gorm.DB) error {
	plants := []model.ProjectPlant{
		{WorkspaceID: defaultWorkspaceID, Code: "Cikarang", Name: "Cikarang"},
		{WorkspaceID: defaultWorkspaceID, Code: "Karawang", Name: "Karawang"},
	}
	for _, p := range plants {
		var existing model.ProjectPlant
		err := db.Where("workspace_id = ? AND lower(code) = lower(?)", defaultWorkspaceID, p.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&p).Error; err != nil {
				return err
			}
			slog.Info("seeded project plant", "code", p.Code, "name", p.Name)
		} else if err != nil {
			return err
		}
	}
	return nil
}

func seedUnitPrices(db *gorm.DB) (map[string]model.UnitPrice, error) {
	result := make(map[string]model.UnitPrice)
	for _, seed := range unitPriceSeeds {
		var existing model.UnitPrice
		err := db.Where("workspace_id = ? AND lower(code) = lower(?) AND deleted_at IS NULL", defaultWorkspaceID, seed.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			item := model.UnitPrice{
				WorkspaceID: defaultWorkspaceID,
				Code:        seed.Code,
				Category:    seed.Category,
				WorkItem:    seed.WorkItem,
				Unit:        seed.Unit,
				UnitPrice:   seed.Price,
				Note:        "Diekstrak dari Renovasi Beton Bertulang.xlsx",
			}
			if err := db.Create(&item).Error; err != nil {
				return nil, err
			}
			result[seed.Code] = item
		} else if err != nil {
			return nil, err
		} else {
			result[seed.Code] = existing
		}
	}
	return result, nil
}

func seedAhsps(db *gorm.DB, upMap map[string]model.UnitPrice) (map[string]model.Ahsp, error) {
	byWorkItem := make(map[string]model.UnitPrice)
	for _, up := range upMap {
		key := strings.ToLower(up.WorkItem) + "|" + strings.ToLower(up.Unit)
		byWorkItem[key] = up
	}

	result := make(map[string]model.Ahsp)
	for _, seed := range ahspSeeds {
		var existing model.Ahsp
		err := db.Where("workspace_id = ? AND lower(code) = lower(?) AND deleted_at IS NULL", defaultWorkspaceID, seed.Code).First(&existing).Error
		if err == nil {
			result[seed.Code] = existing
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		var totalLabor, totalMaterial, totalEquipment, totalCost int64
		items := make([]model.AhspItem, 0, len(seed.Items))
		for i, it := range seed.Items {
			up, ok := upMap[it.Code]
			if !ok {
				up = byWorkItem[strings.ToLower(it.Description)+"|"+strings.ToLower(it.Unit)]
			}
			unitPrice := it.UnitPrice
			if unitPrice == 0 && up.ID != 0 {
				unitPrice = up.UnitPrice
			}
			var upID *uint
			if ok || up.ID != 0 {
				upID = &up.ID
			}
			cost := int64(math.Round(it.Coefficient * float64(unitPrice)))
			totalCost += cost
			switch it.Category {
			case domain.CategoryLabor:
				totalLabor += cost
			case domain.CategoryMaterials:
				totalMaterial += cost
			case domain.CategoryEquipment:
				totalEquipment += cost
			}
			items = append(items, model.AhspItem{
				Category:    it.Category,
				Sort:        i + 1,
				Description: it.Description,
				Code:        it.Code,
				Unit:        it.Unit,
				Coefficient: it.Coefficient,
				UnitPrice:   unitPrice,
				Cost:        cost,
				UnitPriceID: upID,
			})
		}

		overhead := int64(math.Round(seed.OverheadProfitPct / 100.0 * float64(totalCost)))
		ahsp := model.Ahsp{
			WorkspaceID:       defaultWorkspaceID,
			Code:              seed.Code,
			WorkItem:          seed.WorkItem,
			Unit:              seed.Unit,
			OverheadProfitPct: seed.OverheadProfitPct,
			TotalLabor:        totalLabor,
			TotalMaterial:     totalMaterial,
			TotalEquipment:    totalEquipment,
			TotalCost:         totalCost,
			UnitPriceOfWork:   totalCost + overhead,
			Note:              "Diekstrak dari Renovasi Beton Bertulang.xlsx",
			Items:             items,
		}
		if err := db.Create(&ahsp).Error; err != nil {
			return nil, err
		}
		result[ahsp.Code] = ahsp
		slog.Info("seeded ahsp", "code", ahsp.Code, "unitPrice", ahsp.UnitPriceOfWork)
	}

	return result, nil
}

func seedProject(db *gorm.DB, ahspMap map[string]model.Ahsp) error {
	var project model.Project
	err := db.Where("workspace_id = ? AND lower(name) = lower(?) AND deleted_at IS NULL", defaultWorkspaceID, projectName).First(&project).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		now := time.Now()
		plan := now.AddDate(0, 1, 0)
		project = model.Project{
			WorkspaceID:        defaultWorkspaceID,
			Name:               projectName,
			Section:            "GA Building",
			Plant:              "Cikarang",
			ImplementationPlan: &plan,
			Budget:             projectBudget,
			Note:               "Data seed hasil ekstraksi dari Renovasi Beton Bertulang.xlsx",
			Status:             domain.ProjectStatusPlanning,
			ProgressPPT:        true,
			ProgressDrawing:    true,
			ProgressRAB:        true,
		}
		if err := db.Create(&project).Error; err != nil {
			return err
		}
		slog.Info("seeded project", "name", project.Name, "id", project.ID)
	} else if err != nil {
		return err
	}

	date := time.Now().AddDate(0, 0, -10)
	for _, seed := range workItemSeeds {
		var existing model.Volume
		vErr := db.Where("project_id = ? AND lower(work_item) = lower(?) AND deleted_at IS NULL", project.ID, seed.WorkItem).First(&existing).Error
		if vErr == nil {
			continue
		}
		if !errors.Is(vErr, gorm.ErrRecordNotFound) {
			return vErr
		}

		var ahspID *uint
		if ah, ok := ahspMap[seed.AhspCode]; ok && seed.AhspCode != "" {
			ahspID = &ah.ID
		}

		var firstVolumeID *uint
		for _, v := range seed.Volumes {
			vol := model.Volume{
				WorkspaceID:   defaultWorkspaceID,
				ProjectID:     project.ID,
				Group:         seed.Group,
				AhspID:        ahspID,
				WorkItem:      seed.WorkItem,
				Unit:          seed.Unit,
				Date:          &date,
				Formula:       v.Formula,
				Length:        v.Length,
				Width:         v.Width,
				Height:        v.Height,
				Quantity:      v.Quantity,
				UnitWeight:    v.UnitWeight,
				TotalQuantity: v.TotalQuantity,
				Description:   v.Description,
			}
			if err := db.Create(&vol).Error; err != nil {
				return err
			}
			if firstVolumeID == nil {
				id := vol.ID
				firstVolumeID = &id
			}
		}

		unitPrice := seed.SheetPrice
		if ah, ok := ahspMap[seed.AhspCode]; ok && seed.AhspCode != "" {
			unitPrice = ah.UnitPriceOfWork
		}
		rab := model.RabItem{
			WorkspaceID: defaultWorkspaceID,
			ProjectID:   project.ID,
			Group:       seed.Group,
			VolumeID:    firstVolumeID,
			WorkItem:    seed.WorkItem,
			Unit:        seed.Unit,
			Volume:      seed.Volume,
			UnitPrice:   unitPrice,
			TotalCost:   int64(math.Round(seed.Volume * float64(unitPrice))),
		}
		if err := db.Create(&rab).Error; err != nil {
			return err
		}
		slog.Info("seeded volume, rab", "workItem", seed.WorkItem, "unitPrice", unitPrice)
	}

	return nil
}
