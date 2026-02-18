package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseUDSPackagesExtractsManagedUDSPackages(t *testing.T) {
	data := []byte(`{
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
	    },
	    {
	      "mode": "data",
	      "type": "uds_package",
	      "instances": [
	        {
	          "attributes": {
	            "name": "ignore-me",
	            "version": "1.2.3"
	          }
	        }
	      ]
	    }
	  ]
	}`)

	packages, warnings, err := ParseUDSPackages(data)
	if err != nil {
		t.Fatalf("ParseUDSPackages returned error: %v", err)
	}

	if len(warnings) != 0 {
		t.Fatalf("expected no warnings, got %v", warnings)
	}

	if len(packages) != 1 {
		t.Fatalf("expected 1 package, got %d", len(packages))
	}

	if packages[0].Name != "core-base" {
		t.Fatalf("expected package name %q, got %q", "core-base", packages[0].Name)
	}

	if packages[0].Version != "0.60.1" {
		t.Fatalf("expected package version %q, got %q", "0.60.1", packages[0].Version)
	}
}

func TestParseUDSPackagesUsesVersionFallbackOrder(t *testing.T) {
	data := []byte(`{
	  "resources": [
	    {
	      "mode": "managed",
	      "type": "uds_package",
	      "instances": [
	        {
	          "attributes": {
	            "name": "metadata-version",
	            "version": "",
	            "metadata": {
	              "version": "1.2.3"
	            },
	            "source": ""
	          }
	        },
	        {
	          "attributes": {
	            "name": "oci-tag-version",
	            "version": "",
	            "metadata": {
	              "version": ""
	            },
	            "source": "oci://ghcr.io/example/packages/demo:2.3.4-upstream"
	          }
	        },
	        {
	          "attributes": {
	            "name": "filename-version",
	            "version": "",
	            "metadata": {
	              "version": ""
	            },
	            "source": "../package/demo/zarf-package-demo-arm64-3.4.5.tar.zst"
	          }
	        }
	      ]
	    }
	  ]
	}`)

	packages, warnings, err := ParseUDSPackages(data)
	if err != nil {
		t.Fatalf("ParseUDSPackages returned error: %v", err)
	}

	if len(warnings) != 0 {
		t.Fatalf("expected no warnings, got %v", warnings)
	}

	if len(packages) != 3 {
		t.Fatalf("expected 3 packages, got %d", len(packages))
	}

	if packages[0].Version != "1.2.3" {
		t.Fatalf("expected metadata fallback version %q, got %q", "1.2.3", packages[0].Version)
	}

	if packages[1].Version != "2.3.4-upstream" {
		t.Fatalf("expected source tag fallback version %q, got %q", "2.3.4-upstream", packages[1].Version)
	}

	if packages[2].Version != "3.4.5" {
		t.Fatalf("expected filename fallback version %q, got %q", "3.4.5", packages[2].Version)
	}
}

func TestParseUDSPackagesWarnsForMissingNameAndVersion(t *testing.T) {
	data := []byte(`{
	  "resources": [
	    {
	      "mode": "managed",
	      "type": "uds_package",
	      "instances": [
	        {
	          "attributes": {
	            "name": "",
	            "version": "1.0.0"
	          }
	        },
	        {
	          "attributes": {
	            "name": "no-version",
	            "version": "",
	            "metadata": {
	              "version": ""
	            },
	            "source": ""
	          }
	        }
	      ]
	    }
	  ]
	}`)

	packages, warnings, err := ParseUDSPackages(data)
	if err != nil {
		t.Fatalf("ParseUDSPackages returned error: %v", err)
	}

	if len(packages) != 1 {
		t.Fatalf("expected 1 package, got %d", len(packages))
	}

	if packages[0].Name != "no-version" {
		t.Fatalf("expected package name %q, got %q", "no-version", packages[0].Name)
	}

	if packages[0].Version != "unknown" {
		t.Fatalf("expected package version %q, got %q", "unknown", packages[0].Version)
	}

	if len(warnings) != 2 {
		t.Fatalf("expected 2 warnings, got %d (%v)", len(warnings), warnings)
	}
}

func TestParseUDSPackagesReturnsErrorForInvalidJSON(t *testing.T) {
	_, _, err := ParseUDSPackages([]byte("{"))
	if err == nil {
		t.Fatal("expected parse error for invalid JSON")
	}
}

func TestParseUDSPackagesFixtureCoreBase(t *testing.T) {
	data := readFixture(t, "core-base-dev.tfstate.json")

	packages, warnings, err := ParseUDSPackages(data)
	if err != nil {
		t.Fatalf("ParseUDSPackages returned error: %v", err)
	}

	if len(warnings) != 0 {
		t.Fatalf("expected no warnings, got %v", warnings)
	}

	if len(packages) != 1 {
		t.Fatalf("expected 1 package, got %d", len(packages))
	}

	if packages[0].Name != "core-base" {
		t.Fatalf("expected package name %q, got %q", "core-base", packages[0].Name)
	}

	if packages[0].Version != "0.60.1" {
		t.Fatalf("expected package version %q, got %q", "0.60.1", packages[0].Version)
	}
}

func TestParseUDSPackagesFixtureZarfInit(t *testing.T) {
	data := readFixture(t, "zarf-init-dev.tfstate.json")

	packages, warnings, err := ParseUDSPackages(data)
	if err != nil {
		t.Fatalf("ParseUDSPackages returned error: %v", err)
	}

	if len(warnings) != 0 {
		t.Fatalf("expected no warnings, got %v", warnings)
	}

	if len(packages) != 1 {
		t.Fatalf("expected 1 package, got %d", len(packages))
	}

	if packages[0].Name != "init" {
		t.Fatalf("expected package name %q, got %q", "init", packages[0].Name)
	}

	if packages[0].Version != "v0.71.1" {
		t.Fatalf("expected package version %q, got %q", "v0.71.1", packages[0].Version)
	}
}

func TestParseUDSPackagesFixtureNoUDSPackage(t *testing.T) {
	data := readFixture(t, "no-uds-package.tfstate.json")

	packages, warnings, err := ParseUDSPackages(data)
	if err != nil {
		t.Fatalf("ParseUDSPackages returned error: %v", err)
	}

	if len(warnings) != 0 {
		t.Fatalf("expected no warnings, got %v", warnings)
	}

	if len(packages) != 0 {
		t.Fatalf("expected 0 packages, got %d", len(packages))
	}
}

func TestParseUDSPackagesFixtureMalformedJSON(t *testing.T) {
	data := readFixture(t, "malformed.tfstate.json")

	_, _, err := ParseUDSPackages(data)
	if err == nil {
		t.Fatal("expected parse error for malformed fixture")
	}
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()

	fixturePath := filepath.Join("..", "..", "testdata", "states", name)
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("os.ReadFile(%q): %v", fixturePath, err)
	}

	return data
}
