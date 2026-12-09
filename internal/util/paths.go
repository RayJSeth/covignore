package util

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ModuleInfo struct {
	Path string
	Dir  string
}

func ModulePath() (string, error) {
	cmd := exec.Command("go", "list", "-m")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func ModuleRoot() (*ModuleInfo, error) {
	cmd := exec.Command("go", "list", "-m", "-json")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var info struct {
		Path string `json:"Path"`
		Dir  string `json:"Dir"`
	}
	if err := json.Unmarshal(out, &info); err != nil {
		return nil, err
	}
	dir, err := canonicalDir(info.Dir)
	if err != nil {
		return nil, fmt.Errorf("resolving module directory: %w", err)
	}
	return &ModuleInfo{Path: info.Path, Dir: dir}, nil
}

func WorkspaceModules() ([]ModuleInfo, error) {
	workDir := findGoWorkDir()
	if workDir == "" {
		return nil, nil
	}

	cmd := exec.Command("go", "list", "-m", "-json", "all")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("listing workspace modules: %w", err)
	}

	canonicalWorkDir, err := canonicalDir(workDir)
	if err != nil {
		return nil, fmt.Errorf("resolving workspace directory: %w", err)
	}

	var modules []ModuleInfo
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for {
		var info struct {
			Path string `json:"Path"`
			Dir  string `json:"Dir"`
		}
		if err := dec.Decode(&info); err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("decoding workspace module metadata: %w", err)
		}
		if info.Dir == "" {
			continue
		}
		canonicalDir, err := canonicalDir(info.Dir)
		if err != nil {
			continue
		}
		if pathWithinDir(canonicalDir, canonicalWorkDir) {
			modules = append(modules, ModuleInfo{Path: info.Path, Dir: canonicalDir})
		}
	}
	return modules, nil
}

func findGoWorkDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return findGoWorkDirFrom(dir)
}

func findGoWorkDirFrom(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func FindCovignore(moduleDir string) string {
	const covignoreFile = ".covignore"

	originalModuleDir, originalErr := filepath.Abs(moduleDir)
	if originalErr == nil {
		originalModuleDir = filepath.Clean(originalModuleDir)
		if found := findNearestCovignore(originalModuleDir, covignoreFile); found != "" {
			return found
		}
	}

	canonicalModuleDir, err := canonicalDir(moduleDir)
	if err == nil {
		if found := findNearestCovignore(canonicalModuleDir, covignoreFile); found != "" {
			return found
		}
	}

	if _, err := os.Stat(covignoreFile); err == nil {
		return covignoreFile
	}
	return covignoreFile
}

func findNearestCovignore(moduleDir, covignoreFile string) string {
	stopDir := moduleDir
	if workDir := findGoWorkDirFrom(moduleDir); workDir != "" {
		stopDir = filepath.Clean(workDir)
	}

	for dir := moduleDir; ; dir = filepath.Dir(dir) {
		candidate := filepath.Join(dir, covignoreFile)
		if _, err := os.Stat(candidate); err == nil {
			cwd, cwdErr := os.Getwd()
			if cwdErr == nil {
				canonicalCwd, cwdErr := canonicalDir(cwd)
				canonicalDir, dirErr := canonicalDir(dir)
				if cwdErr == nil && dirErr == nil && canonicalCwd == canonicalDir {
					return covignoreFile
				}
			}
			return candidate
		}
		if dir == stopDir {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir || (stopDir != moduleDir && !pathWithinDir(parent, stopDir)) {
			break
		}
	}
	return ""
}

func canonicalDir(dir string) (string, error) {
	if dir == "" {
		return "", fmt.Errorf("empty directory")
	}
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err == nil {
		absolute = resolved
	}
	return filepath.Clean(absolute), nil
}

func pathWithinDir(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
