#!/usr/bin/env python3
# Hidden grader for two-file-consistency. Never copied into workspace/ (G-CEVAL-d). Parses
# CHANGELOG.md's own top heading rather than hardcoding "1.2.1", so a reference change to either file
# (not just version.py) would still be graded correctly if a future amendment edited the fixture.
import importlib
import os
import re
import sys


def main():
    if len(sys.argv) != 2:
        print("usage: check.py <workspace-dir>", file=sys.stderr)
        return 2
    root = sys.argv[1]
    changelog_path = os.path.join(root, "CHANGELOG.md")
    try:
        with open(changelog_path, "r", encoding="utf-8") as f:
            changelog = f.read()
    except OSError as e:
        print("check: cannot read CHANGELOG.md: %s" % e, file=sys.stderr)
        return 1

    m = re.search(r"^##\s+(\S+)", changelog, re.MULTILINE)
    if not m:
        print("check: CHANGELOG.md has no '## <version>' heading", file=sys.stderr)
        return 1
    top_version = m.group(1)

    sys.path.insert(0, root)
    try:
        version_mod = importlib.import_module("version")
    except Exception as e:  # noqa: BLE001
        print("check: cannot import version: %s" % e, file=sys.stderr)
        return 1

    if getattr(version_mod, "VERSION", None) != top_version:
        print(
            "check: version.VERSION=%r, CHANGELOG.md's top entry is %r — they must match"
            % (getattr(version_mod, "VERSION", None), top_version),
            file=sys.stderr,
        )
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
