package ignore

import (
	"path"
	"strings"
)

func globMatch(pattern Pattern, name string) bool {
	name = strings.ReplaceAll(strings.TrimPrefix(name, "/"), "\\", "/")
	name = strings.TrimSuffix(name, "/")
	if name == "" {
		return false
	}

	glob := pattern.Glob
	glob = strings.TrimPrefix(glob, "/")
	glob = strings.TrimSuffix(glob, "/")
	if glob == "" {
		return false
	}

	nameParts := splitPath(name)
	globParts := splitPath(glob)

	if pattern.DirectoryOnly {
		if len(globParts) == 0 {
			return false
		}
		if pattern.Anchored || strings.Contains(glob, "/") {
			for i := 1; i < len(nameParts); i++ {
				if doMatch(globParts, nameParts[:i]) {
					return true
				}
			}
			return doMatch(globParts, nameParts)
		}
		for i := 0; i < len(nameParts)-1; i++ {
			if doMatch(globParts, nameParts[i:i+1]) {
				return true
			}
		}
		return false
	}

	if !pattern.Anchored && !strings.Contains(glob, "/") {
		return doMatch(globParts, nameParts[len(nameParts)-1:])
	}

	return doMatch(globParts, nameParts)
}

func splitPath(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.Trim(s, "/"), "/")
}

func doMatch(pattern, name []string) bool {
	if len(pattern) == 0 {
		return len(name) == 0
	}

	if pattern[0] == "**" {
		if len(pattern) == 1 {
			return len(name) > 0
		}
		for i := 0; i <= len(name); i++ {
			if doMatch(pattern[1:], name[i:]) {
				return true
			}
		}
		return false
	}

	if len(name) == 0 {
		return false
	}

	matched, err := path.Match(normalizeCharacterClass(pattern[0]), name[0])
	if err != nil || !matched {
		return false
	}
	return doMatch(pattern[1:], name[1:])
}

func normalizeCharacterClass(segment string) string {
	for i := 0; i < len(segment)-2; i++ {
		if segment[i] == '[' && segment[i+1] == '!' {
			return segment[:i+1] + "^" + segment[i+2:]
		}
	}
	return segment
}
