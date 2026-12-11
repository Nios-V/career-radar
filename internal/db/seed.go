package db

import (
	"context"
	"fmt"
	"slices"

	"github.com/goccy/go-yaml"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	seedfiles "github.com/Nios-V/career-radar/db/seed"
	"github.com/Nios-V/career-radar/internal/skills"
)

const seedVersionKey = "seed_version"

var validCategories = []string{
	"language", "framework", "database", "cloud", "devops", "tool", "practice", "domain", "soft",
}

type seedFile struct {
	Version int         `yaml:"version"`
	Skills  []seedSkill `yaml:"skills"`
}

type seedSkill struct {
	Name     string   `yaml:"name"`
	Category string   `yaml:"category"`
	Aliases  []string `yaml:"aliases"`
}

// normalizedAliases devuelve el nombre canónico y los alias, normalizados y sin repetir.
func (s seedSkill) normalizedAliases() []string {
	out := []string{skills.NormalizeAlias(s.Name)}
	for _, a := range s.Aliases {
		if n := skills.NormalizeAlias(a); !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

func loadSeed() (seedFile, error) {
	var f seedFile
	if err := yaml.Unmarshal(seedfiles.SkillsYAML, &f); err != nil {
		return f, fmt.Errorf("leer skills.yaml: %w", err)
	}
	return f, nil
}

// Seed carga el catálogo inicial si la versión de skills.yaml es más nueva que la ya aplicada.
// Es idempotente: no duplica skills ni alias, y no toca lo que ya existe en la base.
// Usar una versión (y no "cargar siempre") evita que una skill fusionada o borrada
// a mano reaparezca en cada arranque.
func Seed(ctx context.Context, pool *pgxpool.Pool) (applied bool, err error) {
	f, err := loadSeed()
	if err != nil {
		return false, err
	}

	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var current int
		err := tx.QueryRow(ctx,
			`SELECT COALESCE((SELECT value::int FROM settings WHERE key = $1), 0)`, seedVersionKey,
		).Scan(&current)
		if err != nil {
			return fmt.Errorf("leer versión del seed: %w", err)
		}
		if current >= f.Version {
			return nil
		}

		for _, s := range f.Skills {
			var id int64
			err := tx.QueryRow(ctx, `
				INSERT INTO skills (name, category) VALUES ($1, $2)
				ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
				RETURNING id`, s.Name, s.Category,
			).Scan(&id)
			if err != nil {
				return fmt.Errorf("insertar skill %q: %w", s.Name, err)
			}

			for _, alias := range s.normalizedAliases() {
				_, err := tx.Exec(ctx, `
					INSERT INTO skill_aliases (alias, skill_id, source) VALUES ($1, $2, 'seed')
					ON CONFLICT (alias) DO NOTHING`, alias, id)
				if err != nil {
					return fmt.Errorf("insertar alias %q: %w", alias, err)
				}
			}
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO settings (key, value) VALUES ($1, to_jsonb($2::int))
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, seedVersionKey, f.Version)
		if err != nil {
			return fmt.Errorf("guardar versión del seed: %w", err)
		}
		applied = true
		return nil
	})
	return applied, err
}
