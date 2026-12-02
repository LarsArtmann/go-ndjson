{
  description = "go-ndjson — NDJSON reader with format detection for Go";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{
      self,
      flake-parts,
      treefmt-nix,
      ...
    }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      # Inline systems: nixpkgs 26.11 dropped x86_64-darwin, which github:nix-systems/default still lists.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      imports = [
        treefmt-nix.flakeModule
      ];

      perSystem =
        {
          config,
          pkgs,
          ...
        }:
        let
          inherit (pkgs) lib;
          goPkg = pkgs.go_1_27;

          # Pinned so benchmark comparisons stay stable across machines and time.
          benchstatVersion = "v0.0.0-20261117185222-4febdb082b2c";

          mkApp =
            name: runtimeInputs: text:
            let
              script = pkgs.writeShellApplication {
                inherit name runtimeInputs text;
              };
            in
            {
              type = "app";
              program = lib.getExe script;
            };
        in
        {
          treefmt = {
            projectRootFile = "go.mod";
            programs = {
              gofumpt.enable = true;
              goimports.enable = true;
              golines.enable = true;
              nixfmt.enable = true;
            };
          };

          checks.format = config.treefmt.build.check self;

          devShells.default = pkgs.mkShell {
            packages = [
              goPkg
              pkgs.golangci-lint
              pkgs.gofumpt
              pkgs.golines
              pkgs.gopls
              pkgs.gotools
              pkgs.govulncheck
              pkgs.actionlint
              pkgs.trash-cli
            ];

            GOWORK = "off";
            GOEXPERIMENT = "jsonv2";

            shellHook = ''
              echo "go-ndjson dev shell — $(go version)"
              echo "GOEXPERIMENT=$GOEXPERIMENT"
            '';
          };

          apps = {
            test = mkApp "test" [ goPkg ] ''
              export GOEXPERIMENT=jsonv2
              go test ./... -count=1 "$@"
            '';

            test-race = mkApp "test-race" [ goPkg ] ''
              export GOEXPERIMENT=jsonv2
              go test ./... -race -count=1 "$@"
            '';

            build = mkApp "build" [ goPkg ] ''
              export GOEXPERIMENT=jsonv2
              go build ./...
            '';

            vet = mkApp "vet" [ goPkg ] ''
              export GOEXPERIMENT=jsonv2
              go vet ./...
            '';

            lint = mkApp "lint" [ goPkg pkgs.golangci-lint ] ''
              export GOEXPERIMENT=jsonv2
              golangci-lint run ./...
            '';

            coverage = mkApp "coverage" [ goPkg ] ''
              export GOEXPERIMENT=jsonv2
              go test ./... -coverprofile=coverage.out -covermode=atomic "$@"
              go tool cover -func=coverage.out
            '';

            vulncheck = mkApp "vulncheck" [ goPkg pkgs.govulncheck ] ''
              export GOEXPERIMENT=jsonv2
              govulncheck ./...
            '';

            readme-check = mkApp "readme-check" [ goPkg ] ''
              export GOEXPERIMENT=jsonv2
              scripts/check-readme-examples.sh README.md
            '';

            bench = mkApp "bench" [ goPkg ] ''
              export GOEXPERIMENT=jsonv2
              go test ./... -run '^$' -bench . -benchmem -count 10 -cpu 1,2,4 "$@"
            '';

            bench-compare = mkApp "bench-compare" [ goPkg ] ''
              export GOEXPERIMENT=jsonv2
              export BENCHSTAT_VERSION=${benchstatVersion}
              baseline=''${1:-docs/benchmarks/baseline.txt}
              if [ ! -f "$baseline" ]; then
                echo "bench-compare: baseline file not found: $baseline" >&2
                echo "Record one with: nix run .#bench | tee $baseline" >&2
                exit 1
              fi
              current=$(mktemp)
              trap 'rm -f "$current"' EXIT
              go test ./... -run '^$' -bench . -benchmem -count 10 -cpu 1,2,4 | tee "$current"
              go run golang.org/x/perf/cmd/benchstat@"$BENCHSTAT_VERSION" "$baseline" "$current"
            '';

            actionlint = mkApp "actionlint" [ pkgs.actionlint ] ''
              actionlint
            '';

            clean =
              mkApp "clean"
                [
                  goPkg
                  pkgs.trash-cli
                ]
                ''
                  trash-put coverage.out 2>/dev/null || true
                  go clean -testcache
                '';
          };
        };
    };
}
