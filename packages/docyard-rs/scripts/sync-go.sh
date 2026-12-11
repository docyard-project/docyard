#!/usr/bin/env bash
# Prepares go/, the Go extraction library that build.rs compiles, before
# `cargo package` or `cargo publish`. A published crate has to build from its
# own files, offline, so go/ holds the library's packages from
# packages/docyard together with its Go dependencies (`go mod vendor`).
# Tests, test data, and the command-line program are left out.
#
# Usage, from packages/docyard-rs: scripts/sync-go.sh
set -euo pipefail

crate_dir=$(cd "$(dirname "$0")/.." && pwd)
module_dir=$crate_dir/../docyard
out=$crate_dir/go

# The command line embeds the theme and site template.
(cd "$module_dir" && go generate ./internal/site)

rm -rf "$out"
mkdir -p "$out/cmd"
cp "$module_dir/go.mod" "$module_dir/go.sum" "$out/"
cp -r "$module_dir/cmd/docyard-lib" "$out/cmd/"
cp -r "$module_dir/internal" "$out/"
find "$out" \( -name '*_test.go' -o -name testdata \) -prune -exec rm -rf {} +
cp "$crate_dir/../../LICENSE" "$crate_dir/LICENSE"
cp "$crate_dir/../../NOTICE" "$crate_dir/NOTICE"

cd "$out"
# Drop requirements only the command-line program uses, then include the rest.
go mod tidy
go mod vendor
echo "go/ is ready: $(find . -name '*.go' | wc -l) Go files"
