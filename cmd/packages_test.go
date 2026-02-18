package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunPackagesTableOutputWithWorkspace(t *testing.T) {
	componentsDir := t.TempDir()
	statePath := filepath.Join(componentsDir, "terraform", "core-base", "terraform.tfstate.d", "dev", "terraform.tfstate")
	writeStateFixture(t, statePath, `{
	  "resources": [
	    {
	      "mode": "managed",
	      "type": "uds_package",
	      "instances": [
	        {
	          "attributes": {
	            "name": "core-base",
	            "version": "0.60.1",
	            "source": "oci://ghcr.io/defenseunicorns/packages/uds/core-base:0.60.1-upstream"
	          }
	        }
	      ]
	    }
	  ]
	}`)

	var out bytes.Buffer
	var errOut bytes.Buffer

	err := runPackages(&out, &errOut, packagesOptions{
		componentsDir: componentsDir,
		format:        outputFormatTable,
		showWorkspace: true,
	})
	if err != nil {
		t.Fatalf("runPackages returned error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "WORKSPACE") || !strings.Contains(output, "dev") {
		t.Fatalf("expected workspace column and value in output, got: %q", output)
	}

	if !strings.Contains(output, "terraform/core-base") || !strings.Contains(output, "core-base") || !strings.Contains(output, "0.60.1") {
		t.Fatalf("expected package row in output, got: %q", output)
	}

	if errOut.Len() != 0 {
		t.Fatalf("expected no warnings, got: %q", errOut.String())
	}
}

func TestRunPackagesUsesDefaultWorkspaceForFlatStatePath(t *testing.T) {
	componentsDir := t.TempDir()
	statePath := filepath.Join(componentsDir, "terraform", "podinfo", "terraform.tfstate")
	writeStateFixture(t, statePath, `{
	  "resources": [
	    {
	      "mode": "managed",
	      "type": "uds_package",
	      "instances": [
	        {
	          "attributes": {
	            "name": "podinfo",
	            "version": "6.9.1",
	            "source": "../package/podinfo/zarf-package-podinfo-arm64-6.9.1.tar.zst"
	          }
	        }
	      ]
	    }
	  ]
	}`)

	var out bytes.Buffer
	var errOut bytes.Buffer

	err := runPackages(&out, &errOut, packagesOptions{
		componentsDir: componentsDir,
		format:        outputFormatTable,
		showWorkspace: true,
	})
	if err != nil {
		t.Fatalf("runPackages returned error: %v", err)
	}

	if !strings.Contains(out.String(), "default") {
		t.Fatalf("expected default workspace in output, got: %q", out.String())
	}
}

func TestRunPackagesReturnsErrorForInvalidFormat(t *testing.T) {
	err := runPackages(&bytes.Buffer{}, &bytes.Buffer{}, packagesOptions{format: "yaml", componentsDir: t.TempDir()})
	if err == nil {
		t.Fatal("expected error for invalid format")
	}
}

func TestRunPackagesWithRepositoryComponentsSample(t *testing.T) {
	componentsDir := filepath.Join("..", "components")
	if _, err := os.Stat(componentsDir); err != nil {
		if os.IsNotExist(err) {
			t.Skip("repository components sample not present")
		}
		t.Fatalf("os.Stat(%q): %v", componentsDir, err)
	}

	var out bytes.Buffer
	var errOut bytes.Buffer

	err := runPackages(&out, &errOut, packagesOptions{
		componentsDir: componentsDir,
		format:        outputFormatTable,
		showWorkspace: true,
	})
	if err != nil {
		t.Fatalf("runPackages returned error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "terraform/core-base") || !strings.Contains(output, "core-base") || !strings.Contains(output, "0.60.1") {
		t.Fatalf("expected core-base row in output, got: %q", output)
	}

	if !strings.Contains(output, "terraform/zarf-init") || !strings.Contains(output, "init") || !strings.Contains(output, "v0.71.1") {
		t.Fatalf("expected zarf-init row in output, got: %q", output)
	}

	if errOut.Len() != 0 {
		t.Fatalf("expected no warnings, got: %q", errOut.String())
	}
}

func writeStateFixture(t *testing.T, filePath string, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		t.Fatalf("os.MkdirAll(%q): %v", filePath, err)
	}

	if err := os.WriteFile(filePath, []byte(contents), 0o644); err != nil {
		t.Fatalf("os.WriteFile(%q): %v", filePath, err)
	}
}
