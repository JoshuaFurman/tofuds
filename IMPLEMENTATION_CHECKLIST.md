# tofuds `packages` MVP Implementation Checklist

This checklist turns the brainstormed plan into concrete implementation work for the first usable release.

## Scope

- Goal: build `tofuds packages` to inspect local OpenTofu state and print deployed `uds_package` resources.
- Default columns: `COMPONENT_PATH`, `PACKAGE`, `VERSION`.
- Optional column via flag: `WORKSPACE` (`--show-workspace`), with `default` for non-workspace state paths.
- Input source for MVP: local state files only (no remote backend pulls yet).

## Non-goals (for MVP)

- No calls to `tofu` or `atmos` commands.
- No remote state support.
- No package health/status checks against cluster.

## Observed repo reference structure

- Components root: `components/terraform/*`.
- Atmos-style workspace state path (target): `components/terraform/<component>/terraform.tfstate.d/<workspace>/terraform.tfstate`.
- Internal Terraform metadata state path (ignore): `components/terraform/<component>/.terraform/terraform.tfstate`.
- Example real state file: `components/terraform/core-base/terraform.tfstate.d/dev/terraform.tfstate`.

## Proposed file layout

- `main.go` (CLI entrypoint and command wiring)
- `internal/discovery/state_files.go` (state file discovery and path metadata)
- `internal/state/parser.go` (state JSON parsing and `uds_package` extraction)
- `internal/output/table.go` (table rendering)
- `internal/output/json.go` (JSON output rendering)
- `internal/model/types.go` (shared structs)
- `internal/.../*_test.go` (unit tests)
- `testdata/states/...` (small fixture states for tests)

## Data model checklist

- [x] Define `PackageRecord` model:
  - [x] `ComponentPath string`
  - [x] `Workspace string`
  - [x] `Package string`
  - [x] `Version string`
  - [x] `Source string` (kept for future flags; not required to print in MVP)
  - [x] `StateFile string` (for warnings/debugging)
- [x] Define state parsing structs (minimal subset only):
  - [x] top-level `resources[]`
  - [x] resource fields `mode`, `type`, `instances[]`
  - [x] instance `attributes` with `name`, `version`, `metadata.version`, `source`

## CLI contract checklist

- [x] Add root command and `packages` subcommand.
- [x] Add `--components-dir` (default `./components`).
- [x] Add `--format` (`table|json`, default `table`).
- [x] Add `--show-workspace` (default `false`).
- [x] Validate format values with clear user error message.

## State discovery checklist

- [x] Recursively discover candidate state files under `--components-dir`.
- [x] Include patterns:
  - [x] `**/terraform.tfstate`
  - [x] `**/terraform.tfstate.d/*/terraform.tfstate`
- [x] Exclude known noise paths:
  - [x] any path containing `/.terraform/`
  - [x] backup/temp files (`*.backup`, `*.tmp`) if encountered
- [x] For each discovered file, compute:
  - [x] `workspace` from `terraform.tfstate.d/<workspace>/terraform.tfstate`
  - [x] fallback workspace `default`
  - [x] `component_path` relative to `--components-dir` and stripped of state suffixes

## State parsing and extraction checklist

- [x] Parse each candidate file as JSON.
- [x] If parse fails, emit warning to stderr and continue.
- [x] Filter resources:
  - [x] `mode == "managed"`
  - [x] `type == "uds_package"`
- [x] Iterate all resource instances (support multiple instances).
- [x] Extract package fields with fallback order:
  - [x] `package = attributes.name`
  - [x] `version = attributes.version`
  - [x] fallback `version = attributes.metadata.version` when needed
  - [x] optional fallback parse from `attributes.source` tag if version still empty
- [x] Skip records with missing package name and emit warning.

## Output checklist

- [x] Sort records by `component_path`, `workspace`, `package`.
- [x] Table output (default):
  - [x] without `--show-workspace`: `COMPONENT_PATH  PACKAGE  VERSION`
  - [x] with `--show-workspace`: `COMPONENT_PATH  WORKSPACE  PACKAGE  VERSION`
- [x] JSON output:
  - [x] include `workspace` field always (even if `default`)
  - [x] stable key naming and deterministic ordering of records
- [x] Empty result behavior:
  - [x] print clear message (`No uds_package resources found in local state.`)
  - [x] exit code `0`

## Error-handling checklist

- [x] Distinguish fatal vs non-fatal errors:
  - [x] fatal: invalid flags, unreadable components dir
  - [x] non-fatal: single state file unreadable/unparseable
- [x] Aggregate non-fatal warnings and print after output (or immediately to stderr).
- [x] Ensure command still returns success if at least command execution is valid.

## Test checklist

- [x] Add unit tests for path/workspace derivation.
- [x] Add unit tests for filtering out `.terraform/terraform.tfstate`.
- [x] Add unit tests for parser extraction from real-shaped fixtures.
- [x] Add unit tests for missing fields/fallback behavior.
- [x] Add unit tests for output formatting (table and json).
- [x] Add integration-style test using local `components` sample tree.
- [x] Add regression test for `--show-workspace` with `default` fallback.

## Suggested fixtures from current sample tree

- [x] `core-base` dev workspace state (`version = 0.60.1`)
- [x] `zarf-init` dev workspace state (`version = v0.71.1`)
- [x] one malformed JSON state file fixture
- [x] one empty/no-uds-package state file fixture

## Manual validation checklist

- [x] Run `tofuds packages --components-dir ./components` and verify rows include:
  - [x] `terraform/core-base` -> `core-base` -> `0.60.1`
  - [x] `terraform/zarf-init` -> `init` -> `v0.71.1`
- [x] Run `tofuds packages --components-dir ./components --show-workspace` and verify workspace is `dev` for `terraform.tfstate.d/dev/...`.
- [x] Run against a directory with no state files and verify friendly empty message.

## MVP done criteria

- [x] Command works end-to-end on the provided sample `components` directory.
- [x] Output is readable and deterministic.
- [x] Warnings do not stop useful output.
- [x] Tests pass locally.
- [x] README usage snippet added.

## Implementation status snapshot

- [x] Go module initialized and using Cobra (`github.com/spf13/cobra v1.10.2`).
- [x] All tests pass with `go test ./...`.
- [x] Build passes with `go build ./...`.
- [x] Manual command validation completed for table, workspace column, JSON, and empty-directory cases.

## Post-MVP backlog (next increments)

- [ ] `--component <glob>` filter.
- [ ] `--package <name>` filter.
- [ ] `--show-source` output column.
- [ ] `--strict` mode to fail on warnings.
- [ ] Remote-state mode via `tofu state pull`.
