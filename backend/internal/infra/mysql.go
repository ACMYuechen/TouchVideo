package infra

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewMySQL(c config.MySQLConfig) (*gorm.DB, error) {
	dsn := driver.NewConfig()
	dsn.Net, dsn.Addr, dsn.DBName = "tcp", c.Addr, c.Database
	dsn.User, dsn.Passwd = c.User, c.Password
	dsn.ParseTime, dsn.Loc = true, time.UTC
	dsn.Timeout, dsn.ReadTimeout, dsn.WriteTimeout = c.Timeout, c.Timeout, c.Timeout
	dsn.Params = map[string]string{"charset": "utf8mb4"}
	pool, err := sql.Open("mysql", dsn.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("initialize mysql driver: %w", err)
	}
	pool.SetMaxOpenConns(c.MaxOpenConns)
	pool.SetMaxIdleConns(c.MaxIdleConns)
	pool.SetConnMaxLifetime(c.ConnMaxLifetime)
	ctx, cancel := context.WithTimeout(context.Background(), c.Timeout)
	defer cancel()
	if err := pool.PingContext(ctx); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("connect mysql at %s: %w", c.Addr, err)
	}
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: pool, SkipInitializeWithVersion: true}), &gorm.Config{
		DisableAutomaticPing: true,
		// Query parameters may contain private data. Log errors at the caller instead.
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("initialize gorm: %w", err)
	}
	return db, nil
}
