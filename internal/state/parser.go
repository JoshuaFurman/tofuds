package state

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var filenameVersionPattern = regexp.MustCompile(`(?:^|[-_])(v?\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?)`)

// ParsedPackage captures package details parsed from a state file.
type ParsedPackage struct {
	Name    string
	Version string
	Source  string
}

type terraformState struct {
	Resources []terraformResource `json:"resources"`
}

type terraformResource struct {
	Mode      string              `json:"mode"`
	Type      string              `json:"type"`
	Instances []terraformInstance `json:"instances"`
}

type terraformInstance struct {
	Attributes packageAttributes `json:"attributes"`
}

type packageAttributes struct {
	Name     string          `json:"name"`
	Version  string          `json:"version"`
	Source   string          `json:"source"`
	Metadata packageMetadata `json:"metadata"`
}

type packageMetadata struct {
	Version string `json:"version"`
}

// ParseUDSPackages extracts managed uds_package instances from a state file.
// It returns extracted packages, non-fatal warnings, and a fatal parse error (if any).
func ParseUDSPackages(data []byte) ([]ParsedPackage, []string, error) {
	var state terraformState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, nil, fmt.Errorf("decode json: %w", err)
	}

	warnings := make([]string, 0)
	packages := make([]ParsedPackage, 0)

	for _, resource := range state.Resources {
		if resource.Mode != "managed" || resource.Type != "uds_package" {
			continue
		}

		for idx, instance := range resource.Instances {
			name := strings.TrimSpace(instance.Attributes.Name)
			if name == "" {
				warnings = append(warnings, fmt.Sprintf("skipping uds_package instance %d with empty name", idx))
				continue
			}

			source := strings.TrimSpace(instance.Attributes.Source)
			version := strings.TrimSpace(instance.Attributes.Version)
			if version == "" {
				version = strings.TrimSpace(instance.Attributes.Metadata.Version)
			}
			if version == "" {
				version = parseVersionFromSource(source)
			}
			if version == "" {
				version = "unknown"
				warnings = append(warnings, fmt.Sprintf("package %q has no version in state; using %q", name, version))
			}

			packages = append(packages, ParsedPackage{
				Name:    name,
				Version: version,
				Source:  source,
			})
		}
	}

	return packages, warnings, nil
}

func parseVersionFromSource(source string) string {
	source = strings.TrimSpace(source)
	if source == "" {
		return ""
	}

	if strings.Contains(source, "://") {
		lastSlash := strings.LastIndex(source, "/")
		lastColon := strings.LastIndex(source, ":")
		if lastColon > lastSlash && lastColon+1 < len(source) {
			return strings.TrimSpace(source[lastColon+1:])
		}
		return ""
	}

	return parseVersionFromFilename(source)
}

func parseVersionFromFilename(source string) string {
	base := filepath.Base(source)
	matches := filenameVersionPattern.FindAllStringSubmatch(base, -1)
	if len(matches) == 0 {
		return ""
	}

	return strings.TrimSpace(matches[len(matches)-1][1])
}
