package main

import (
	"context"
	"io/fs"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gabrieldarezzo/ntd/assets"
	"github.com/gabrieldarezzo/ntd/migrations"
	"github.com/gabrieldarezzo/ntd/seeders"
	"github.com/gabrieldarezzo/ntd/src/config"
	"github.com/gabrieldarezzo/ntd/src/controllers"
	"github.com/gabrieldarezzo/ntd/src/repositories"
	"github.com/gabrieldarezzo/ntd/src/routes"
	"github.com/gabrieldarezzo/ntd/src/services"
	"github.com/gabrieldarezzo/ntd/src/services/notification"
)

func main() {
	// Configure structured JSON logging.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	// 1. Connect to database (reads env vars; panics on misconfiguration).
	db := config.ConnectDB()

	// 2. Run GORM AutoMigrate to ensure schema is up to date.
	migrations.Run(db)

	// 3. Seed categories and mock users (idempotent).
	seeders.Run(db)

	// 4. Wire up repositories.
	categoryRepo := repositories.NewCategoryRepository(db)
	userRepo := repositories.NewUserRepository(db)
	messageRepo := repositories.NewMessageRepository(db)
	logRepo := repositories.NewNotificationLogRepository(db)

	// 5. Wire up notification infrastructure (Strategy pattern).
	dispatcher := notification.NewNotificationDispatcher()
	notifSvc := services.NewNotificationService(logRepo, dispatcher)

	// 6. Wire up application services.
	messageSvc := services.NewMessageService(messageRepo, userRepo, categoryRepo, notifSvc)

	// 7. Wire up controllers.
	messageCtrl := controllers.NewMessageController(messageSvc)
	logCtrl := controllers.NewLogController(messageSvc)
	categoryCtrl := controllers.NewCategoryController(categoryRepo)

	// 8. Strip the "static/" prefix so "/" maps to "static/index.html".
	staticFiles, err := fs.Sub(assets.StaticFS, "static")
	if err != nil {
		log.Fatalf("failed to prepare static FS: %v", err)
	}

	// 9. Build the HTTP router.
	router := routes.NewRouter(messageCtrl, logCtrl, categoryCtrl, staticFiles)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 10. Start server in background.
	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// 11. Graceful shutdown on SIGINT/SIGTERM.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down gracefully")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("forced shutdown", "err", err)
	}
	slog.Info("server stopped")
}
