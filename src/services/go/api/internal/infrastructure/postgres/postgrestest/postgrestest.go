// Package postgrestest gives live tests a throwaway database, so that the
// developer's own data is never touched. It is imported only by tests.
package postgrestest

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // the database/sql driver goose uses
	"github.com/pressly/goose/v3"
)

// NewDatabase creates a database with the migrations of the folder applied and
// returns its URL. It is dropped after the test. The test is skipped when no
// server is configured.
func NewDatabase(t *testing.T, migrationsDir string) string {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL is not set: run make live-test")
	}
	admin := open(t, base)
	name := fmt.Sprintf("kh_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatal(err)
	}
	// cleanups run last first: the test's own connections close before the drop
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE " + name + " WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	})
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	up(t, u.String(), migrationsDir)
	return u.String()
}

// Seed applies the seed files of the folder.
func Seed(t *testing.T, databaseURL, seedsDir string) {
	t.Helper()
	up(t, databaseURL, seedsDir, goose.WithDisableVersioning(true))
}

func up(t *testing.T, databaseURL, dir string, opts ...goose.ProviderOption) {
	t.Helper()
	p, err := goose.NewProvider(goose.DialectPostgres, open(t, databaseURL), os.DirFS(dir), opts...)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func open(t *testing.T, databaseURL string) *sql.DB {
	t.Helper()
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
