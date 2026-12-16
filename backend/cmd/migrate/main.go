package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	"github.com/ACMYuechen/TouchVideo/backend/internal/infra"
	"github.com/ACMYuechen/TouchVideo/backend/internal/migration"
	"github.com/zeromicro/go-zero/core/logx"
)

func main() {
	path := flag.String("f", "etc/touchvideo-api.yaml", "configuration file")
	flag.Parse()
	if err := run(*path); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(path string) error {
	c, err := config.Load(path)
	if err != nil {
		return err
	}
	if err := logx.SetUp(c.Log); err != nil {
		return err
	}
	defer logx.Close()
	db, err := infra.NewMySQL(c.MySQL)
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return migration.Run(ctx, db, migration.Models()...)
}
