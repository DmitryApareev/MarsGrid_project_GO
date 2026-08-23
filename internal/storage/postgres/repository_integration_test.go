//go:build integration

package postgres

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dmitryapareev/marsgrid/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepositoryColonyRoundTrip(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schemaName := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.Exec(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		t.Fatal(err)
	}
	defer admin.Exec(ctx, "DROP SCHEMA "+schemaName+" CASCADE")
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schemaName
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	migration, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", "000001_init.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	repo := New(pool)
	colony := domain.Colony{ID: uuid.NewString(), Name: "Integration Mars", CreatedAt: time.Now().UTC()}
	system := &domain.System{ID: uuid.NewString(), ColonyID: colony.ID, Name: "Habitat", Type: domain.Habitat, Status: domain.Healthy, Priority: 100, Efficiency: 1, Health: 1}
	resource := &domain.Resource{Type: domain.Oxygen, CurrentAmount: 100, Capacity: 200, LowThreshold: 20}
	if err = repo.CreateColony(ctx, colony, []*domain.System{system}, []*domain.Resource{resource}); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetColony(ctx, colony.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != colony.Name {
		t.Fatalf("name=%q", got.Name)
	}
	systems, err := repo.ListSystems(ctx, colony.ID)
	if err != nil || len(systems) != 1 {
		t.Fatalf("systems=%v err=%v", systems, err)
	}
	resources, err := repo.ListResources(ctx, colony.ID)
	if err != nil || len(resources) != 1 {
		t.Fatalf("resources=%v err=%v", resources, err)
	}
}
