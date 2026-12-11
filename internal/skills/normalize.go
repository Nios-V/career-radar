// Package skills contiene el catálogo de skills y su normalización.
package skills

import (
	"strings"
	"unicode"
)

// NormalizeAlias lleva un nombre de skill a su forma comparable:
//   - minúsculas y espacios colapsados
//   - '.' se elimina:            "Node.js" -> "nodejs", "ASP.NET" -> "aspnet"
//   - '+' y '#' se conservan:    "C++" -> "c++", "C#" -> "c#" (si no, chocarían con "C")
//   - el resto de la puntuación separa palabras: "CI/CD" -> "ci cd", "spring-boot" -> "spring boot"
func NormalizeAlias(s string) string {
	var b strings.Builder
	pendingSpace := false

	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '#':
			if pendingSpace && b.Len() > 0 {
				b.WriteByte(' ')
			}
			pendingSpace = false
			b.WriteRune(r)
		case r == '.':
			// se elimina sin separar
		default:
			pendingSpace = true
		}
	}
	return b.String()
}
