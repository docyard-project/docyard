#!/usr/bin/env bash
# Extract a Rust crate's API as rustdoc JSON.
#
# rustdoc's JSON output is unstable, so it needs a nightly toolchain, or a
# stable one with RUSTC_BOOTSTRAP=1.
#
# Usage: extract-rust.sh --crate-dir <path> --package <name> --out <file>
#                        --target-dir <path> --lib-name <name>
#                        [--features <a,b>] [--all-features]
#
# The target directory persists between runs, so cargo rebuilds only what
# changed.
set -euo pipefail

CRATE_DIR=""
PACKAGE=""
OUT_FILE=""
TARGET_DIR=""
LIB_NAME=""
FEATURES=""
ALL_FEATURES=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --crate-dir)    CRATE_DIR="$2";  shift 2 ;;
    --package)      PACKAGE="$2";    shift 2 ;;
    --out)          OUT_FILE="$2";   shift 2 ;;
    --target-dir)   TARGET_DIR="$2"; shift 2 ;;
    --lib-name)     LIB_NAME="$2";   shift 2 ;;
    --features)     FEATURES="$2";   shift 2 ;;
    --all-features) ALL_FEATURES=1;  shift ;;
    *) echo "Unknown argument: $1" >&2; exit 1 ;;
  esac
done

if [[ -z "$CRATE_DIR" || -z "$PACKAGE" || -z "$OUT_FILE" || -z "$TARGET_DIR" || -z "$LIB_NAME" ]]; then
  echo "Usage: extract-rust.sh --crate-dir <path> --package <name> --out <file> --target-dir <path> --lib-name <name> [--features <a,b>] [--all-features]" >&2
  exit 1
fi
if [[ -n "$FEATURES" && $ALL_FEATURES -eq 1 ]]; then
  echo "extract-rust.sh: --features and --all-features are exclusive" >&2
  exit 1
fi

# cd into the crate directory before checking the toolchain: rustup resolves
# per-directory overrides (e.g. rust-toolchain.toml) by walking up from the
# current working directory, so the version check must run from CRATE_DIR,
# not the extractor's invocation directory.
cd "$CRATE_DIR"

RUSTC_VERSION="$(rustc --version 2>&1 || echo '')"
if [[ $RUSTC_VERSION != *nightly* && "${RUSTC_BOOTSTRAP:-}" != "1" ]]; then
  echo "extract-rust.sh: rustdoc JSON output is unstable and needs a nightly Rust toolchain, or a stable one with RUSTC_BOOTSTRAP=1." >&2
  echo "  Toolchain in use: ${RUSTC_VERSION:-none found}" >&2
  echo "  Use nightly:      rustup override set nightly   (in $CRATE_DIR)" >&2
  echo "  Or stay on stable: RUSTC_BOOTSTRAP=1 docyard extract rust ..." >&2
  exit 1
fi

echo "extract-rust.sh: using $RUSTC_VERSION" >&2

mkdir -p "$TARGET_DIR"

FEATURE_ARGS=()
if [[ $ALL_FEATURES -eq 1 ]]; then
  FEATURE_ARGS+=(--all-features)
elif [[ -n "$FEATURES" ]]; then
  FEATURE_ARGS+=(--features "$FEATURES")
fi

cargo rustdoc \
  --quiet \
  --package "$PACKAGE" \
  --target-dir "$TARGET_DIR" \
  ${FEATURE_ARGS[@]+"${FEATURE_ARGS[@]}"} \
  -- \
  -Z unstable-options \
  --output-format json

SRC_JSON="$TARGET_DIR/doc/${LIB_NAME}.json"
if [[ ! -f "$SRC_JSON" ]]; then
  echo "extract-rust.sh: expected rustdoc JSON at $SRC_JSON" >&2
  echo "  The package must have a library target; a binary-only crate has no API to document." >&2
  exit 2
fi

mkdir -p "$(dirname "$OUT_FILE")"
cp "$SRC_JSON" "$OUT_FILE"
echo "extract-rust.sh: wrote $OUT_FILE ($(wc -c <"$OUT_FILE") bytes)" >&2
