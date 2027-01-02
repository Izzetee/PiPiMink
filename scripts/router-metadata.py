#!/usr/bin/env python3
"""Checks for scripts/router-check.sh (design D13 and D19 of router-decision-api).
Usage: router-metadata.py sources|licences <metadata.json> (output of `cargo metadata`), or
router-metadata.py lockfile <router directory>. Prints one line per finding; exit 1 when there is one.
router-metadata.py quote copies the output of a failed step from stdin so that no line of it is a CI command."""

import json
import os.path
import re
import subprocess
import sys

# The same list as router/deny.toml.
ACCEPTED = {"Apache-2.0", "MIT", "BSD-2-Clause", "BSD-3-Clause", "ISC", "Zlib", "Unicode-3.0"}
CRATES_IO = "registry+https://github.com/rust-lang/crates.io-index"
# The only packages that may come without a source. A task that adds a workspace package adds its name here.
OWN_PACKAGES = {"pipimink-router", "pipimink-router-core", "pipimink-router-eval"}
# An SPDX identifier, with "+" only directly attached to it.
IDENTIFIER = r"[A-Za-z0-9][A-Za-z0-9.-]*\+?"
# A licence that the crate defines itself, optionally in another SPDX document. It takes no "+".
REFERENCE = r"(?:DocumentRef-[A-Za-z0-9.-]+:)?LicenseRef-[A-Za-z0-9.-]+"
TOKEN = re.compile(rf"\s*([()/]|{REFERENCE}|{IDENTIFIER})")
OPERATORS = {"AND", "OR", "WITH"}


def tokens(expression):
    found, position = [], 0
    expression = expression.rstrip()
    while position < len(expression):
        match = TOKEN.match(expression, position)
        if not match:
            raise ValueError("unknown character")
        # "/" is the old form of OR.
        found.append("OR" if match[1] == "/" else match[1])
        position = match.end()
    return found


def satisfied(expression):
    """Whether the accepted licences satisfy the SPDX expression. Missing or malformed is False. An exception (WITH)
    is accepted only when "<licence> WITH <exception>" is itself on the list, as cargo-deny does it.
    Limit: there is no SPDX identifier list here, so "MIT OR Not-A-License" passes (MIT satisfies it). An unknown name
    or a LicenseRef never satisfies anything by itself; cargo-deny parses the expressions with its own SPDX data."""
    if not expression:
        return False
    try:
        rest = tokens(expression)
        value = either(rest)
    except ValueError:
        return False
    return value and not rest


def either(rest):
    value = both(rest)
    while rest[:1] == ["OR"]:
        rest.pop(0)
        value = both(rest) or value
    return value


def both(rest):
    value = single(rest)
    while rest[:1] == ["AND"]:
        rest.pop(0)
        value = single(rest) and value
    return value


def identifier(rest):
    if not rest or rest[0] in ("(", ")") or rest[0].removesuffix("+") in OPERATORS:
        raise ValueError("licence expected")
    if rest[0].startswith(("LicenseRef-", "DocumentRef-")) and not re.fullmatch(REFERENCE, rest[0]):
        raise ValueError("malformed reference")
    return rest.pop(0)


def single(rest):
    if rest[:1] == ["("]:
        rest.pop(0)
        value = either(rest)
        if rest[:1] != [")"]:
            raise ValueError("unbalanced")
        rest.pop(0)
        return value
    licence = identifier(rest)
    if rest[:1] == ["WITH"]:
        rest.pop(0)
        exception = identifier(rest)
        if exception.endswith("+") or re.fullmatch(REFERENCE, exception):
            raise ValueError("an exception is neither a reference nor has later versions")
        return f"{licence} WITH {exception}" in ACCEPTED
    return licence.removesuffix("+") in ACCEPTED


def bad_licences(metadata):
    return [
        f"{p['name']} {p['version']}: {p['license'] or 'no licence'}"
        for p in metadata["packages"]
        if not satisfied(p["license"])
    ]


def bad_sources(metadata):
    """Packages that come neither from crates.io nor are one of our own in a directory inside the workspace."""
    root = os.path.join(metadata["workspace_root"], "")
    findings = []
    for p in metadata["packages"]:
        inside = p["manifest_path"].startswith(root)
        if p["source"] == CRATES_IO or (p["source"] is None and p["name"] in OWN_PACKAGES and inside):
            continue
        reason = p["source"] or ("not on the list of workspace packages" if inside else "path outside the workspace")
        findings.append(f"{p['name']} {p['version']}: {reason}")
    return findings


def bad_lockfile(directory):
    """Cargo.lock must be tracked, and both the index and the work tree must hold what HEAD holds. Blob names are
    compared, so that no index flag can hide a change. Without a Git repository every question fails."""

    def blob(*arguments):
        done = subprocess.run(["git", "-C", directory, *arguments], capture_output=True, text=True)
        return done.stdout.strip() if done.returncode == 0 else None

    committed = blob("rev-parse", "--verify", "HEAD:./Cargo.lock")
    if committed is None:
        return ["Cargo.lock is not committed, or there is no Git repository"]
    findings = []
    if blob("rev-parse", "--verify", ":./Cargo.lock") != committed:
        findings.append("Cargo.lock in the index differs from HEAD")
    if blob("hash-object", "--path=Cargo.lock", "Cargo.lock") != committed:
        findings.append("Cargo.lock in the work tree differs from HEAD")
    return findings


def defused(text):
    """CI also reads the older command form "##[...]", even in the middle of a line."""
    return text.replace("##[", "#\\x23[")


def escaped(text):
    """Printable ASCII only, so that metadata can neither break a line nor start one of its own."""
    return defused(text.encode("unicode_escape").decode("ascii"))


def quote(data):
    """Prefix every line and drop control characters. Dropping comes first, so that it cannot join a new "##["."""
    lines = data.decode("utf-8", "replace").split("\n")
    if lines[-1] == "":
        lines.pop()
    return "".join(f"| {defused(''.join(c for c in line if c == chr(9) or c.isprintable()))}\n" for line in lines)


def read_metadata(path):
    with open(path, encoding="utf-8") as handle:
        return json.load(handle)


def main(arguments):
    if arguments == ["quote"]:
        sys.stdout.buffer.write(quote(sys.stdin.buffer.read()).encode("utf-8"))
        return 0
    checks = {
        "sources": lambda path: bad_sources(read_metadata(path)),
        "licences": lambda path: bad_licences(read_metadata(path)),
        "lockfile": bad_lockfile,
    }
    if len(arguments) != 2 or arguments[0] not in checks:
        print("usage: router-metadata.py sources|licences <metadata.json> | lockfile <directory> | quote", file=sys.stderr)
        return 2
    findings = checks[arguments[0]](arguments[1])
    for finding in findings:
        print(escaped(finding))
    return 1 if findings else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
