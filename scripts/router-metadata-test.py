#!/usr/bin/env python3
"""Tests of router-metadata.py. With a file of `cargo metadata` output as argument, also checks that a copy of it
with one added GPL-3.0-only crate fails the licence check."""

import contextlib
import copy
import importlib.util
import io
import json
import pathlib
import sys
import tempfile

sys.dont_write_bytecode = True
spec = importlib.util.spec_from_file_location("router_metadata", pathlib.Path(__file__).with_name("router-metadata.py"))
checker = importlib.util.module_from_spec(spec)
spec.loader.exec_module(checker)

CRATES_IO = "registry+https://github.com/rust-lang/crates.io-index"
ALLOWED = [
    "MIT",
    "Apache-2.0",
    "Unicode-3.0",
    "GPL-3.0-only OR MIT",
    "MIT/Apache-2.0",
    "Apache-2.0 / MIT",
    "(MIT OR Apache-2.0) AND Unicode-3.0",
    "Apache-2.0 WITH LLVM-exception OR Apache-2.0 OR MIT",
    "MIT OR GPL-3.0-only AND GPL-2.0-only",
]
REFUSED = [
    None,
    "",
    "GPL-3.0-only",
    "MIT AND GPL-3.0-only",
    "(MIT OR Apache-2.0) AND GPL-3.0-only",
    "Apache-2.0 WITH LLVM-exception",
    "CDLA-Permissive-2.0",
    "MIT OR",
    "MIT Apache-2.0",
    "(MIT",
    "MIT)",
    "MIT or Apache-2.0",
]


def package(licence, source=CRATES_IO, manifest="/registry/x/Cargo.toml"):
    return {"name": "x", "version": "1.0.0", "license": licence, "source": source, "manifest_path": manifest}


def main():
    failed = []

    def expect(name, got, want):
        if got != want:
            failed.append(f"{name}: expected {want}, got {got}")

    for licence in ALLOWED:
        expect(f"licence {licence!r}", checker.satisfied(licence), True)
    for licence in REFUSED:
        expect(f"licence {licence!r}", checker.satisfied(licence), False)

    root = "/repo/router"
    for name, candidate, want in [
        ("crates.io", package("MIT"), 0),
        ("workspace member", package("MIT", None, "/repo/router/core/Cargo.toml"), 0),
        ("path outside", package("MIT", None, "/repo/other/Cargo.toml"), 1),
        ("sibling path", package("MIT", None, "/repo/router-other/Cargo.toml"), 1),
        ("git", package("MIT", "git+https://example.com/x#0"), 1),
        ("other registry", package("MIT", "registry+https://example.com/index"), 1),
    ]:
        metadata = {"workspace_root": root, "packages": [candidate]}
        expect(f"source {name}", len(checker.bad_sources(metadata)), want)

    if len(sys.argv) > 1:
        with open(sys.argv[1], encoding="utf-8") as handle:
            real = json.load(handle)
        expect("real metadata", checker.bad_licences(real), [])
        changed = copy.deepcopy(real)
        changed["packages"].append(package("GPL-3.0-only"))
        expect("added GPL-3.0-only crate", checker.bad_licences(changed), ["x 1.0.0: GPL-3.0-only"])
        # Through the command line, as the licence step calls it: exit status 1 makes the step FAIL.
        with tempfile.NamedTemporaryFile("w", suffix=".json", encoding="utf-8") as handle:
            json.dump(changed, handle)
            handle.flush()
            with contextlib.redirect_stdout(io.StringIO()):
                expect("licence step with GPL-3.0-only", checker.main(["licences", handle.name]), 1)

    for line in failed:
        print(line)
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
