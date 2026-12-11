package db

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Levanta un Postgres real en Docker. Se salta con `go test -short`.
func TestConnectAndMigrate(t *testing.T) {
	if testing.Short() {
		t.Skip("test de integración: requiere Docker")
	}
	ctx := context.Background()

	ctr, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("radar"),
		postgres.WithUsername("radar"),
		postgres.WithPassword("radar"),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("levantar postgres: %v", err)
	}

	url, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}

	pool, err := Connect(ctx, url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer pool.Close()

	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	// Correr de nuevo no debe fallar: goose solo aplica lo pendiente.
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate (segunda vez): %v", err)
	}

	var tables int
	err = pool.QueryRow(ctx,
		`SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name <> 'goose_db_version'`,
	).Scan(&tables)
	if err != nil {
		t.Fatal(err)
	}
	if tables != 10 {
		t.Errorf("tablas = %d, quería 10", tables)
	}

	// Seed: la primera vez se aplica, la segunda no hace nada.
	if applied, err := Seed(ctx, pool); err != nil || !applied {
		t.Fatalf("Seed (primera vez): applied=%v err=%v", applied, err)
	}
	if applied, err := Seed(ctx, pool); err != nil || applied {
		t.Fatalf("Seed (segunda vez): applied=%v err=%v", applied, err)
	}

	var skillID int64
	err = pool.QueryRow(ctx, `SELECT skill_id FROM skill_aliases WHERE alias = 'golang'`).Scan(&skillID)
	if err != nil {
		t.Fatalf("buscar alias golang: %v", err)
	}
	var name string
	if err := pool.QueryRow(ctx, `SELECT name FROM skills WHERE id = $1`, skillID).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Go" {
		t.Errorf("alias golang apunta a %q, quería Go", name)
	}
}
