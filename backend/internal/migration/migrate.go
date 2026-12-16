package migration

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// Models is the single registration point for future business models.
// The foundation intentionally has no business tables.
func Models() []any {
	return nil
}

func Run(ctx context.Context, db *gorm.DB, models ...any) error {
	if len(models) == 0 {
		logx.Info("automigrate skipped: no business models registered")
		return nil
	}
	if err := db.WithContext(ctx).Set("gorm:table_options", "ENGINE=InnoDB").AutoMigrate(models...); err != nil {
		return fmt.Errorf("automigrate failed: %w", err)
	}
	logx.Infof("automigrate completed: %d model(s)", len(models))
	return nil
}
