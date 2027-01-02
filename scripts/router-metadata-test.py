#!/usr/bin/env python3
"""Tests of router-metadata.py. The lockfile cases run in throwaway Git repositories in a temporary directory. With a file of `cargo metadata` output as argument, also checks that a copy of it
with one added GPL-3.0-only crate fails the licence check."""

import contextlib
import copy
import importlib.util
import io
import json
import os
import pathlib
import subprocess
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
    "MIT OR DocumentRef-External:LicenseRef-Custom",
    "MIT OR LicenseRef-Custom",
    # The documented limit: no SPDX identifier list, so an unknown name is only never accepted by itself.
    "MIT OR Not-A-License",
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
    "MIT OR +",
    "+",
    "MIT +",
    "MIT OR -",
    "MIT OR OR+",
    "MIT OR Apache-2.0 WITH LLVM-exception+",
    "LicenseRef-Custom",
    "DocumentRef-External:LicenseRef-Custom",
    "MIT AND LicenseRef-Custom",
    "Not-A-License",
    "MIT AND Not-A-License",
    "MIT OR DocumentRef-X",
    "MIT OR DocumentRef-X:MIT",
    "MIT OR LicenseRef-X+",
    "MIT OR DocumentRef-X:LicenseRef-Y+",
    "MIT OR LicenseRef-",
    "MIT OR LicenseRef-X:LicenseRef-Y",
    "MIT OR Apache-2.0 WITH LicenseRef-X",
]


def package(licence, source=CRATES_IO, manifest="/registry/x/Cargo.toml", name="x"):
    return {"name": name, "version": "1.0.0", "license": licence, "source": source, "manifest_path": manifest}


def git(directory, *arguments):
    # Only the throwaway repository: no inherited repository, and a fixture identity for its one commit.
    environment = {key: value for key, value in os.environ.items() if not key.startswith("GIT_")}
    for role in ("AUTHOR", "COMMITTER"):
        environment[f"GIT_{role}_NAME"] = "fixture"
        environment[f"GIT_{role}_EMAIL"] = "fixture@example.com"
    done = subprocess.run(
        ["git", "-C", str(directory), *arguments], env=environment, check=True, capture_output=True, text=True
    )
    return done.stdout.strip()


def lockfile_status(directory):
    with contextlib.redirect_stdout(io.StringIO()):
        return checker.main(["lockfile", str(directory)])


def lockfile_cases(expect):
    for key in ("GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"):
        os.environ.pop(key, None)
    with tempfile.TemporaryDirectory() as temporary:
        router = pathlib.Path(temporary) / "router"
        router.mkdir()
        lockfile = router / "Cargo.lock"
        lockfile.write_text("version = 4\n", encoding="utf-8")
        expect("lockfile without a Git repository", lockfile_status(router), 1)
        git(temporary, "init", "-q")
        expect("lockfile before the first commit", lockfile_status(router), 1)
        git(temporary, "add", "router/Cargo.lock")
        # commit-tree leaves the signing configuration alone and makes an unsigned fixture commit.
        commit = git(temporary, "commit-tree", "-m", "base", git(temporary, "write-tree"))
        git(temporary, "update-ref", "HEAD", commit)
        expect("committed lockfile", lockfile_status(router), 0)

        lockfile.write_text("version = 4\n# changed\n", encoding="utf-8")
        expect("unstaged lockfile change", lockfile_status(router), 1)
        git(temporary, "add", "router/Cargo.lock")
        expect("staged lockfile change", lockfile_status(router), 1)
        lockfile.write_text("version = 4\n", encoding="utf-8")
        expect("staged change, work tree as committed", lockfile_status(router), 1)

        git(temporary, "rm", "-q", "-f", "--cached", "router/Cargo.lock")
        expect("untracked lockfile", lockfile_status(router), 1)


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
        ("workspace member", package("MIT", None, "/repo/router/core/Cargo.toml", "pipimink-router-core"), 0),
        ("unknown name without a source", package("MIT", None, "/repo/router/vendor/x/Cargo.toml"), 1),
        ("path outside", package("MIT", None, "/repo/other/Cargo.toml", "pipimink-router"), 1),
        ("sibling path", package("MIT", None, "/repo/router-other/Cargo.toml", "pipimink-router"), 1),
        ("git", package("MIT", "git+https://example.com/x#0"), 1),
        ("other registry", package("MIT", "registry+https://example.com/index"), 1),
    ]:
        metadata = {"workspace_root": root, "packages": [candidate]}
        expect(f"source {name}", len(checker.bad_sources(metadata)), want)

    for name, manifest, reason in [
        ("x", "/repo/router/vendor/x/Cargo.toml", "not on the list of workspace packages"),
        ("pipimink-router", "/repo/other/Cargo.toml", "path outside the workspace"),
    ]:
        metadata = {"workspace_root": root, "packages": [package("MIT", None, manifest, name)]}
        expect(f"reason for {manifest}", checker.bad_sources(metadata), [f"{name} 1.0.0: {reason}"])

    hostile = package("MIT\n::error::injected\r::warning::x", name="x\n::error::name")
    with tempfile.NamedTemporaryFile("w", suffix=".json", encoding="utf-8") as handle:
        json.dump({"workspace_root": root, "packages": [hostile]}, handle)
        handle.flush()
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            checker.main(["licences", handle.name])
        expect("hostile metadata stays on one line", len(output.getvalue().splitlines()), 1)
        expect("hostile metadata starts no command", output.getvalue().startswith("::"), False)

    legacy = package("##[error]x ###[warning]y", name="x##[group]")
    with tempfile.NamedTemporaryFile("w", suffix=".json", encoding="utf-8") as handle:
        json.dump({"workspace_root": root, "packages": [legacy]}, handle)
        handle.flush()
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            checker.main(["licences", handle.name])
        expect("finding without ##[", "##[" in output.getvalue(), False)

    # The output of a failed step goes through "quote" in router-check.sh.
    done = subprocess.run(
        [sys.executable, str(pathlib.Path(__file__).with_name("router-metadata.py")), "quote"],
        input=b"::error::a\nb ##[error]c ###[d\r::e\x1b[0m\n#\x00#[f\n",
        capture_output=True,
    )
    expect("quoted output", done.stdout, b"| ::error::a\n| b #\\x23[error]c ##\\x23[d::e[0m\n| #\\x23[f\n")

    lockfile_cases(expect)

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
