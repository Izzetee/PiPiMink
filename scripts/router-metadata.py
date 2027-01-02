#!/usr/bin/env python3
"""Checks on the output of `cargo metadata` for scripts/router-check.sh (design D13 and D19 of router-decision-api).
Usage: router-metadata.py sources|licences <metadata.json>. Prints one line per finding; exit 1 when there is one."""

import json
import os.path
import re
import sys

# The same list as router/deny.toml.
ACCEPTED = {"Apache-2.0", "MIT", "BSD-2-Clause", "BSD-3-Clause", "ISC", "Zlib", "Unicode-3.0"}
CRATES_IO = "registry+https://github.com/rust-lang/crates.io-index"
TOKEN = re.compile(r"\s*([()/]|[A-Za-z0-9.+-]+)")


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
    is accepted only when "<licence> WITH <exception>" is itself on the list, as cargo-deny does it."""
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
    if not rest or rest[0] in ("(", ")", "AND", "OR", "WITH"):
        raise ValueError("licence expected")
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
        return f"{licence} WITH {identifier(rest)}" in ACCEPTED
    return licence.removesuffix("+") in ACCEPTED


def bad_licences(metadata):
    return [
        f"{p['name']} {p['version']}: {p['license'] or 'no licence'}"
        for p in metadata["packages"]
        if not satisfied(p["license"])
    ]


def bad_sources(metadata):
    """Packages that come neither from crates.io nor from a directory inside the workspace."""
    root = os.path.join(metadata["workspace_root"], "")
    return [
        f"{p['name']} {p['version']}: {p['source'] or 'path outside the workspace'}"
        for p in metadata["packages"]
        if not (p["source"] == CRATES_IO or (p["source"] is None and p["manifest_path"].startswith(root)))
    ]


def main(arguments):
    checks = {"sources": bad_sources, "licences": bad_licences}
    if len(arguments) != 2 or arguments[0] not in checks:
        print("usage: router-metadata.py sources|licences <metadata.json>", file=sys.stderr)
        return 2
    with open(arguments[1], encoding="utf-8") as handle:
        findings = checks[arguments[0]](json.load(handle))
    for finding in findings:
        print(finding)
    return 1 if findings else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
