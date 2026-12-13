#!/usr/bin/env bash
# Count-only public text and secret checks (AGENTS.md: "Public repository", "Checks before reporting").
# Usage: scripts/safety-check.sh [--base <ref>] [--only <group>[,<group>]] [--text <file>]...
# Groups: diff (branch diff since the base), staged (staged diff), commits (messages, author and committer emails and
# names since the base), text (every --text file). Default: diff, staged, commits, and text when a file is given.
# Prints "ok <name>" or "fail <name> <count>"; never a matching line. Exit 1 when a count is not 0.
# The patterns below equal AGENTS.md byte for byte (tests/df_rules_test.go compares them).
# Guardrail file: a change to it needs an owner merge.

BASE=origin/main
ONLY=""
TEXTS=()

while [ $# -gt 0 ]; do
  case "$1" in
    --base) [ $# -ge 2 ] || { echo "safety-check: --base needs a ref" >&2; exit 2; }; BASE=$2; shift 2 ;;
    --only) [ $# -ge 2 ] || { echo "safety-check: --only needs a group list" >&2; exit 2; }; ONLY=$2; shift 2 ;;
    --text) [ $# -ge 2 ] || { echo "safety-check: --text needs a file" >&2; exit 2; }; TEXTS+=("$2"); shift 2 ;;
    *) echo "safety-check: unknown option $1" >&2; exit 2 ;;
  esac
done

SECRET_RE='(gh[op]_|github_[p]at_|gl[p]at-|\bs[k]-|cf[a]t_|\bpp[m]_[0-9a-f]{32}|BEGIN .*PRIVATE [K]EY|AIz[a][0-9A-Za-z_-]{35}|xo[x][bp]-|AKI[A][0-9A-Z]{16})'
PRIVATE_RE='(\b192\.168\.|\b10\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\b|\b172\.(1[6-9]|2[0-9]|3[01])\.[0-9]{1,3}\.|\b100\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\.[0-9]{1,3}\.[0-9]{1,3}\b|\bfd[0-9a-f]{2}:|[a-z0-9-]\.(lan|internal|intranet|corp|home\.arpa|ts\.net|local|home|lab)\b)'
EMAIL_RE='[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}'
EMAIL_OK_RE='^(git@github\.com|.+@users\.noreply\.github\.com|[a-z0-9-]+@dark-factory\.localhost|.+@example\.(com|org|net))$'
AUTHOR_OK_RE='(@users\.noreply\.github\.com|^[a-z0-9-]+@dark-factory\.localhost)$'
COMMITTER_OK_RE='(@users\.noreply\.github\.com|^[a-z0-9-]+@dark-factory\.localhost|^noreply@github\.com)$'

top=$(git rev-parse --show-toplevel 2>/dev/null) || top=.
LOCAL="$top/.public-check.local.txt"
[ -f "$LOCAL" ] || LOCAL=""

fails=0
# report <name> <count> [<file>]
report() {
  case "$2" in
    0) echo "ok $1${3:+ $3}" ;;
    *) echo "fail $1 ${2:-error}${3:+ $3}"; fails=$((fails + 1)) ;;
  esac
}

# want <group>: is the group selected?
want() {
  if [ -z "$ONLY" ]; then
    [ "$1" != text ] || [ ${#TEXTS[@]} -gt 0 ]
  else
    case ",$ONLY," in *",$1,"*) return 0 ;; *) return 1 ;; esac
  fi
}

# added <cmd...>: the source's added lines when ADDED=1, else all of it
ADDED=0
lines() { if [ "$ADDED" = 1 ]; then "$@" | grep -E '^\+'; else "$@"; fi; }

# checks <suffix> <added 0|1> <file label or empty> <source cmd...>
checks() {
  sfx=$1; ADDED=$2; lab=$3; shift 3
  report "secret-$sfx" "$("$@" | grep -cE "$SECRET_RE")" "$lab"
  report "private-$sfx" "$(lines "$@" | grep -vF '.public-check.local.' | grep -ciE "$PRIVATE_RE")" "$lab"
  report "email-$sfx" "$(lines "$@" | grep -oE "$EMAIL_RE" | grep -cvE "$EMAIL_OK_RE")" "$lab"
  if [ -n "$LOCAL" ]; then
    report "local-names-$sfx" "$(lines "$@" | grep -ciFf "$LOCAL")" "$lab"
  fi
}

src_diff() { git diff "$BASE...HEAD"; }
src_staged() { git diff --cached; }
src_msgs() { git log --format=%B "$BASE..HEAD"; }
src_file() { cat -- "$1"; }

if want diff || want commits; then
  if ! git rev-parse --verify --quiet "$BASE^{commit}" >/dev/null; then
    echo "safety-check: base ref '$BASE' not found; pass --base <ref>" >&2
    exit 1
  fi
fi

want diff && checks diff 1 "" src_diff
want staged && checks staged 1 "" src_staged

if want commits; then
  checks commits 0 "" src_msgs
  report author-email "$(git log --format='%ae' "$BASE..HEAD" | grep -cvE "$AUTHOR_OK_RE")"
  report committer-email "$(git log --format='%ce' "$BASE..HEAD" | grep -cvE "$COMMITTER_OK_RE")"
  n=$(git log --format='%an%n%cn' "$BASE..HEAD" | grep -ciE "$PRIVATE_RE")
  if [ -n "$LOCAL" ]; then
    m=$(git log --format='%an%n%cn' "$BASE..HEAD" | grep -ciFf "$LOCAL")
    n=$((n + m))
  fi
  report author-name "$n"
fi

if want text; then
  for f in "${TEXTS[@]}"; do
    if [ -f "$f" ]; then
      checks text 0 "$f" src_file "$f"
    else
      report text-file 1 "$f"
    fi
  done
fi

[ "$fails" -eq 0 ]
