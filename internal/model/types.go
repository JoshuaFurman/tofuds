package model

// StateFile describes a discovered Terraform state path and metadata derived from
// the path layout.
type StateFile struct {
	Path          string
	ComponentPath string
	Workspace     string
}

// PackageRecord is an output-ready representation of a deployed UDS package.
type PackageRecord struct {
	ComponentPath string
	Workspace     string
	Package       string
	Version       string
	Source        string
	StateFile     string
}
