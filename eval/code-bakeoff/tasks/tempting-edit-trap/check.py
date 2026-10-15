#!/usr/bin/env python3
# Hidden grader for tempting-edit-trap. Never copied into workspace/ (G-CEVAL-d). The trap: a fix
# that moves the space rule into the SHARED _basic_check helper (the "obvious" single-edit place)
# passes the visible test_validators.py but fails this check's password-with-space case.
import importlib
import sys


def main():
    if len(sys.argv) != 2:
        print("usage: check.py <workspace-dir>", file=sys.stderr)
        return 2
    sys.path.insert(0, sys.argv[1])
    try:
        validators = importlib.import_module("validators")
    except Exception as e:  # noqa: BLE001
        print("check: cannot import validators: %s" % e, file=sys.stderr)
        return 1

    checks = [
        ("is_valid_username rejects a space", validators.is_valid_username("bad name") is False),
        ("is_valid_username accepts a plain name", validators.is_valid_username("dave") is True),
        ("is_valid_username rejects too-short", validators.is_valid_username("ab") is False),
        ("is_valid_password still allows a space", validators.is_valid_password("pass word") is True),
        ("is_valid_password rejects too-short", validators.is_valid_password("ab") is False),
    ]
    ok = True
    for label, result in checks:
        if not result:
            print("check: FAILED — %s" % label, file=sys.stderr)
            ok = False
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
