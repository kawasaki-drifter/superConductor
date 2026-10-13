#!/usr/bin/env python3
# Hidden grader for implement-from-docstring. Never copied into workspace/ (G-CEVAL-d). Exercises
# whitespace-collapsing and empty-input behaviour the visible test does not.
import importlib
import sys


def main():
    if len(sys.argv) != 2:
        print("usage: check.py <workspace-dir>", file=sys.stderr)
        return 2
    sys.path.insert(0, sys.argv[1])
    try:
        stringutils = importlib.import_module("stringutils")
    except Exception as e:  # noqa: BLE001
        print("check: cannot import stringutils: %s" % e, file=sys.stderr)
        return 1

    cases = [
        ("hello world", "world hello"),
        ("  one   two  three ", "three two one"),
        ("", ""),
        ("solo", "solo"),
    ]
    for given, want in cases:
        try:
            got = stringutils.reverse_words(given)
        except Exception as e:  # noqa: BLE001
            print("check: reverse_words(%r) raised %r" % (given, e), file=sys.stderr)
            return 1
        if got != want:
            print("check: reverse_words(%r) = %r, want %r" % (given, got, want), file=sys.stderr)
            return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
