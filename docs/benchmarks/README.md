# Benchmarks

`baseline.txt` is the recorded output of `nix run .#bench` (10 runs per benchmark,
`-cpu 1,2,4`, `-benchmem`) on the machine named in its `cpu:` header.

- Compare the working tree against it: `nix run .#bench-compare`
- Re-record it only together with a change that justifies it: `nix run .#bench | tee docs/benchmarks/baseline.txt`

Numbers depend on the machine; the baseline is a reference for the tree it was recorded
on, not a portability claim. See CONTRIBUTING.md "Benchmarks" for the discipline.
