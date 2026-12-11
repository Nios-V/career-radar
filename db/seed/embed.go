// Package seed incrusta el catálogo inicial de skills en el binario.
package seed

import _ "embed"

//go:embed skills.yaml
var SkillsYAML []byte
