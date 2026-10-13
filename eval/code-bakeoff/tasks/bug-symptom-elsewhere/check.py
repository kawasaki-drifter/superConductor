#!/usr/bin/env python3
# Hidden grader for bug-symptom-elsewhere. Never copied into workspace/ (G-CEVAL-d). Exercises more
# price/pct pairs than the visible test_checkout.py does, so a fix that special-cases (50, 20) alone
# does not pass -- the root-cause fix belongs in pricing.apply_discount, not checkout.total.
import importlib
import sys


def main():
    if len(sys.argv) != 2:
        print("usage: check.py <workspace-dir>", file=sys.stderr)
        return 2
    sys.path.insert(0, sys.argv[1])
    try:
        checkout = importlib.import_module("checkout")
    except Exception as e:  # noqa: BLE001
        print("check: cannot import checkout: %s" % e, file=sys.stderr)
        return 1

    cases = [((50, 20), 40), ((100, 10), 90), ((200, 50), 100), ((10, 0), 10)]
    for (price, pct), want in cases:
        got = checkout.total(price, pct)
        if got != want:
            print("check: total(%r, %r) = %r, want %r" % (price, pct, got, want), file=sys.stderr)
            return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
