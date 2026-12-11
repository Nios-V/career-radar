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
}
