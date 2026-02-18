package cmd

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"tofuds/internal/discovery"
	"tofuds/internal/model"
	"tofuds/internal/output"
	"tofuds/internal/state"
)

const (
	outputFormatJSON  = "json"
	outputFormatTable = "table"
)

type packagesOptions struct {
	componentsDir string
	format        string
	showWorkspace bool
}

func newPackagesCmd() *cobra.Command {
	opts := &packagesOptions{}

	cmd := &cobra.Command{
		Use:   "packages",
		Short: "List deployed uds_package resources from local state",
		Long:  "Read local OpenTofu state files under an Atmos components directory and list deployed uds_package resources.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runPackages(cmd.OutOrStdout(), cmd.ErrOrStderr(), *opts)
		},
	}

	cmd.Flags().StringVar(
		&opts.componentsDir,
		"components-dir",
		"./components",
		"Path to the Atmos components directory",
	)
	cmd.Flags().StringVar(
		&opts.format,
		"format",
		outputFormatTable,
		"Output format: table or json",
	)
	cmd.Flags().BoolVar(
		&opts.showWorkspace,
		"show-workspace",
		false,
		"Include workspace as a table column",
	)

	return cmd
}

func runPackages(out io.Writer, errOut io.Writer, opts packagesOptions) error {
	format := strings.ToLower(strings.TrimSpace(opts.format))
	if format != outputFormatTable && format != outputFormatJSON {
		return fmt.Errorf("invalid --format %q: supported values are %q or %q", opts.format, outputFormatTable, outputFormatJSON)
	}

	stateFiles, err := discovery.DiscoverStateFiles(opts.componentsDir)
	if err != nil {
		return err
	}

	var warnings []string
	records := make([]model.PackageRecord, 0)

	for _, stateFile := range stateFiles {
		data, readErr := os.ReadFile(stateFile.Path)
		if readErr != nil {
			warnings = append(warnings, fmt.Sprintf("%s: unable to read state file: %v", stateFile.Path, readErr))
			continue
		}

		packages, parseWarnings, parseErr := state.ParseUDSPackages(data)
		if parseErr != nil {
			warnings = append(warnings, fmt.Sprintf("%s: unable to parse state file: %v", stateFile.Path, parseErr))
			continue
		}

		for _, warning := range parseWarnings {
			warnings = append(warnings, fmt.Sprintf("%s: %s", stateFile.Path, warning))
		}

		for _, pkg := range packages {
			records = append(records, model.PackageRecord{
				ComponentPath: stateFile.ComponentPath,
				Workspace:     stateFile.Workspace,
				Package:       pkg.Name,
				Version:       pkg.Version,
				Source:        pkg.Source,
				StateFile:     stateFile.Path,
			})
		}
	}

	sort.Slice(records, func(i, j int) bool {
		if records[i].ComponentPath != records[j].ComponentPath {
			return records[i].ComponentPath < records[j].ComponentPath
		}
		if records[i].Workspace != records[j].Workspace {
			return records[i].Workspace < records[j].Workspace
		}
		if records[i].Package != records[j].Package {
			return records[i].Package < records[j].Package
		}
		return records[i].Version < records[j].Version
	})

	switch format {
	case outputFormatTable:
		if len(records) == 0 {
			if _, err := fmt.Fprintln(out, "No uds_package resources found in local state."); err != nil {
				return fmt.Errorf("write output: %w", err)
			}
		} else {
			if err := output.RenderTable(out, records, opts.showWorkspace); err != nil {
				return fmt.Errorf("render table output: %w", err)
			}
		}
	case outputFormatJSON:
		if err := output.RenderJSON(out, records); err != nil {
			return fmt.Errorf("render json output: %w", err)
		}
	}

	for _, warning := range warnings {
		if _, err := fmt.Fprintf(errOut, "warning: %s\n", warning); err != nil {
			return fmt.Errorf("write warning: %w", err)
		}
	}

	return nil
}
