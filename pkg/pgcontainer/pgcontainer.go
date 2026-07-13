package pgcontainer

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Run(t *testing.T) (*postgres.PostgresContainer, string) {
	t.Helper()

	container, err := postgres.Run(t.Context(), "postgres:18-trixie",
		postgres.WithDatabase("postgres"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(wait.ForAll(
			wait.ForLog("database system is ready to accept connections"),
			wait.ForListeningPort("5432/tcp"),
		)),
	)
	t.Cleanup(func() {
		_ = container.Terminate(t.Context())
	})
	if err != nil {
		t.Fatal(err)
	}

	port, err := container.MappedPort(t.Context(), "5432")
	if err != nil {
		t.Fatal(err)
	}

	connStr := fmt.Sprintf("postgres://postgres:postgres@localhost:%s/postgres?sslmode=disable", port.Port())

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}
	defer func() {
		_ = db.Close()
	}()

	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not get current file path")
	}

	currentDir := filepath.Dir(filename)
	projectRoot := filepath.Dir(filepath.Dir(currentDir))
	migrationsPath := filepath.Join(projectRoot, "migrations")

	if err := goose.Up(db, migrationsPath); err != nil {
		t.Fatal(err)
	}

	return container, connStr
}
