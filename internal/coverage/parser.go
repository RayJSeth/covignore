package coverage

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Entry struct {
	Raw     string
	File    string // extracted file path (package-qualified)
	NumStmt int
	Count   int
}

type Profile struct {
	Mode    string // e.g. "set", "count", "atomic"
	Entries []Entry
}

func Parse(r io.Reader) (*Profile, error) {
	return ParseWithSource(r, "coverage input")
}

func ParseWithSource(r io.Reader, source string) (*Profile, error) {
	scanner := bufio.NewScanner(r)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("read %s: %w", source, err)
		}
		return nil, fmt.Errorf("%s: empty coverage profile", source)
	}

	modeLine := strings.TrimSpace(scanner.Text())
	if !strings.HasPrefix(modeLine, "mode: ") {
		return nil, fmt.Errorf("%s:1: invalid coverage mode line %q", source, scanner.Text())
	}
	mode := strings.TrimSpace(strings.TrimPrefix(modeLine, "mode: "))
	if mode != "set" && mode != "count" && mode != "atomic" {
		return nil, fmt.Errorf("%s:1: unsupported coverage mode %q (expected set, count, or atomic)", source, mode)
	}

	var entries []Entry
	lineNumber := 1
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		file, numStmt, count, err := parseEntry(line)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", source, lineNumber, err)
		}
		entries = append(entries, Entry{Raw: scanner.Text(), File: file, NumStmt: numStmt, Count: count})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", source, err)
	}
	return &Profile{Mode: mode, Entries: entries}, nil
}

func parseEntry(line string) (string, int, int, error) {
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return "", 0, 0, fmt.Errorf("malformed coverage entry %q: expected <file:range> <numStmt> <count>", line)
	}
	location := parts[0]
	colon := strings.LastIndex(location, ":")
	if colon <= 0 {
		return "", 0, 0, fmt.Errorf("malformed coverage entry %q: missing file position", line)
	}
	file := location[:colon]
	position := location[colon+1:]
	if !validPosition(position) {
		return "", 0, 0, fmt.Errorf("malformed coverage entry %q: invalid position %q", line, position)
	}
	numStmt, err := strconv.Atoi(parts[1])
	if err != nil || numStmt < 1 {
		return "", 0, 0, fmt.Errorf("malformed coverage entry %q: numStmt must be a positive integer", line)
	}
	count, err := strconv.Atoi(parts[2])
	if err != nil || count < 0 {
		return "", 0, 0, fmt.Errorf("malformed coverage entry %q: count must be a non-negative integer", line)
	}
	return file, numStmt, count, nil
}

func validPosition(position string) bool {
	comma := strings.IndexByte(position, ',')
	if comma <= 0 || comma == len(position)-1 {
		return false
	}
	return validPoint(position[:comma]) && validPoint(position[comma+1:])
}

func validPoint(point string) bool {
	parts := strings.Split(point, ".")
	if len(parts) != 2 {
		return false
	}
	line, lineErr := strconv.Atoi(parts[0])
	column, columnErr := strconv.Atoi(parts[1])
	return lineErr == nil && columnErr == nil && line > 0 && column > 0
}
