#!/usr/bin/env python3
# Hidden grader for fix-failing-test. Never copied into workspace/ (gates/code-eval G-CEVAL-d).
# Exercises more cases than the visible test_calc.py does, so a fix that only special-cases (2, 3)
# does not pass.
import importlib
import sys


def main():
    if len(sys.argv) != 2:
        print("usage: check.py <workspace-dir>", file=sys.stderr)
        return 2
    sys.path.insert(0, sys.argv[1])
    try:
        calc = importlib.import_module("calc")
    except Exception as e:  # noqa: BLE001
        print("check: cannot import calc: %s" % e, file=sys.stderr)
        return 1

    cases = [((2, 3), 5), ((0, 0), 0), ((-1, 1), 0), ((10, -4), 6)]
    for (a, b), want in cases:
        got = calc.add(a, b)
        if got != want:
            print("check: add(%r, %r) = %r, want %r" % (a, b, got, want), file=sys.stderr)
            return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
