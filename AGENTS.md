# AGENTS

## Project overview

`tofuds` is a Go CLI that helps UDS users quickly inspect local OpenTofu state and see which `uds_package` resources are currently deployed.

Primary use case:

- Run from a repo containing Atmos-style components.
- Scan local state files under `components`.
- Print package name/version with component context.

## Current capabilities

- `tofuds packages`
  - Scans for local `terraform.tfstate` files beneath a components directory.
  - Detects workspace from `terraform.tfstate.d/<workspace>/terraform.tfstate`.
  - Uses `default` workspace when state path is flat `terraform.tfstate`.
  - Ignores `.terraform/terraform.tfstate` metadata files.
  - Extracts managed `uds_package` instances and prints:
    - table output by default
    - JSON with `--format json`
    - optional workspace column with `--show-workspace`

## Architecture map

- `main.go`: executable entrypoint
- `cmd/root.go`: Cobra root command bootstrap
- `cmd/packages.go`: `packages` command orchestration
- `internal/discovery/state_files.go`: state-file discovery + path metadata derivation
- `internal/state/parser.go`: Terraform state JSON parsing + `uds_package` extraction
- `internal/output/table.go`: human-readable tabular output
- `internal/output/json.go`: JSON output renderer
- `internal/model/types.go`: shared record structs
- `testdata/states/*`: reusable state fixtures

## Development workflow

- Run tests:

```bash
go test ./...
```

- Build all packages:

```bash
go build ./...
```

- Try command locally:

```bash
go run . packages --components-dir ./components
go run . packages --components-dir ./components --show-workspace
go run . packages --components-dir ./components --format json
```

## Important behavior constraints

- Treat unreadable or malformed individual state files as non-fatal warnings.
- Keep command exit successful for valid invocations, including no-results scenarios.
- Keep output deterministic (sorted by component, workspace, package, version).
- Avoid introducing a dependency on `tofu` execution for local-state mode.

## Near-term roadmap

- Add `--component <glob>` filtering.
- Add `--package <name>` filtering.
- Add `--show-source` output option.
- Add `--strict` mode for warning-to-error behavior.
- Add optional remote-state support via `tofu state pull`.
