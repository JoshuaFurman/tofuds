package output

import (
	"fmt"
	"io"
	"text/tabwriter"

	"tofuds/internal/model"
)

// RenderTable writes package records in a human-readable tabular format.
func RenderTable(w io.Writer, records []model.PackageRecord, showWorkspace bool) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	if showWorkspace {
		if _, err := fmt.Fprintln(tw, "COMPONENT_PATH\tWORKSPACE\tPACKAGE\tVERSION"); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintln(tw, "COMPONENT_PATH\tPACKAGE\tVERSION"); err != nil {
			return err
		}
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
