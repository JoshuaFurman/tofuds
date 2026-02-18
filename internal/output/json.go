package output

import (
	"encoding/json"
	"io"

	"tofuds/internal/model"
)

type jsonRecord struct {
	ComponentPath string `json:"component_path"`
	Workspace     string `json:"workspace"`
	Package       string `json:"package"`
	Version       string `json:"version"`
}

// RenderJSON writes package records as pretty-printed JSON.
func RenderJSON(w io.Writer, records []model.PackageRecord) error {
	encoded := make([]jsonRecord, 0, len(records))
	for _, record := range records {
		encoded = append(encoded, jsonRecord{
			ComponentPath: record.ComponentPath,
			Workspace:     record.Workspace,
			Package:       record.Package,
			Version:       record.Version,
		})
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(encoded)
}
