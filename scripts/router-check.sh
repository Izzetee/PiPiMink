#!/usr/bin/env bash
# shellcheck disable=SC2329 # the c_* check functions are called through step
# Every Rust check of the router in one command (design D19 of router-decision-api).
# The step lockfile-unchanged compares router/Cargo.lock with HEAD: after a dependency change it is green only once
# the lockfile is committed.
# Usage: scripts/router-check.sh [--ci]
#   --ci   everything that exists at this commit (what CI calls)
# The options --eval, --without-model, --http and --fetch-model belong to later tasks and are FAIL until then.
# Prints "ok <step>" or "FAIL <step>" per step; exit 0 only when no step failed, 2 for a wrong call.

LATER=()
while [ $# -gt 0 ]; do
  case "$1" in
    --ci) shift ;;
    --eval) LATER+=("--eval (task 2.5b)"); shift ;;
    --without-model) LATER+=("--without-model (task 2.5b)"); shift ;;
    --http) LATER+=("--http (task 3.6)"); shift ;;
    --fetch-model)
      [ $# -ge 2 ] || { echo "router-check: --fetch-model needs a directory" >&2; exit 2; }
      LATER+=("--fetch-model (task 2.9b)"); shift 2 ;;
    *) echo "router-check: unknown option $1" >&2; exit 2 ;;
  esac
done

SCRIPT_DIR=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
ROUTER="$SCRIPT_DIR/../router"
# cargo reads router/.cargo/config.toml only when it runs below router/.
cd "$ROUTER" || { echo "FAIL router directory"; exit 1; }
export CARGO_BUILD_JOBS="${CARGO_BUILD_JOBS:-2}"

TMP=$(mktemp -d) || { echo "FAIL temporary directory"; exit 1; }
trap 'rm -rf "$TMP"' EXIT
OUT="$TMP/out"
META="$TMP/metadata.json"
FAILED=0

fail() { echo "FAIL $1"; FAILED=1; }
# <name> <function>: the output is shown only when the step fails. It can quote crates, so control characters are
# dropped, every line gets a prefix and "##[" is broken up: none can be read as a workflow command of CI.
step() {
  if "$2" >"$OUT" 2>&1; then
    echo "ok $1"
  else
    fail "$1"
    tail -n 200 "$OUT" | python3 "$SCRIPT_DIR/router-metadata.py" quote
  fi
}
lock_sum() { [ -f Cargo.lock ] && cksum <Cargo.lock; }

c_fmt() { cargo fmt --check; }
c_clippy() { cargo clippy --locked --all-targets -- -D warnings; }
c_test() { cargo test --locked; }
c_build() { cargo build --locked --release; }
c_lock() { # unchanged by the steps above, and as committed
  [ -n "$LOCK_BEFORE" ] && [ "$(lock_sum)" = "$LOCK_BEFORE" ] && python3 "$SCRIPT_DIR/router-metadata.py" lockfile .
}
c_metadata() { cargo metadata --locked --format-version 1 >"$META"; }
c_sources() { python3 "$SCRIPT_DIR/router-metadata.py" sources "$META"; }
c_licences() { python3 "$SCRIPT_DIR/router-metadata.py" licences "$META"; }
c_licence_test() { python3 "$SCRIPT_DIR/router-metadata-test.py" "$META"; }

LOCK_BEFORE=$(lock_sum)
step fmt c_fmt
step clippy c_clippy
step test c_test
step build c_build
step metadata c_metadata
step sources c_sources
step licences c_licences
step licence-test c_licence_test
step lockfile-unchanged c_lock

for option in "${LATER[@]+"${LATER[@]}"}"; do
  fail "$option: not built yet, nothing was checked"
done

exit "$FAILED"
