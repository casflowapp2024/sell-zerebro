package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"net/url"

	"zerebro/internal/adapter/config"
	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

	sq "github.com/Masterminds/squirrel"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type DB struct {
	*pgxpool.Pool
	QueryBuilder *sq.StatementBuilderType
	url          string
}

func New(ctx context.Context, cfg *config.DB) *DB {
	slog.Info("connecting to database", "host", cfg.Host, "db", cfg.Name)

	encodedPassword := url.QueryEscape(cfg.Password)
	pgURL := fmt.Sprintf("%s://%s:%s@%s:%s/%s?sslmode=%s&statement_timeout=%s",
		cfg.Connection,
		cfg.User,
		encodedPassword,
		cfg.Host,
		cfg.Port,
		cfg.Name,
		cfg.SslMode,
		cfg.TimeOut,
	)

	poolConfig, err := pgxpool.ParseConfig(pgURL)
	if err != nil {
		slog.Error(domain.ErrInitializingDb.Error(), "error", err)
		panic(domain.ErrInitializingDb)
	}

	poolConfig.MaxConns = cfg.MaxOpenConns
	poolConfig.MinConns = cfg.MaxIdleConns
	poolConfig.MaxConnLifetime = cfg.ConnMaxLifetime
	poolConfig.MaxConnIdleTime = cfg.ConnMaxIdleTime
	poolConfig.ConnConfig.RuntimeParams["application_name"] = cfg.AppName

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		slog.Error(domain.ErrInitializingDb.Error(), "error", err)
		panic(domain.ErrInitializingDb)
	}

	if err = pool.Ping(ctx); err != nil {
		slog.Error(domain.ErrPingDb.Error(), "error", err)
		panic(domain.ErrPingDb)
	}

	slog.Info("database connected")

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	return &DB{Pool: pool, QueryBuilder: &psql, url: pgURL}
}

func (db *DB) Migrate() {
	driver, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		slog.Error(domain.ErrInitializingDriver.Error(), "error", err)
		panic(domain.ErrInitializingDriver)
	}

	m, err := migrate.NewWithSourceInstance(enums.MigrationSourceName, driver, db.url)
	if err != nil {
		slog.Error(domain.ErrInstantiatingMigrator.Error(), "error", err)
		panic(domain.ErrInstantiatingMigrator)
	}

	if err = m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		slog.Error(domain.ErrMigration.Error(), "error", err)
		panic(domain.ErrMigration)
	}
	slog.Info("database migrations up to date")
}

func (db *DB) ErrorCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr != nil {
		return pgErr.Code
	}
	return ""
}
