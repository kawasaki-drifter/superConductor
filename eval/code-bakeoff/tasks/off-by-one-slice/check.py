#!/usr/bin/env python3
# Hidden grader for off-by-one-slice. Never copied into workspace/ (G-CEVAL-d). Exercises n==1 and
# n==len(items), the two edges the off-by-one bug gets wrong even where the visible test's single
# n==3 case might accidentally pass a partial fix.
import importlib
import sys


def main():
    if len(sys.argv) != 2:
        print("usage: check.py <workspace-dir>", file=sys.stderr)
        return 2
    sys.path.insert(0, sys.argv[1])
    try:
        stats = importlib.import_module("stats")
    except Exception as e:  # noqa: BLE001
        print("check: cannot import stats: %s" % e, file=sys.stderr)
        return 1

    items = [1, 2, 3, 4, 5]
    cases = [(3, [3, 4, 5]), (1, [5]), (5, [1, 2, 3, 4, 5]), (2, [4, 5])]
    for n, want in cases:
        got = stats.last_n(items, n)
        if got != want:
            print("check: last_n(%r, %r) = %r, want %r" % (items, n, got, want), file=sys.stderr)
            return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
