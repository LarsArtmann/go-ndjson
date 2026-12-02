# Contributing

Thanks for your interest in contributing!

## How to Contribute

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## Development Setup

The project uses [Nix flakes](https://nixos.wiki/wiki/Flakes) for build automation.

```bash
nix develop                    # enter devShell (sets GOEXPERIMENT=jsonv2)
nix run .#test                 # run tests
nix run .#test-race            # run tests with race detector
nix run .#lint                 # run golangci-lint (linter set pinned in .golangci.yml)
nix run .#vet                  # run go vet
nix run .#vulncheck            # govulncheck
nix run .#readme-check         # compile every Go block in README.md
nix run .#actionlint           # lint .github/workflows
nix fmt                        # format Go and Nix (treefmt)
nix flake check                # validate flake + formatting
```

Markdown, JSON and YAML are formatted with [dprint](https://dprint.dev) (`dprint fmt`);
it is not part of the flake.

## Pull Request Checklist

- `nix flake check`, `nix run .#test-race`, `nix run .#lint` and `nix run .#readme-check` pass locally.
- README examples stay compilable: fragments may assume `fmt`, `strings`, `errors`, `io`,
  the `ndjson` and `loader` packages, a `reader`, a `data` and an `Event` type in scope.
- Behaviour changes get a `[Unreleased]` entry in `CHANGELOG.md`, breaking ones first
  and marked **Breaking:**.

## Benchmarks

Any change that touches the parse or detect path must come with a benchmark comparison.

```bash
nix run .#bench | tee docs/benchmarks/baseline.txt   # only when re-baselining
nix run .#bench-compare                              # current tree vs baseline, via benchstat
```

`nix run .#bench-compare` runs each benchmark 10 times at `-cpu 1,2,4` and prints
benchstat output against `docs/benchmarks/baseline.txt`. Paste the result into the PR.
Benchmarks are not a CI gate: shared runners are too noisy for a hard threshold, so the
comparison is a review artefact. Re-baseline only together with the change that justifies
it, and say so in the PR.

## Release Process

Releases are cut from `master` once CI is green on the commit being tagged.

1. Move the `[Unreleased]` section of `CHANGELOG.md` into `## [X.Y.Z] - YYYY-MM-DD` and
   leave an empty `[Unreleased]` behind.
2. Run the gates: `nix flake check`, `nix run .#test-race`, `nix run .#lint`,
   `nix run .#vulncheck`, `nix run .#readme-check`.
3. Confirm `go.mod` has no `replace` directives.
4. Commit the changelog, then create an annotated tag and push both:

   ```bash
   git tag -a vX.Y.Z -m "Release vX.Y.Z"
   git push origin master vX.Y.Z
   ```

5. Verify the module proxy picked it up (`go list -m -versions github.com/larsartmann/go-ndjson`)
   and that `go get github.com/larsartmann/go-ndjson@vX.Y.Z` works in a clean directory.
6. Create the GitHub Release with `gh release create vX.Y.Z --prerelease --notes-file <notes>`.
   Pre-1.0 releases are marked as pre-release.

Versioning: `0.x` releases may carry breaking changes in a minor bump. After `v1.0.0`,
breaking changes require a major bump and a `/v2` module path. Tags are immutable once
the Go module proxy has fetched them; a broken release is fixed by a new version, never
by moving a tag.

## Dependency Updates

- `go.mod` and GitHub Actions: Dependabot opens grouped PRs weekly (`.github/dependabot.yml`).
- `flake.lock`: bump manually before each release with `nix flake update`, or sooner when
  a devShell or CI tool needs a newer nixpkgs.

If running raw `go` commands outside the flake, you must set the experiment flag:

```bash
export GOEXPERIMENT=jsonv2     # required for encoding/json/v2
go test ./... -race
golangci-lint run ./...
```

## Reporting Issues

Please use GitHub Issues to report bugs or request features.
