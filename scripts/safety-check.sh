#!/usr/bin/env bash
# Count-only public text and secret checks (AGENTS.md: "Public repository", "Checks before reporting").
# Usage: scripts/safety-check.sh [--base <ref>] [--only <group>[,<group>]] [--text <file>]...
# --only takes exact group names separated by single commas (no blanks, no empty element); anything else exits 2.
# Groups: diff (branch diff since the base), staged (staged diff), commits (messages, author and committer emails and
# names since the base), text (every --text file). Default: diff, staged, commits, and text when a file is given.
# Prints "ok <name>" or "fail <name> <count>"; never a matching line. Exit 1 when a count is not 0.
# The patterns below equal AGENTS.md byte for byte (tests/df_rules_test.go compares them).
# Guardrail file: a change to it needs an owner merge.

# Byte semantics and grep -a everywhere: a binary file in a diff (NUL, invalid UTF-8) must not blind the greps.
export LC_ALL=C

BASE=origin/main
ONLY=""
ONLY_SET=0
TEXTS=()

while [ $# -gt 0 ]; do
  case "$1" in
    --base) [ $# -ge 2 ] || { echo "safety-check: --base needs a ref" >&2; exit 2; }; BASE=$2; shift 2 ;;
    --only) [ $# -ge 2 ] || { echo "safety-check: --only needs a group list" >&2; exit 2; }; ONLY=$2; ONLY_SET=1; shift 2 ;;
    --text) [ $# -ge 2 ] || { echo "safety-check: --text needs a file" >&2; exit 2; }; TEXTS+=("$2"); shift 2 ;;
    *) echo "safety-check: unknown option $1" >&2; exit 2 ;;
  esac
done

# A wrong group name, or the text group without a file, would run no check and pass: refuse both.
if [ "$ONLY_SET" = 1 ]; then
  [ -n "$ONLY" ] || { echo "safety-check: --only needs a group list" >&2; exit 2; }
  # Exact names only, so validation and selection (want) read the same list; "", ",", " diff ", "diff,,text" fail here.
  OLDIFS=$IFS; IFS=,
  # shellcheck disable=SC2086 # splitting on commas is the point
  set -- $ONLY
  IFS=$OLDIFS
  case "$ONLY" in ,* | *, | *,,*) echo "safety-check: empty group in --only" >&2; exit 2 ;; esac
  for g in "$@"; do
    case "$g" in
      diff | staged | commits | text) ;;
      *) echo "safety-check: unknown group in --only (diff, staged, commits, text; no blanks)" >&2; exit 2 ;;
    esac
  done
  case ",$ONLY," in
    *,text,*) [ ${#TEXTS[@]} -gt 0 ] || { echo "safety-check: group text needs a --text <file>" >&2; exit 2; } ;;
    *) [ ${#TEXTS[@]} -eq 0 ] || { echo "safety-check: --text given but group text not selected" >&2; exit 2; } ;;
  esac
fi

SECRET_RE='(gh[op]_|github_[p]at_|gl[p]at-|\bs[k]-|cf[a]t_|\bpp[m]_[0-9a-f]{32}|BEGIN .*PRIVATE [K]EY|AIz[a][0-9A-Za-z_-]{35}|xo[x][bp]-|AKI[A][0-9A-Z]{16})'
PRIVATE_RE='(\b192\.168\.|\b10\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\b|\b172\.(1[6-9]|2[0-9]|3[01])\.[0-9]{1,3}\.|\b100\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\.[0-9]{1,3}\.[0-9]{1,3}\b|\bfd[0-9a-f]{2}:|[a-z0-9-]\.(lan|internal|intranet|corp|home\.arpa|ts\.net|local|home|lab)\b)'
EMAIL_RE='[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}'
EMAIL_OK_RE='^(git@github\.com|.+@users\.noreply\.github\.com|[a-z0-9-]+@dark-factory\.localhost|.+@example\.(com|org|net))$'
AUTHOR_OK_RE='(@users\.noreply\.github\.com|^[a-z0-9-]+@dark-factory\.localhost)$'
COMMITTER_OK_RE='(@users\.noreply\.github\.com|^[a-z0-9-]+@dark-factory\.localhost|^noreply@github\.com)$'

top=$(git rev-parse --show-toplevel 2>/dev/null) || top=.
LOCAL="$top/.public-check.local.txt"
[ -f "$LOCAL" ] || LOCAL=""

TMP=$(mktemp "${TMPDIR:-/tmp}/safety-check.XXXXXX") || { echo "safety-check: no temp file" >&2; exit 1; }
trap 'rm -f "$TMP"' EXIT

fails=0
# report <name> <count|error> [<file>]
report() {
  case "$2" in
    0) echo "ok $1${3:+ $3}" ;;
    *) echo "fail $1 $2${3:+ $3}"; fails=$((fails + 1)) ;;
  esac
}

# want <group>: is the group selected?
want() {
  if [ "$ONLY_SET" = 0 ]; then
    [ "$1" != text ] || [ ${#TEXTS[@]} -gt 0 ]
  else
    case ",$ONLY," in *",$1,"*) return 0 ;; *) return 1 ;; esac
  fi
}

# Plain git output: no colour, no external diff or textconv, every file as text (a "-diff" attribute of the
# checked-out tree must not hide added lines), no signature lines, unquoted paths.
g() { git -c color.ui=never -c core.quotePath=false -c log.showSignature=false "$@"; }
dgit() { g "$1" --text --no-ext-diff --no-textconv --no-color --no-renames "${@:2}"; }

# fill <cmd...>: run the source into $TMP; a failing source is an error, never a clean result
fill() { "$@" >"$TMP" 2>/dev/null; }

# count <added 0|1> <grep args...>: count over $TMP (added lines only when the first argument is 1)
count() {
  a=$1; shift
  if [ "$a" = 1 ]; then grep -aE '^\+' "$TMP" | "$@"; else "$@" <"$TMP"; fi
}

# checks <suffix> <added 0|1> <file label or empty> <source cmd...>
checks() {
  sfx=$1; added=$2; lab=$3; shift 3
  if ! fill "$@"; then
    report "secret-$sfx" error "$lab"
    report "private-$sfx" error "$lab"
    report "email-$sfx" error "$lab"
    [ -z "$LOCAL" ] || report "local-names-$sfx" error "$lab"
    return
  fi
  report "secret-$sfx" "$(grep -acE "$SECRET_RE" "$TMP")" "$lab"
  report "private-$sfx" "$(count "$added" grep -avF '.public-check.local.' | grep -aciE "$PRIVATE_RE")" "$lab"
  report "email-$sfx" "$(count "$added" grep -aoE "$EMAIL_RE" | grep -acvE "$EMAIL_OK_RE")" "$lab"
  if [ -n "$LOCAL" ]; then
    report "local-names-$sfx" "$(count "$added" cat | grep -aciFf "$LOCAL")" "$lab"
  fi
}

src_diff() { dgit diff "$BASE...HEAD"; }
src_staged() { dgit diff --cached; }
src_msgs() { g log --format=%B "$BASE..HEAD"; }
src_file() { cat -- "$1"; }

# listing <name> <regex> <format>: count over one log field (author-name: private pattern and local names)
listing() {
  name=$1; re=$2; fmt=$3
  if ! fill g log --format="$fmt" "$BASE..HEAD"; then report "$name" error; return; fi
  if [ "$name" = author-name ]; then
    n=$(grep -aciE "$re" "$TMP")
    if [ -n "$LOCAL" ]; then n=$((n + $(grep -aciFf "$LOCAL" "$TMP"))); fi
  else
    n=$(grep -acvE "$re" "$TMP")
  fi
  report "$name" "$n"
}

if want diff || want commits; then
  if ! g rev-parse --verify --quiet "$BASE^{commit}" >/dev/null; then
    echo "safety-check: base ref '$BASE' not found or not in a repository; pass --base <ref>" >&2
    exit 1
  fi
fi

want diff && checks diff 1 "" src_diff
want staged && checks staged 1 "" src_staged

if want commits; then
  checks commits 0 "" src_msgs
  listing author-email "$AUTHOR_OK_RE" '%ae'
  listing committer-email "$COMMITTER_OK_RE" '%ce'
  listing author-name "$PRIVATE_RE" '%an%n%cn'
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
