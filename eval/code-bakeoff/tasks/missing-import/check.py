#!/usr/bin/env python3
# Hidden grader for missing-import. Never copied into workspace/ (G-CEVAL-d). Exercises more (word, n)
# pairs than the visible test_greet.py does.
import importlib
import sys


def main():
    if len(sys.argv) != 2:
        print("usage: check.py <workspace-dir>", file=sys.stderr)
        return 2
    sys.path.insert(0, sys.argv[1])
    try:
        greet = importlib.import_module("greet")
    except Exception as e:  # noqa: BLE001
        print("check: cannot import greet: %s" % e, file=sys.stderr)
        return 1

    cases = [(("hi", 4), "hi hi"), (("a", 1), "a"), (("x", 5), "x x x"), (("solo", 0), "")]
    for (word, n), want in cases:
        try:
            got = greet.shout_count(word, n)
        except Exception as e:  # noqa: BLE001
            print("check: shout_count(%r, %r) raised %r" % (word, n, e), file=sys.stderr)
            return 1
        if got != want:
            print("check: shout_count(%r, %r) = %r, want %r" % (word, n, got, want), file=sys.stderr)
            return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
