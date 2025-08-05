package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"user_management/application"
	"user_management/server/api"
	user "user_management/users/handlers"

	"github.com/go-chi/chi/v5"
)

func Run(app *application.App) error {
	router := chi.NewRouter()

	router.Use(
		loggerMiddleware(app.Logger),
	)

	key := os.Getenv("JWT_SECRET_KEY")
	if key == "" {
		return errors.New("JWT_SECRET_KEY is not set")
	}

	isDev := app.Env == application.EnvDev
	ts := api.NewService(key, isDev, app.Logger)

	router.Get("/", ts.Wrap(func() api.Handler { return &Version{application.Version} }, false))

	router.Post("/user/create", ts.Wrap(user.AddHandler(app), true))
	router.Post("/user/update", ts.Wrap(user.UpdateHandler(app), true))
	router.Post("/user/delete", ts.Wrap(user.DeleteHandler(app), true))
	router.Post("/user/id", ts.Wrap(user.ByIdHandler(app), true))
	router.Post("/user/list", ts.Wrap(user.AllHandler(app), true))

	router.Handle("GET /metrics", promhttp.Handler())

	router.NotFound(notFound)
	router.MethodNotAllowed(notFound)

	rt := "15s"
	if app.Conf.Server.ReadTimeout != "" {
		rt = app.Conf.Server.ReadTimeout
	}
	readTimeout, err := time.ParseDuration(rt)
	if err != nil {
		return fmt.Errorf("parse duration read timeout: %w", err)
	}

	wt := "15s"
	if app.Conf.Server.WriteTimeout != "" {
		wt = app.Conf.Server.WriteTimeout
	}
	writeTimeout, err := time.ParseDuration(wt)
	if err != nil {
		return fmt.Errorf("parse duration write timeout: %w", err)
	}

	srv := &http.Server{
		Handler:      router,
		Addr:         fmt.Sprintf(":%d", app.Conf.Server.ServerAddress),
		WriteTimeout: writeTimeout,
		ReadTimeout:  readTimeout,
	}

	go func() {
		app.Logger.Info("server run: ", zap.Int("port", app.Conf.Server.ServerAddress))
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			app.Logger.Fatal("srv.ListenAndServe", zap.Error(err))
		}

		app.Logger.Info("shutdown")
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), readTimeout)
	defer shutdownRelease()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		_ = srv.Close()

		return fmt.Errorf("srv.Shutdown: %w", err)
	}

	app.Logger.Info("server stop.")
	return nil
}
