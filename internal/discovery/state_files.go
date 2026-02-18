package discovery

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"tofuds/internal/model"
)

const defaultWorkspace = "default"

// DiscoverStateFiles scans a components directory for local Terraform state
// files and returns each file with derived component/workspace metadata.
func DiscoverStateFiles(componentsDir string) ([]model.StateFile, error) {
	if strings.TrimSpace(componentsDir) == "" {
		return nil, errors.New("--components-dir cannot be empty")
	}

	componentsDir = filepath.Clean(componentsDir)
	info, err := os.Stat(componentsDir)
	if err != nil {
		return nil, fmt.Errorf("access components directory %q: %w", componentsDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("components path %q is not a directory", componentsDir)
	}

	stateFiles := make([]model.StateFile, 0)

	err = filepath.WalkDir(componentsDir, func(currentPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			if entry.Name() == ".terraform" {
				return fs.SkipDir
			}
			return nil
		}

		if entry.Name() != "terraform.tfstate" {
			return nil
		}

		relPath, err := filepath.Rel(componentsDir, currentPath)
		if err != nil {
			return err
		}

		componentPath, workspace, ok := deriveMetadata(relPath)
		if !ok {
			return nil
		}

		stateFiles = append(stateFiles, model.StateFile{
			Path:          currentPath,
			ComponentPath: componentPath,
			Workspace:     workspace,
		})

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("discover state files: %w", err)
	}

	sort.Slice(stateFiles, func(i, j int) bool {
		if stateFiles[i].ComponentPath != stateFiles[j].ComponentPath {
			return stateFiles[i].ComponentPath < stateFiles[j].ComponentPath
		}
		if stateFiles[i].Workspace != stateFiles[j].Workspace {
			return stateFiles[i].Workspace < stateFiles[j].Workspace
		}
		return stateFiles[i].Path < stateFiles[j].Path
	})

	return stateFiles, nil
}

func deriveMetadata(relativePath string) (componentPath string, workspace string, ok bool) {
	normalized := filepath.ToSlash(filepath.Clean(relativePath))
	parts := strings.Split(normalized, "/")
	if len(parts) == 0 {
		return "", "", false
	}

	if parts[len(parts)-1] != "terraform.tfstate" {
		return "", "", false
	}

	for i, part := range parts {
		if part != "terraform.tfstate.d" {
			continue
		}

		if i+2 != len(parts)-1 {
			return "", "", false
		}

		workspace = strings.TrimSpace(parts[i+1])
		if workspace == "" {
			return "", "", false
		}

		componentPath = normalizeComponentPath(parts[:i])
		return componentPath, workspace, true
	}

	componentPath = normalizeComponentPath(parts[:len(parts)-1])
	return componentPath, defaultWorkspace, true
}

func normalizeComponentPath(parts []string) string {
	if len(parts) == 0 {
		return "."
	}

	return path.Clean(strings.Join(parts, "/"))
}
