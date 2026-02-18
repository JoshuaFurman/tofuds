# tofuds

`tofuds` is a small Go CLI for inspecting local OpenTofu state and listing deployed UDS packages.

It is designed for Atmos-style component repositories where each component keeps local state files under `components/...`.

## Why this exists

When using OpenTofu + Atmos + the Defense Unicorns UDS provider, it can be hard to quickly answer:

- Which `uds_package` resources are currently in state?
- Which component owns each package?
- Which version is currently deployed?

`tofuds packages` gives a fast local-state snapshot without running `tofu` commands.

## Features

- Discovers local state files under a components directory.
- Extracts managed `uds_package` resources from Terraform/OpenTofu state JSON.
- Prints package name and version with component context.
- Supports table output (default) and JSON output.
- Optionally shows workspace as a dedicated column.
- Handles unreadable/malformed state files as warnings (non-fatal).

## Installation

### Build from source

```bash
go build -o tofuds .
```

Then run:

```bash
./tofuds packages --components-dir ./components
```

### Run without building

```bash
go run . packages --components-dir ./components
```

## Usage

### Command

```bash
tofuds packages [flags]
```

### Flags

- `--components-dir` (default `./components`): components root to scan
- `--format` (default `table`): `table` or `json`
- `--show-workspace` (default `false`): include workspace in table output

### Examples

```bash
go run . packages --components-dir ./components
go run . packages --components-dir ./components --show-workspace
go run . packages --components-dir ./components --format json
```

### Example output (table)

```text
COMPONENT_PATH                         PACKAGE                      VERSION
--------------                         -------                      -------
terraform/core-base                    core-base                    0.60.1
terraform/core-monitoring              core-monitoring              0.60.1
terraform/zarf-init                    init                         v0.71.1
```

### Example output (table + workspace)

```text
COMPONENT_PATH                         WORKSPACE  PACKAGE                      VERSION
--------------                         ---------  -------                      -------
terraform/core-base                    dev        core-base                    0.60.1
terraform/core-monitoring              dev        core-monitoring              0.60.1
terraform/zarf-init                    dev        init                         v0.71.1
```

## State discovery behavior

- Includes workspace state: `terraform.tfstate.d/<workspace>/terraform.tfstate`
- Includes flat state: `terraform.tfstate`
- Uses workspace `default` for flat state paths
- Ignores `.terraform/terraform.tfstate` metadata files

## Error behavior

- Invalid command/flag input returns non-zero exit.
- Individual state file read/parse errors are warnings to stderr.
- Valid command execution with no matching packages still exits successfully.

## Development

Run tests:

```bash
go test ./...
```

Build:

```bash
go build ./...
```

## Project layout

- `main.go`: CLI entrypoint
- `cmd/root.go`: Cobra root command
- `cmd/packages.go`: `packages` command
- `internal/discovery/state_files.go`: state discovery and path metadata
- `internal/state/parser.go`: state parsing and package extraction
- `internal/output/table.go`: table rendering
- `internal/output/json.go`: JSON rendering
- `internal/model/types.go`: shared model types
- `testdata/states/*`: parser fixtures

## Roadmap

- `--component <glob>` filter
- `--package <name>` filter
- `--show-source` option
- `--strict` warnings-as-errors mode
- optional remote-state mode using `tofu state pull`
