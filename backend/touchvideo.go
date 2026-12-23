// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	"github.com/ACMYuechen/TouchVideo/backend/internal/handler"
	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/migration"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

var configFile = flag.String("f", "etc/touchvideo-api.yaml", "the config file")

func main() {
	flag.Parse()

	if err := run(*configFile); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(path string) error {
	c, err := config.Load(path)
	if err != nil {
		return err
	}
	httpx.SetErrorHandlerCtx(response.ErrorHandler)
	server, err := rest.NewServer(c.RestConf,
		rest.WithNotFoundHandler(http.HandlerFunc(middleware.RequestID(response.NotFound))),
	)
	if err != nil {
		return err
	}
	defer server.Stop()

	ctx, err := svc.NewServiceContext(c)
	if err != nil {
		return err
	}
	defer func() {
		if err := ctx.Close(); err != nil {
			logx.Errorf("close dependencies: %v", err)
		}
	}()
	if c.MySQL.AutoMigrate {
		if err := migration.Run(ctx.DB); err != nil {
			return err
		}
	}
	stop, err := ctx.Video.Start()
	if err != nil {
		return err
	}
	defer stop()
	server.Use(middleware.RequestID)
	handler.RegisterHandlers(server, ctx)

	logx.Infof("starting API at %s:%d", c.Host, c.Port)
	server.StartWithOpts(handler.NetworkTimeouts)
	return nil
}
