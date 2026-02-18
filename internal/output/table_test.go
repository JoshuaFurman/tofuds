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

	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) < 3 {
		t.Fatalf("expected header, separator, and at least one row, got: %q", output)
	}

	separatorLine := lines[1]
	if !strings.Contains(separatorLine, strings.Repeat("-", len("COMPONENT_PATH"))) ||
		!strings.Contains(separatorLine, strings.Repeat("-", len("PACKAGE"))) ||
		!strings.Contains(separatorLine, strings.Repeat("-", len("VERSION"))) {
		t.Fatalf("expected separator line after header, got: %q", separatorLine)
	}

	if !strings.Contains(lines[2], "terraform/core-base") || !strings.Contains(lines[2], "core-base") || !strings.Contains(lines[2], "0.60.1") {
		t.Fatalf("expected rendered data row after separator, got: %q", lines[2])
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

	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) < 3 {
		t.Fatalf("expected header, separator, and at least one row, got: %q", output)
	}

	separatorLine := lines[1]
	if !strings.Contains(separatorLine, strings.Repeat("-", len("COMPONENT_PATH"))) ||
		!strings.Contains(separatorLine, strings.Repeat("-", len("WORKSPACE"))) ||
		!strings.Contains(separatorLine, strings.Repeat("-", len("PACKAGE"))) ||
		!strings.Contains(separatorLine, strings.Repeat("-", len("VERSION"))) {
		t.Fatalf("expected separator line after header, got: %q", separatorLine)
	}

	if !strings.Contains(lines[2], "terraform/core-base") || !strings.Contains(lines[2], "dev") || !strings.Contains(lines[2], "core-base") {
		t.Fatalf("expected rendered data row after separator, got: %q", lines[2])
	}
}
