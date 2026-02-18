package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"tofuds/internal/model"
)

// RenderTable writes package records in a human-readable tabular format.
func RenderTable(w io.Writer, records []model.PackageRecord, showWorkspace bool) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	headers := []string{"COMPONENT_PATH", "PACKAGE", "VERSION"}
	if showWorkspace {
		headers = []string{"COMPONENT_PATH", "WORKSPACE", "PACKAGE", "VERSION"}
	}

	if _, err := fmt.Fprintln(tw, strings.Join(headers, "\t")); err != nil {
		return err
	}

	separator := make([]string, 0, len(headers))
	for _, header := range headers {
		separator = append(separator, strings.Repeat("-", len(header)))
	}

	if _, err := fmt.Fprintln(tw, strings.Join(separator, "\t")); err != nil {
		return err
	}

	for _, record := range records {
		if showWorkspace {
			if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", record.ComponentPath, record.Workspace, record.Package, record.Version); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\n", record.ComponentPath, record.Package, record.Version); err != nil {
				return err
			}
		}
	}

	return tw.Flush()
}
