package application

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

const (
	EnvDev  = "dev"
	EnvProd = "prod"

	DefaultConf   = "config/config.json"
	migrationsURL = "file://migrations"
)

var Version = "dev"

type App struct {
	Env    string
	Logger *zap.Logger
	Conf   Config
	Db     *pgxpool.Pool
}

func newApp(env string, logger *zap.Logger) *App {
	return &App{
		Env:    env,
		Logger: logger,
	}
}

func NewApp() (*App, error) {
	env := flag.String("env", EnvDev, "environment: dev, stage, prod")
	conf := flag.String("conf", DefaultConf, "config path")

	flag.Parse()

	app, err := fromEnvApp(*env)
	if err != nil {
		return nil, err
	}
	if err = app.init(*conf); err != nil {
		return nil, err
	}

	return app, nil
}

func fromEnvApp(env string) (*App, error) {
	var logger *zap.Logger
	var err error
	switch env {
	case EnvDev:
		logger, err = LoggerDev()
		if err != nil {
			return nil, fmt.Errorf("LoggerDev: %w", err)
		}
	case EnvProd:
		logger, err = LoggerProd()
		if err != nil {
			return nil, fmt.Errorf("LoggerDev: %w", err)
		}
	default:
		return nil, fmt.Errorf("unknown env %s", env)
	}

	return newApp(env, logger), nil
}

func (a *App) init(configPath string) error {
	var err error

	a.Conf, err = LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("LoadConfig: %w", err)
	}

	ctx := context.Background()
	a.Db, err = pgxpool.New(ctx, a.Conf.Postgres.DSN)
	if err != nil {
		return fmt.Errorf("pgxpool.New: %w", err)
	}

	return a.migrate()
}

func (a *App) migrate() error {
	m, err := migrate.New(migrationsURL, a.Conf.Postgres.DSN)
	if err != nil {
		return fmt.Errorf("migrate.New: %w", err)
	}

	defer m.Close()

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {

		var errDirty migrate.ErrDirty
		if errors.As(err, &errDirty) && (a.Env == EnvDev) {
			if err := m.Force(errDirty.Version); err != nil {
				return fmt.Errorf("migrate.Force: %w", err)
			}

			return nil
		}

		return fmt.Errorf("migrate.Up: %w", err)
	}

	return nil
}

func (a *App) Close() {
	if a == nil {
		return
	}

	a.Logger.Sync()

	if a.Db != nil {
		a.Db.Close()
	}
}
