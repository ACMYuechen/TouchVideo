package migration

import (
	"context"
	"fmt"
	"time"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	videomodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type table interface {
	CreateTable() error
}

// Run is shared by API startup and the standalone migration command.
// Only the migration stores inherit the deadline, never the API's live stores.
func Run(db *gorm.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn := db.WithContext(ctx).Set("gorm:table_options", "ENGINE=InnoDB").Session(&gorm.Session{})
	return migrate(
		accountmodel.NewUsersModel(conn),
		videomodel.NewUploadsModel(conn),
		videomodel.NewVideosModel(conn),
		videomodel.NewReviewsModel(conn),
	)
}

func migrate(tables ...table) error {
	for _, t := range tables {
		if err := t.CreateTable(); err != nil {
			return fmt.Errorf("automigrate %T: %w", t, err)
		}
	}
	logx.Infof("automigrate completed: %d model(s)", len(tables))
	return nil
}
