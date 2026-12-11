// Package testutil tiene helpers compartidos por los tests de integración.
package testutil

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/Nios-V/career-radar/internal/db"
)

// NewPostgres levanta un Postgres desechable en Docker, aplica migraciones y seed,
// y devuelve un pool listo. El contenedor se elimina al terminar el test.
// Si se corre con `go test -short`, el test se salta.
//
// Uso:
//
//	func TestAlgo(t *testing.T) {
//		pool := testutil.NewPostgres(t)
//		q := store.New(pool)
//		...
//	}
func NewPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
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
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Seed(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}
