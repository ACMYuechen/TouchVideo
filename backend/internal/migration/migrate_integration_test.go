//go:build integration

package migration

import (
	"context"
	"os"
	"testing"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	"github.com/ACMYuechen/TouchVideo/backend/internal/infra"
	"gorm.io/gorm"
)

type probeTable struct {
	db    *gorm.DB
	model any
}

func (p probeTable) CreateTable() error {
	return p.db.AutoMigrate(p.model)
}

type migrationProbe struct {
	ID   uint   `gorm:"primaryKey"`
	Note string `gorm:"size:64;not null"`
}

func (migrationProbe) TableName() string { return "foundation_migration_probes" }

type migrationProbeV2 struct {
	ID   uint   `gorm:"primaryKey"`
	Note string `gorm:"size:64;not null"`
	Tag  string `gorm:"size:32"`
}

func (migrationProbeV2) TableName() string { return "foundation_migration_probes" }

func TestAutoMigratePreservesDataAndReportsFailure(t *testing.T) {
	if os.Getenv("TOUCHVIDEO_TEST_ENV") != "1" {
		t.Fatal("run integration tests through make test in an isolated Compose project")
	}
	c, err := config.Load(os.Getenv("TOUCHVIDEO_CONFIG"))
	if err != nil {
		t.Fatal(err)
	}
	db, err := infra.NewMySQL(c.MySQL)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	t.Cleanup(func() { pool.Close() })
	t.Cleanup(func() {
		if err := db.Migrator().DropTable(&migrationProbe{}); err != nil {
			t.Error(err)
		}
	})
	if err := migrate(probeTable{db, &migrationProbe{}}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&migrationProbe{ID: 1, Note: "keep this value"}).Error; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := migrate(probeTable{db, &migrationProbeV2{}}); err != nil {
			t.Fatal(err)
		}
	}
	if !db.Migrator().HasColumn(&migrationProbeV2{}, "Tag") {
		t.Fatal("new model column was not created")
	}
	var row migrationProbeV2
	if err := db.First(&row, 1).Error; err != nil || row.Note != "keep this value" {
		t.Fatalf("existing data was not preserved: %v", err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := migrate(probeTable{db.WithContext(canceled), &migrationProbeV2{}}); err == nil {
		t.Fatal("migration failure must propagate to the caller")
	}
}
