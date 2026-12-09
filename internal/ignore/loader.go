package ignore

import (
	"bufio"
	"os"
	"strings"
)

func Load(path string) (*Matcher, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return NewMatcher(nil), nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var patterns []Pattern
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		line = trimTrailingUnescapedSpaces(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}

		negate := false
		if strings.HasPrefix(line, "!") {
			negate = true
			line = line[1:]
		}

		anchored := strings.HasPrefix(line, "/")
		directoryOnly := strings.HasSuffix(line, "/")
		if anchored {
			line = strings.TrimPrefix(line, "/")
		}
		if directoryOnly {
			line = strings.TrimSuffix(line, "/")
		}

		line = unescapePattern(line)
		if line == "" {
			continue
		}
		patterns = append(patterns, Pattern{
			Glob:          line,
			Negate:        negate,
			Anchored:      anchored,
			DirectoryOnly: directoryOnly,
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return NewMatcher(patterns), nil
}

func trimTrailingUnescapedSpaces(line string) string {
	for strings.HasSuffix(line, " ") {
		backslashes := 0
		for i := len(line) - 2; i >= 0 && line[i] == '\\'; i-- {
			backslashes++
		}
		if backslashes%2 == 1 {
			break
		}
		line = line[:len(line)-1]
	}
	return line
}

func unescapePattern(pattern string) string {
	replacer := strings.NewReplacer(`\#`, "#", `\!`, "!", `\ `, " ", `\\`, "\\")
	return replacer.Replace(pattern)
}
