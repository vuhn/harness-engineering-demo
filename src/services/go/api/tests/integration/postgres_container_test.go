package integration

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // the database/sql driver
	"github.com/moby/moby/api/types/container"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// image is the one the local Postgres of infra/compose.yaml runs (pgvector).
const image = "pgvector/pgvector:0.8.1-pg17"

// postgresContainer is a Postgres in a Docker container of its own, started by a test
// run and removed at its end, so no test touches the developer's database. It
// holds one template database with the migrations applied; every test gets a
// clone of it.
type postgresContainer struct {
	container *tcpostgres.PostgresContainer
	baseURL   string
}

const templateName = "kh_template"

// startPostgres starts the container and migrates its template database. The
// caller owns it and calls Terminate.
func startPostgres(ctx context.Context, migrationsDir string) (*postgresContainer, error) {
	c, err := tcpostgres.Run(ctx, image,
		tcpostgres.WithDatabase("postgres"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		// the data directory is in RAM and durability is off: nothing reaches the disk,
		// and nothing is left behind when the container is removed
		testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) {
			hc.Tmpfs = map[string]string{"/var/lib/postgresql/data": "rw"}
		}),
		testcontainers.WithCmdArgs("-c", "fsync=off", "-c", "synchronous_commit=off", "-c", "full_page_writes=off"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		return nil, fmt.Errorf("start the Postgres container (is Docker running?): %w", err)
	}
	base, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = testcontainers.TerminateContainer(c, testcontainers.RemoveVolumes())
		return nil, err
	}
	pc := &postgresContainer{container: c, baseURL: base}
	if err := pc.createTemplate(migrationsDir); err != nil {
		pc.Terminate()
		return nil, err
	}
	return pc, nil
}

func (c *postgresContainer) createTemplate(migrationsDir string) error {
	admin, err := sql.Open("pgx", c.baseURL)
	if err != nil {
		return err
	}
	defer admin.Close()
	if _, err := admin.Exec("CREATE DATABASE " + templateName); err != nil {
		return err
	}
	db, err := sql.Open("pgx", c.databaseURL(templateName))
	if err != nil {
		return err
	}
	defer db.Close()
	p, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS(migrationsDir))
	if err != nil {
		return err
	}
	_, err = p.Up(context.Background())
	return err
}

// Terminate removes the container.
func (c *postgresContainer) Terminate() {
	_ = testcontainers.TerminateContainer(c.container, testcontainers.RemoveVolumes())
}

// NewDatabase returns the URL of a new database cloned from the migrated
// template. It is dropped after the test.
func (c *postgresContainer) NewDatabase(t *testing.T) string {
	t.Helper()
	admin, err := sql.Open("pgx", c.baseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	name := fmt.Sprintf("kh_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", name, templateName)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE " + name + " WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	})
	return c.databaseURL(name)
}

func (c *postgresContainer) databaseURL(name string) string {
	u, _ := url.Parse(c.baseURL)
	u.Path = "/" + name
	return u.String()
}
