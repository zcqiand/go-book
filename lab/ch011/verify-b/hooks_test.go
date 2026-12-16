package ch011verifyb

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

// hookProbe — teaching-snippet model (NOT repo code; repo has zero hooks).
// Isolated table hook_probe, dropped at the end; seed tables untouched.
type hookProbe struct {
	Code      string    `gorm:"column:code;primaryKey;size:64"`
	Name      string    `gorm:"column:name;size:128"`
	SortOrder int32     `gorm:"column:sort_order"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (hookProbe) TableName() string { return "hook_probe" }

var hookLog []string

func hlog(format string, args ...any) {
	hookLog = append(hookLog, fmt.Sprintf("%s | %s",
		time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...)))
}

func (p *hookProbe) BeforeCreate(tx *gorm.DB) error {
	hlog("[BeforeCreate] enter code=%s name=%s sort_order=%d", p.Code, p.Name, p.SortOrder)
	p.SortOrder = 7700
	p.Name = p.Name + "-hooked"
	hlog("[BeforeCreate] mutated -> sort_order=%d name=%s", p.SortOrder, p.Name)
	return nil
}

func (p *hookProbe) AfterCreate(tx *gorm.DB) error {
	hlog("[AfterCreate] rows_affected=%d", tx.RowsAffected)
	return nil
}

func (p *hookProbe) BeforeUpdate(tx *gorm.DB) error {
	hlog("[BeforeUpdate] enter code=%s name=%s sort_order=%d (dest_type=%T)",
		p.Code, p.Name, p.SortOrder, tx.Statement.Dest)
	// documented way to change values from the hook (works for struct and map updates)
	tx.Statement.SetColumn("sort_order", int32(88))
	hlog("[BeforeUpdate] SetColumn(sort_order=88) issued")
	return nil
}

func (p *hookProbe) AfterUpdate(tx *gorm.DB) error {
	hlog("[AfterUpdate] rows_affected=%d", tx.RowsAffected)
	return nil
}

func dbProbeRow(db *gorm.DB, code string) map[string]any {
	var out []map[string]any
	if err := db.Raw("SELECT code, name, sort_order, created_at, updated_at FROM hook_probe WHERE code = ?", code).
		Find(&out).Error; err != nil {
		panic(err)
	}
	if len(out) == 0 {
		panic("probe row missing: " + code)
	}
	return out[0]
}

// hooksPhase — real trigger sequence + field-mutation behaviour, logged verbatim.
func hooksPhase(t *testing.T) map[string]any {
	t.Helper()

	db, _, err := openGormWithLogger()
	if err != nil {
		t.Fatalf("open gorm: %v", err)
	}
	hookLog = nil
	hlog("[setup] AutoMigrate(hook_probe) begin")
	if err := db.AutoMigrate(&hookProbe{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
	hlog("[setup] AutoMigrate done")

	checks := []map[string]any{}

	// ---- A: Create (BeforeCreate mutation must land) ----
	p := hookProbe{Code: "HK-001", Name: "probe-a", SortOrder: 1}
	hlog("[A Create] app-level values before Create: code=HK-001 name=probe-a sort_order=1")
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	row := dbProbeRow(db, "HK-001")
	aName := fmt.Sprint(row["name"])
	aSort := row["sort_order"]
	aCreated := row["created_at"]
	hlog("[A Create] DB check: name=%v sort_order=%v created_at=%v", aName, aSort, aCreated)
	aOK := aName == "probe-a-hooked" && fmt.Sprint(aSort) == "7700"
	checks = append(checks, map[string]any{
		"scenario": "A Create: BeforeCreate mutates SortOrder 1->7700 and appends -hooked to Name",
		"db_after": row, "hook_mutation_landed": aOK,
	})

	// ---- B1: struct Updates (SetColumn in BeforeUpdate) ----
	var loaded hookProbe
	if err := db.Where("code = ?", "HK-001").First(&loaded).Error; err != nil {
		t.Fatalf("load: %v", err)
	}
	hlog("[B1 Updates(struct)] loaded: name=%s sort_order=%d", loaded.Name, loaded.SortOrder)
	if err := db.Model(&loaded).Updates(hookProbe{Name: "struct-name"}).Error; err != nil {
		t.Fatalf("updates struct: %v", err)
	}
	row = dbProbeRow(db, "HK-001")
	b1Name := fmt.Sprint(row["name"])
	b1Sort := row["sort_order"]
	hlog("[B1 Updates(struct)] DB check: name=%v sort_order=%v", b1Name, b1Sort)
	checks = append(checks, map[string]any{
		"scenario": "B1 Model(&m).Updates(hookProbe{Name:...}) struct dest + BeforeUpdate SetColumn(sort_order=88)",
		"db_after": row,
		"setcolumn_landed": fmt.Sprint(b1Sort) == "88",
	})

	// ---- B2: map Updates (SetColumn in BeforeUpdate) ----
	var loaded2 hookProbe
	if err := db.Where("code = ?", "HK-001").First(&loaded2).Error; err != nil {
		t.Fatalf("load2: %v", err)
	}
	if err := db.Model(&loaded2).Updates(map[string]any{"name": "map-name"}).Error; err != nil {
		t.Fatalf("updates map: %v", err)
	}
	row = dbProbeRow(db, "HK-001")
	b2Name := fmt.Sprint(row["name"])
	b2Sort := row["sort_order"]
	hlog("[B2 Updates(map)] DB check: name=%v sort_order=%v", b2Name, b2Sort)
	checks = append(checks, map[string]any{
		"scenario": "B2 Model(&m).Updates(map) + BeforeUpdate SetColumn(sort_order=88 again)",
		"db_after": row,
		"setcolumn_landed": fmt.Sprint(b2Sort) == "88",
	})

	// ---- cleanup: drop probe table, seed tables untouched ----
	if err := db.Migrator().DropTable("hook_probe"); err != nil {
		t.Fatalf("drop: %v", err)
	}
	hlog("[cleanup] hook_probe dropped")
	writeRaw("hooks-log.txt", strings.Join(hookLog, "\n")+"\n")

	return map[string]any{
		"model_note": "teaching-snippet model hookProbe on isolated table hook_probe (repo has zero hooks, finding F4)",
		"hook_apis":  "GORM v1.31.2: BeforeCreate/AfterCreate/BeforeUpdate/AfterUpdate on model pointer methods; SetColumn via tx.Statement",
		"checks":     checks,
		"log_file":   "raw/hooks-log.txt",
	}
}
