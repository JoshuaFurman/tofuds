package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverStateFilesFindsWorkspaceAndDefaultStates(t *testing.T) {
	componentsDir := t.TempDir()

	writeTestFile(t, filepath.Join(componentsDir, "terraform", "core-base", "terraform.tfstate.d", "dev", "terraform.tfstate"), "{}")
	writeTestFile(t, filepath.Join(componentsDir, "terraform", "core-base", ".terraform", "terraform.tfstate"), "{}")
	writeTestFile(t, filepath.Join(componentsDir, "terraform", "podinfo", "terraform.tfstate"), "{}")

	stateFiles, err := DiscoverStateFiles(componentsDir)
	if err != nil {
		t.Fatalf("DiscoverStateFiles returned error: %v", err)
	}

	if len(stateFiles) != 2 {
		t.Fatalf("expected 2 state files, got %d", len(stateFiles))
	}

	got := map[string]struct {
		component string
		workspace string
	}{}

	for _, stateFile := range stateFiles {
		relPath, relErr := filepath.Rel(componentsDir, stateFile.Path)
		if relErr != nil {
			t.Fatalf("filepath.Rel returned error: %v", relErr)
		}

		got[filepath.ToSlash(relPath)] = struct {
			component string
			workspace string
		}{
			component: stateFile.ComponentPath,
			workspace: stateFile.Workspace,
		}
	}

	assertMetadata(t, got, "terraform/core-base/terraform.tfstate.d/dev/terraform.tfstate", "terraform/core-base", "dev")
	assertMetadata(t, got, "terraform/podinfo/terraform.tfstate", "terraform/podinfo", defaultWorkspace)
}

func TestDiscoverStateFilesErrorsForMissingDirectory(t *testing.T) {
	_, err := DiscoverStateFiles(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected an error for missing components directory")
	}
}

func assertMetadata(t *testing.T, got map[string]struct {
	component string
	workspace string
}, relPath, wantComponent, wantWorkspace string) {
	t.Helper()

	metadata, exists := got[relPath]
	if !exists {
		t.Fatalf("expected discovered state file %q", relPath)
	}

	if metadata.component != wantComponent {
		t.Fatalf("component path for %q: expected %q, got %q", relPath, wantComponent, metadata.component)
	}

	if metadata.workspace != wantWorkspace {
		t.Fatalf("workspace for %q: expected %q, got %q", relPath, wantWorkspace, metadata.workspace)
	}
}

func writeTestFile(t *testing.T, filePath string, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		t.Fatalf("os.MkdirAll(%q): %v", filePath, err)
	}

	if err := os.WriteFile(filePath, []byte(contents), 0o644); err != nil {
		t.Fatalf("os.WriteFile(%q): %v", filePath, err)
	}
}
