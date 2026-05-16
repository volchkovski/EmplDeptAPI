package app

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/volchkovski/empl-dept-api/internal/config"
	"github.com/volchkovski/empl-dept-api/internal/migrate"
	"github.com/volchkovski/empl-dept-api/internal/repository/pg"
	"github.com/volchkovski/empl-dept-api/internal/service"
	transport "github.com/volchkovski/empl-dept-api/internal/transport/http"
	"github.com/volchkovski/empl-dept-api/internal/transport/http/handler"
)

func Run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	store, err := pg.New(cfg.DSN)
	if err != nil {
		return err
	}

	sqlDB, err := store.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	if err := migrate.Run(sqlDB); err != nil {
		return err
	}
	slog.Info("migrations applied")

	deptSvc := service.NewDepartmentService(store)
	empSvc := service.NewEmployeeService(store, store)

	router := transport.NewRouter(transport.Handlers{
		Department: handler.NewDepartmentHandler(deptSvc),
		Employee:   handler.NewEmployeeHandler(empSvc),
	})

	srv := transport.NewHTTPServer(cfg.HTTPAddr, router)
	srv.Start()
	slog.Info("server started", "addr", cfg.HTTPAddr)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-srv.Notify():
		return err
	case sig := <-quit:
		slog.Info("shutdown signal received", "signal", sig.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		return err
	}
	slog.Info("server stopped")
	return nil
}
