# TODO List

> Short-term, actionable, bounded work items, verified against the actual code.
> For long-term vision and unrefined ideas, use ROADMAP.md.
> Items are ranked by impact. Status is verified, not assumed.

## Status legend

| Status           | Meaning                                                     |
| ---------------- | ----------------------------------------------------------- |
| 🔴 `TODO`        | Not started. Needs doing.                                   |
| 🟡 `IN_PROGRESS` | Actively being worked on.                                   |
| 🔵 `BLOCKED`     | Cannot proceed, external dependency or decision needed.     |
| 🟢 `DONE`        | Completed. Remove from this list and log in `CHANGELOG.md`. |

Harvested 2026-09-08 from `docs/status/archived/2026-09-07_23-01_docs-health-audit-status.md`
and `docs/status/archived/2026-09-07_23-34_todo-implementation-status.md` (both annotated
inline and archived after harvest). Every item re-verified against the code at harvest time.

## Items

Harvested 2026-09-08 and drained 2026-12-02 (items 1-11, 14, 15, 17-25, 27 done and logged in
`CHANGELOG.md` under `[0.1.0]`). Remaining items need an owner decision or are time-gated.

| #  | Task                                                                            | Impact | Effort | Status       | Evidence/notes                                                                               |
| -- | ------------------------------------------------------------------------------- | ------ | ------ | ------------ | -------------------------------------------------------------------------------------------- |
| 12 | `dprint.json`: wire into flake (treefmt program or app + CI) or delete it       | Med    | S      | 🔵 `BLOCKED` | User decision (tooling preference); documented in CONTRIBUTING.md as a manual step meanwhile |
| 13 | CI platform matrix (macOS/arm64) or document linux-only support                 | Low    | S      | 🔵 `BLOCKED` | User decision; flake already builds for `aarch64-darwin`, CI only runs `ubuntu-latest`       |
| 26 | AGENTS.md: revisit gopls-gotcha note after Go 1.27 ships                        | Low    | S      | 🟢 `DONE`    | Go 1.27 shipped; note updated 2026-12-02 (flake on `go_1_27`, see "Toolchain")               |
| 28 | Benchmarks as a hard CI regression gate (benchstat threshold job)               | Low    | M      | 🔵 `BLOCKED` | Needs self-hosted/quiet runners; shared runners too noisy. Compare is a review artefact now  |
| 29 | Add a `nix` ecosystem entry to Dependabot or a Renovate config for `flake.lock` | Low    | S      | 🔵 `BLOCKED` | Depends on #12 tooling decision; cadence documented in CONTRIBUTING.md meanwhile             |
