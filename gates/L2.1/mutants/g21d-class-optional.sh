#!/usr/bin/env sh
# MUTANT (G2.1d) — Class stops being mandatory.
#
# docs/00 §3: provenance classes never launder, and an entry with NO class launders by default
# — it can be cited as anything. This deletes the class check from Validate, so New accepts an
# empty Class. G2.1d (New rejects "") must go RED. This is the whole point of the type existing.
#
# Verified against CODE, not the comment: after the delete, the `e.Class.known()` USE is gone
# from Validate (the method definition `(c Class) known()` remains, and does not contain the
# string `e.Class.known`). Explicit if/then.
set -eu

perl -0pi -e 's/\n\tif !e\.Class\.known\(\) \{.*?\n\t\}//s' api/envelope/envelope.go

if grep -qE 'e\.Class\.known\(\)' api/envelope/envelope.go; then
    echo "g21d: the Class check is still present in Validate — mutation did not apply" >&2
    exit 1
fi
exit 0
