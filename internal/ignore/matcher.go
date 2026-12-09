package ignore

import "strings"

type Pattern struct {
	Glob          string
	Negate        bool
	Anchored      bool
	DirectoryOnly bool
}

type Matcher struct {
	patterns []Pattern
}

func NewMatcher(patterns []Pattern) *Matcher {
	return &Matcher{patterns: patterns}
}

func (m *Matcher) Match(path string) bool {
	ignored := false
	for _, p := range m.patterns {
		if globMatch(p, path) {
			ignored = !p.Negate
		}
	}
	return ignored
}

func (m *Matcher) Empty() bool {
	return len(m.patterns) == 0
}

func (m *Matcher) Patterns() []Pattern {
	return m.patterns
}

func WithExcludes(base *Matcher, excludes []string) *Matcher {
	patterns := append([]Pattern(nil), base.Patterns()...)
	for _, exclude := range excludes {
		glob := strings.TrimSpace(exclude)
		if glob == "" {
			continue
		}
		negate := false
		if strings.HasPrefix(glob, "!") {
			negate = true
			glob = strings.TrimPrefix(glob, "!")
		}
		if glob != "" {
			patterns = append(patterns, Pattern{Glob: glob, Negate: negate})
		}
	}
	return NewMatcher(patterns)
}
