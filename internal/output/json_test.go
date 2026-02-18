package output

import (
	"bytes"
	"encoding/json"
	"testing"

	"tofuds/internal/model"
)

func TestRenderJSONIncludesWorkspace(t *testing.T) {
	records := []model.PackageRecord{
		{ComponentPath: "terraform/core-base", Workspace: "default", Package: "core-base", Version: "0.60.1"},
	}

	var out bytes.Buffer
	if err := RenderJSON(&out, records); err != nil {
		t.Fatalf("RenderJSON returned error: %v", err)
	}

	var decoded []map[string]any
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}

	if len(decoded) != 1 {
		t.Fatalf("expected 1 json record, got %d", len(decoded))
	}

	if decoded[0]["workspace"] != "default" {
		t.Fatalf("expected workspace %q, got %#v", "default", decoded[0]["workspace"])
	}
}
