package ignore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatcherBasicGlobs(t *testing.T) {
	m := NewMatcher([]Pattern{
		{Glob: "**/*.pb.go"},
		{Glob: "**/mock/**"},
	})

	tests := []struct {
		path string
		want bool
	}{
		{"internal/api/service.pb.go", true},
		{"service.pb.go", true},
		{"internal/api/service.go", false},
		{"mock/client.go", true},
		{"internal/mock/client.go", true},
		{"internal/service.go", false},
	}

	for _, tt := range tests {
		got := m.Match(tt.path)
		if got != tt.want {
			t.Errorf("Match(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestMatcherNegation(t *testing.T) {
	m := NewMatcher([]Pattern{
		{Glob: "**/*_generated.go"},
		{Glob: "important_generated.go", Negate: true},
	})

	if !m.Match("internal/foo_generated.go") {
		t.Error("expected foo_generated.go to be ignored")
	}
	if m.Match("important_generated.go") {
		t.Error("expected important_generated.go to NOT be ignored (negation)")
	}
}

func TestMatcherEmpty(t *testing.T) {
	m := NewMatcher(nil)
	if !m.Empty() {
		t.Error("expected Empty() == true for nil patterns")
	}
	if m.Match("anything.go") {
		t.Error("expected no match on empty matcher")
	}
}

func TestLoadNonexistent(t *testing.T) {
	m, err := Load(filepath.Join(t.TempDir(), ".covignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !m.Empty() {
		t.Error("expected empty matcher for nonexistent file")
	}
}

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".covignore")

	content := `# comment
**/*.pb.go
!important.pb.go

**/mock/**
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	m, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if m.Empty() {
		t.Fatal("expected non-empty matcher")
	}

	if !m.Match("api/foo.pb.go") {
		t.Error("expected api/foo.pb.go to be ignored")
	}
	if m.Match("important.pb.go") {
		t.Error("expected important.pb.go to NOT be ignored")
	}
	if !m.Match("internal/mock/client.go") {
		t.Error("expected mock path to be ignored")
	}
}

func TestMatcherAnchoredPatterns(t *testing.T) {
	m := NewMatcher([]Pattern{{Glob: "internal/generated", Anchored: true}})
	if !m.Match("internal/generated") {
		t.Error("expected anchored root pattern to match")
	}
	if m.Match("pkg/internal/generated") {
		t.Error("anchored pattern matched below the module root")
	}
}

func TestMatcherSlashRelativePatterns(t *testing.T) {
	m := NewMatcher([]Pattern{{Glob: "internal/generated/*.go"}})
	if !m.Match("internal/generated/types.go") {
		t.Error("expected slash-relative pattern to match")
	}
	if m.Match("pkg/internal/generated/types.go") {
		t.Error("slash-relative pattern matched below the module root")
	}
}

func TestMatcherBasenamePatterns(t *testing.T) {
	m := NewMatcher([]Pattern{{Glob: "*.pb.go"}})
	if !m.Match("service.pb.go") {
		t.Error("expected root basename match")
	}
	if !m.Match("internal/api/service.pb.go") {
		t.Error("expected basename pattern to match at any depth")
	}
}

func TestMatcherDirectoryPatterns(t *testing.T) {
	m := NewMatcher([]Pattern{{Glob: "vendor", DirectoryOnly: true}})
	if !m.Match("vendor/github.com/acme/lib.go") {
		t.Error("expected directory pattern to ignore descendants")
	}
	if !m.Match("internal/vendor/lib.go") {
		t.Error("expected unanchored directory pattern to match at any depth")
	}

	rooted := NewMatcher([]Pattern{{Glob: "internal/generated", Anchored: true, DirectoryOnly: true}})
	if !rooted.Match("internal/generated/types.go") {
		t.Error("expected rooted directory pattern to ignore descendants")
	}
	if rooted.Match("pkg/internal/generated/types.go") {
		t.Error("rooted directory pattern matched below the module root")
	}
}

func TestMatcherDoubleStarPatterns(t *testing.T) {
	m := NewMatcher([]Pattern{{Glob: "a/**/b/*.go"}})
	tests := map[string]bool{
		"a/b/file.go":        true,
		"a/x/b/file.go":      true,
		"a/x/y/b/file.go":    true,
		"pkg/a/b/file.go":    false,
		"a/b/nested/file.go": false,
	}
	for path, want := range tests {
		if got := m.Match(path); got != want {
			t.Errorf("Match(%q) = %v, want %v", path, got, want)
		}
	}

	trailing := NewMatcher([]Pattern{{Glob: "a/**"}})
	if trailing.Match("a") {
		t.Error("trailing /** should not match the directory itself")
	}
	if !trailing.Match("a/file.go") {
		t.Error("trailing /** should match descendants")
	}
}

func TestMatcherCharacterClasses(t *testing.T) {
	m := NewMatcher([]Pattern{{Glob: "file[0-9].go"}})
	if !m.Match("file7.go") {
		t.Error("expected character range to match")
	}
	if m.Match("filex.go") {
		t.Error("character range unexpectedly matched")
	}

	negated := NewMatcher([]Pattern{{Glob: "file[!0-9].go"}})
	if !negated.Match("filex.go") {
		t.Error("expected negated character class to match")
	}
	if negated.Match("file7.go") {
		t.Error("negated character class unexpectedly matched")
	}
}

func TestMatcherNormalizesWindowsSeparators(t *testing.T) {
	m := NewMatcher([]Pattern{{Glob: "internal/generated/*.go"}})
	if !m.Match(`internal\generated\types.go`) {
		t.Error("expected Windows separators to match slash-relative patterns")
	}
}

func TestLoadEscapesCommentsNegationAndSpaces(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".covignore")
	content := "# comment\n\\#literal.go\n\\!literal.go\nname\\ with\\ spaces.go\ntrailing.go   \n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	m, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Match("#literal.go") {
		t.Error("expected escaped comment marker to be a literal pattern")
	}
	if m.Match("literal.go") {
		t.Error("escaped negation marker should not be treated as negation")
	}
	if !m.Match("name with spaces.go") {
		t.Error("expected escaped spaces to remain in the pattern")
	}
	if !m.Match("trailing.go") {
		t.Error("expected unescaped trailing spaces to be ignored")
	}
}

func BenchmarkMatch(b *testing.B) {
	m := NewMatcher([]Pattern{
		{Glob: "**/*.pb.go"},
		{Glob: "**/mock/**"},
		{Glob: "**/*_generated.go"},
		{Glob: "vendor/**"},
		{Glob: "!important.pb.go", Negate: true},
	})

	paths := []string{
		"internal/api/service.pb.go",
		"internal/handler.go",
		"mock/client.go",
		"cmd/main.go",
		"internal/gen/types_generated.go",
		"pkg/util/helpers.go",
		"vendor/github.com/foo/bar.go",
		"important.pb.go",
		"deep/nested/path/to/file.go",
		"another/deep/path/mock/thing.go",
	}

	for i := range b.N {
		m.Match(paths[i%len(paths)])
	}
}

func TestWithExcludes(t *testing.T) {
	base := NewMatcher([]Pattern{{Glob: "**/*.pb.go"}})
	m := WithExcludes(base, []string{"**/fixtures/**", "!important_fixture.go"})

	if !m.Match("api/foo.pb.go") {
		t.Error("expected base pattern to remain active")
	}
	if !m.Match("internal/fixtures/setup.go") {
		t.Error("expected CLI exclude to match")
	}
	if m.Match("important_fixture.go") {
		t.Error("expected CLI negation to re-include the file")
	}
}
