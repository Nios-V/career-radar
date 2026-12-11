package skills

import "testing"

func TestNormalizeAlias(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Go", "go"},
		{"  Node.js ", "nodejs"},
		{"C++", "c++"},
		{"C#", "c#"},
		{"C", "c"},
		{"CI/CD", "ci cd"},
		{"spring-boot", "spring boot"},
		{"Spring   Boot", "spring boot"},
		{".NET", "net"},
		{"ASP.NET Core", "aspnet core"},
		{"Inglés", "inglés"},
		{"(AWS)", "aws"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := NormalizeAlias(tt.in); got != tt.want {
			t.Errorf("NormalizeAlias(%q) = %q, quería %q", tt.in, got, tt.want)
		}
	}
}
