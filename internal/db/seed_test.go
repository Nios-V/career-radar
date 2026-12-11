package db

import (
	"slices"
	"testing"
)

// Valida el archivo sin base de datos: categorías, nombres únicos y alias sin choques.
func TestSeedFileIsValid(t *testing.T) {
	f, err := loadSeed()
	if err != nil {
		t.Fatal(err)
	}
	if f.Version < 1 {
		t.Errorf("version = %d, debe ser >= 1", f.Version)
	}
	if len(f.Skills) < 100 {
		t.Errorf("hay %d skills, se esperaban al menos 100", len(f.Skills))
	}

	names := map[string]bool{}
	aliasOwner := map[string]string{}
	for _, s := range f.Skills {
		if !slices.Contains(validCategories, s.Category) {
			t.Errorf("%q: categoría inválida %q", s.Name, s.Category)
		}
		if names[s.Name] {
			t.Errorf("skill duplicada: %q", s.Name)
		}
		names[s.Name] = true

		for _, a := range s.normalizedAliases() {
			if a == "" {
				t.Errorf("%q: un alias queda vacío al normalizar", s.Name)
			}
			if owner, ok := aliasOwner[a]; ok {
				t.Errorf("alias %q está en %q y en %q", a, owner, s.Name)
			}
			aliasOwner[a] = s.Name
		}
	}
}
