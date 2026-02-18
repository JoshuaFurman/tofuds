package output

import (
	"bytes"
	"strings"
	"testing"

	"tofuds/internal/model"
)

func TestRenderTableWithoutWorkspaceColumn(t *testing.T) {
	records := []model.PackageRecord{
		{ComponentPath: "terraform/core-base", Workspace: "dev", Package: "core-base", Version: "0.60.1"},
	}

	var out bytes.Buffer
	if err := RenderTable(&out, records, false); err != nil {
		t.Fatalf("RenderTable returned error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "COMPONENT_PATH") || !strings.Contains(output, "PACKAGE") || !strings.Contains(output, "VERSION") {
		t.Fatalf("expected header columns in output, got: %q", output)
	}

	if strings.Contains(output, "WORKSPACE") {
		t.Fatalf("did not expect WORKSPACE column when showWorkspace=false, got: %q", output)
	}
}

func TestRenderTableWithWorkspaceColumn(t *testing.T) {
	records := []model.PackageRecord{
		{ComponentPath: "terraform/core-base", Workspace: "dev", Package: "core-base", Version: "0.60.1"},
	}

	var out bytes.Buffer
	if err := RenderTable(&out, records, true); err != nil {
		t.Fatalf("RenderTable returned error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "WORKSPACE") {
		t.Fatalf("expected WORKSPACE column in output, got: %q", output)
	}

	if !strings.Contains(output, "terraform/core-base") || !strings.Contains(output, "dev") || !strings.Contains(output, "core-base") {
		t.Fatalf("expected rendered data row, got: %q", output)
	}
}
