#!/usr/bin/env bash
# shellcheck disable=SC2329 # the c_* check functions are called through step
# One command for the repository checks outside CI (AGENTS.md "Checks before reporting"): the Dark Factory sandbox and
# a maintainer's machine. DF-protected file: Dark Factory personas cannot change it; the Pi team changes it in an
# ordinary pull request.
# Usage: scripts/df-check.sh [--base <ref>] [--db] [--db-selftest] [--text <file>]...
#   --base <ref>   base of the diff and commit checks (default origin/main)
#   --db           run the Go tests against a throwaway PostgreSQL (Unix socket, current user, temporary directory)
#   --db-selftest  only start, query and stop that throwaway PostgreSQL (image smoke test)
#   --text <file>  PR or comment text for scripts/safety-check.sh (repeatable)
# Prints "ok <check>", "fail <check>" or "skip <check> (<reason>)" per check and a last line
# "df-check: <n> ok, <m> fail, <k> skip"; exit 0 only when no check failed. Output of a passing check is not shown;
# a failing check shows its output (the safety and gitleaks checks only their result). bash 3.2 compatible.
# Reads no secret files, calls no container runtime, needs no network beyond the lockfiles (npm ci, Go modules).

BASE=origin/main
DB=0
SELFTEST=0
TEXTS=()

while [ $# -gt 0 ]; do
  case "$1" in
    --base) [ $# -ge 2 ] || { echo "df-check: --base needs a ref" >&2; exit 2; }; BASE=$2; shift 2 ;;
    --db) DB=1; shift ;;
    --db-selftest) SELFTEST=1; shift ;;
    --text) [ $# -ge 2 ] || { echo "df-check: --text needs a file" >&2; exit 2; }; TEXTS+=("$2"); shift 2 ;;
    *) echo "df-check: unknown option $1" >&2; exit 2 ;;
  esac
done

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$SCRIPT_DIR/.." && pwd)

OK_N=0
FAIL_N=0
SKIP_N=0
LOGDIR=""
DBDIR=""
PG_STARTED=0
NSS_LIB=""
OPENSPEC=()
MDLINT=()
NPX=npx

ok() { echo "ok $1"; OK_N=$((OK_N + 1)); }
fail() { echo "fail $1${2:+ ($2)}"; FAIL_N=$((FAIL_N + 1)); }
skip() { echo "skip $1 ($2)"; SKIP_N=$((SKIP_N + 1)); }
have() { command -v "$1" >/dev/null 2>&1; }

pg() { # run a PostgreSQL command; a UID without a passwd entry gets one through libnss-wrapper (these commands only)
  if [ -n "$NSS_LIB" ]; then
    LD_PRELOAD="$NSS_LIB" NSS_WRAPPER_PASSWD="$DBDIR/passwd" NSS_WRAPPER_GROUP="$DBDIR/group" "$@"
  else
    "$@"
  fi
}

STOP_FAILED=0
# Stops the throwaway server once; a failing stop is a failure, and its data directory is then kept (never deleted
# under a running server).
stop_db() {
  [ "$PG_STARTED" = 1 ] && [ "$STOP_FAILED" = 0 ] || return 0 # a failed stop is reported once, not retried
  if pg pg_ctl -D "$DBDIR/data" -m fast -w -t 30 stop >/dev/null 2>&1; then
    PG_STARTED=0
  else
    STOP_FAILED=1
    fail db-stop "server still running, directory kept"
  fi
}

cleanup() {
  stop_db
  if [ "$STOP_FAILED" = 0 ]; then [ -z "$DBDIR" ] || rm -rf "$DBDIR"; fi
  [ -z "$LOGDIR" ] || rm -rf "$LOGDIR"
  [ "$STOP_FAILED" = 0 ] || exit 1
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

finish() {
  stop_db
  echo "df-check: $OK_N ok, $FAIL_N fail, $SKIP_N skip"
  [ "$FAIL_N" -eq 0 ]
  exit $?
}

# ── Preflight: a missing mandatory tool fails before any check runs ──
missing=""
need() { missing="${missing:+$missing, }$1"; }
for t in git go gofmt node npm; do have "$t" || need "$t"; done
# The npm tools are taken from PATH or, failing that, from a local install (no download).
if have openspec; then OPENSPEC=(openspec)
elif have "$NPX" && "$NPX" --no-install openspec --version >/dev/null 2>&1; then OPENSPEC=("$NPX" --no-install openspec)
else need openspec; fi
if have markdownlint-cli2; then MDLINT=(markdownlint-cli2)
elif have "$NPX" && "$NPX" --no-install markdownlint-cli2 --version >/dev/null 2>&1; then MDLINT=("$NPX" --no-install markdownlint-cli2)
else need markdownlint-cli2; fi
if [ "$DB" = 1 ] || [ "$SELFTEST" = 1 ]; then
  for t in initdb pg_ctl createdb psql; do have "$t" || need "$t"; done
fi
if [ -n "$missing" ]; then
  fail preflight "missing: $missing"
  finish
fi

cd "$ROOT" || exit 1
# The checkout may belong to another UID than the one running (a mounted workspace): git then refuses it as "dubious
# ownership". Trust this checkout through the environment, which writes no file and is read by git as protected
# (command-scope) configuration; an existing GIT_CONFIG_COUNT is extended, not replaced.
n=${GIT_CONFIG_COUNT:-0}
case "$n" in '' | *[!0-9]*) n=0 ;; esac
export "GIT_CONFIG_KEY_$n=safe.directory" "GIT_CONFIG_VALUE_$n=$ROOT" "GIT_CONFIG_COUNT=$((n + 1))"
# Only the throwaway database below may set it; a database named by the caller is never used.
unset DATABASE_URL

# ── Throwaway database ──
# Runs in the main shell (state for cleanup and the export must survive); the failure reason goes to $DB_REASON.
DB_REASON=""
db_fail() { DB_REASON=$1; return 1; }
db_setup() { # sets DATABASE_URL on success; on failure sets DB_REASON and returns 1
  if [ "$(id -u)" = 0 ]; then db_fail "running as root, initdb refuses it"; return 1; fi
  DBDIR=$(mktemp -d "${TMPDIR:-/tmp}/df-db.XXXXXX") || { db_fail "no temporary directory"; return 1; }
  if ! id -un >/dev/null 2>&1; then
    for f in /usr/lib/*/libnss_wrapper.so /usr/lib/libnss_wrapper.so /usr/lib64/libnss_wrapper.so; do
      if [ -f "$f" ]; then NSS_LIB=$f; break; fi
    done
    [ -n "$NSS_LIB" ] || { db_fail "UID $(id -u) has no passwd entry and libnss-wrapper is missing"; return 1; }
    # nss_wrapper replaces the system files for the preloaded commands: copy them and add the current UID and GID.
    { cat /etc/passwd; printf 'dfuser:x:%s:%s:df:%s:/bin/sh\n' "$(id -u)" "$(id -g)" "${HOME:-/tmp}"; } >"$DBDIR/passwd" 2>/dev/null
    { cat /etc/group; printf 'dfgroup:x:%s:\n' "$(id -g)"; } >"$DBDIR/group" 2>/dev/null
  fi
  pg initdb -D "$DBDIR/data" -A trust -U pipimink -E UTF8 --locale=C.UTF-8 --no-sync >"$DBDIR/initdb.log" 2>&1 \
    || { db_fail "initdb failed: $(tail -n 3 "$DBDIR/initdb.log" | tr '\n' ' ')"; return 1; }
  PG_STARTED=1
  pg pg_ctl -D "$DBDIR/data" -l "$DBDIR/server.log" -w -t 60 -o "-k '$DBDIR' -c listen_addresses=''" start >"$DBDIR/start.log" 2>&1 \
    || { db_fail "server did not start: $(tail -n 3 "$DBDIR/server.log" 2>/dev/null | tr '\n' ' ')"; return 1; }
  pg createdb -h "$DBDIR" -U pipimink pipimink >"$DBDIR/createdb.log" 2>&1 || { db_fail "createdb failed"; return 1; }
  DATABASE_URL="postgres://pipimink@/pipimink?host=$DBDIR&sslmode=disable"
  export DATABASE_URL
}

DB_READY=0
if [ "$DB" = 1 ] || [ "$SELFTEST" = 1 ]; then
  if db_setup; then
    DB_READY=1
  else
    unset DATABASE_URL
    fail db "$(printf '%s' "$DB_REASON" | sed 's/ *$//')"
  fi
fi

if [ "$SELFTEST" = 1 ]; then
  if [ "$DB_READY" = 1 ]; then
    if [ "$(pg psql -h "$DBDIR" -U pipimink -d pipimink -tAc 'select 1' 2>/dev/null)" = 1 ]; then ok db; else fail db "select 1 failed"; fi
  fi
  finish
fi
[ "$DB" != 1 ] || [ "$DB_READY" != 1 ] || ok db

# ── Checks ──
LOGDIR=$(mktemp -d "${TMPDIR:-/tmp}/df-check.XXXXXX") || { echo "df-check: no temp directory" >&2; exit 1; }
OUT="$LOGDIR/out"

# step <name> <function>: run quietly, show the output only when the check fails
step() {
  if "$2" >"$OUT" 2>&1; then
    ok "$1"
  else
    fail "$1"
    tail -n 200 "$OUT"
  fi
}

c_console_build() { (cd web/console && npm ci && npm run build); }
c_gofmt() { out=$(gofmt -l .) || return 1; [ -z "$out" ] || { echo "$out"; return 1; }; }
c_vet() { go vet ./...; }
c_test() { if [ "$DB_READY" = 1 ]; then go test ./...; else go test -short ./...; fi; }
c_tidy() { go mod tidy -diff; }
c_golangci() { golangci-lint run; }
c_console_lint() { (cd web/console && npm run lint); }
c_console_tsc() { (cd web/console && "$NPX" --no-install tsc --noEmit); }
c_console_test() { (cd web/console && npm test); }
c_markdown() { "${MDLINT[@]}" "**/*.md" "#**/node_modules" "#.plans"; }
c_openspec() { "${OPENSPEC[@]}" validate --all --strict; }

step console-build c_console_build
step gofmt c_gofmt
step vet c_vet
step go-test c_test
step go-mod-tidy c_tidy
if have golangci-lint; then step golangci-lint c_golangci; else skip golangci-lint "not installed"; fi
step console-lint c_console_lint
step console-tsc c_console_tsc
step console-test c_console_test
step markdownlint c_markdown
step openspec c_openspec

if git rev-parse --verify --quiet "$BASE^{commit}" >/dev/null 2>&1; then
  if have gitleaks; then
    if gitleaks git --no-banner --redact --log-opts="$BASE..HEAD" --config .gitleaks.toml >/dev/null 2>&1; then
      ok gitleaks
    else
      fail gitleaks
    fi
  else
    skip gitleaks "not installed"
  fi
  SAFETY=("$SCRIPT_DIR/safety-check.sh" --base "$BASE")
  for f in "${TEXTS[@]}"; do SAFETY+=(--text "$f"); done
  if "${SAFETY[@]}" >"$OUT" 2>&1; then
    ok safety
  else
    # names and counts only; the script never prints a matching line
    fail safety "$(grep '^fail ' "$OUT" | cut -d' ' -f2- | tr '\n' ';' | sed 's/;$//')"
  fi
else
  fail base "ref $BASE not found; fetch it or pass --base <ref>"
fi

finish
