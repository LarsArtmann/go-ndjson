#!/usr/bin/env bash
# Compiles every Go code block in a Markdown file against this module.
#
# Blocks that declare a package are compiled as standalone programs. Fragment
# blocks (no package clause) are compiled as the body of a synthetic main
# function whose scope provides the names a fragment is allowed to assume:
# fmt, strings, errors, io, the root and loader packages, `reader`, `data`
# and `type Event`. An `import (...)` clause at the top of a fragment is
# lifted into the harness.
#
# Usage: check-readme-examples.sh <markdown-file> [<markdown-file> ...]
set -euo pipefail

repoRoot=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

cat >"$work/go.mod" <<MOD
module readmecheck

go 1.27

require github.com/larsartmann/go-ndjson v0.0.0

replace github.com/larsartmann/go-ndjson => $repoRoot
MOD

export GOFLAGS=-mod=mod
export GOWORK=off

count=0

extract() {
	awk -v dir="$2" '
		/^```go[[:space:]]*$/ { inblock = 1; n++; file = sprintf("%s/block_%02d.go", dir, n); next }
		/^```[[:space:]]*$/ && inblock { inblock = 0; next }
		inblock { print > file }
	' "$1"
}

compile_block() {
	dir=$1
	if grep -q '^package ' "$dir/block.go"; then
		mv "$dir/block.go" "$dir/main.go"
		return
	fi

	awk '
		/^import[[:space:]]*\(/ { lifting = 1; next }
		lifting && /^\)/ { lifting = 0; next }
		lifting { gsub(/^[[:space:]]+/, ""); print > imports; next }
		/^import[[:space:]]+"/ { line = $0; sub(/^import[[:space:]]+/, "", line); print line > imports; next }
		{ print > body }
	' imports="$dir/imports.txt" body="$dir/body.go" "$dir/block.go"

	{
		echo "package main"
		echo
		echo "import ("
		echo '	"errors"'
		echo '	"fmt"'
		echo '	"io"'
		echo '	"strings"'
		echo
		if [ -f "$dir/imports.txt" ]; then
			sort -u "$dir/imports.txt"
		fi
		echo
		echo '	"github.com/larsartmann/go-ndjson"'
		echo '	"github.com/larsartmann/go-ndjson/loader"'
		echo ")"
		echo
		echo 'type Event struct {'
		echo '	EventType string `json:"event_type"`'
		echo '	Phase     string `json:"phase"`'
		echo '}'
		echo
		echo 'var ('
		echo '	reader io.Reader'
		echo '	data   []byte'
		echo ')'
		echo
		echo 'func main() {'
		echo '	_, _, _, _ = fmt.Sprint, strings.TrimSpace, errors.New, io.Discard'
		echo '	_, _ = ndjson.Read[Event], loader.Detect'
		echo '	_, _ = reader, data'
		echo '	_ = Event{}'
		cat "$dir/body.go"
		echo '}'
	} >"$dir/main.go"
}

for doc in "$@"; do
	docDir="$work/$(basename "$doc" .md)"
	mkdir -p "$docDir"
	extract "$doc" "$docDir"

	for block in "$docDir"/block_*.go; do
		[ -f "$block" ] || continue
		caseDir="${block%.go}"
		mkdir -p "$caseDir"
		mv "$block" "$caseDir/block.go"
		compile_block "$caseDir"
		count=$((count + 1))
	done
done

if [ "$count" -eq 0 ]; then
	echo "check-readme-examples: no go code blocks found" >&2
	exit 1
fi

go vet ./...
echo "check-readme-examples: $count go block(s) compile"
