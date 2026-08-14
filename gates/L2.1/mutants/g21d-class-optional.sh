#!/usr/bin/env sh
# MUTANT (G2.1d) — Class stops being mandatory.
#
# docs/00 §3: provenance classes never launder, and an entry with NO class launders by default
# — it can be cited as anything. This deletes the class check from Validate, so New accepts an
# empty Class. G2.1d (New rejects "") must go RED. This is the whole point of the type existing.
#
# RE-AUTHORED 2026-08-14 (r130), AND THE REASON IS A DEFECT IN THIS SCRIPT, NOT ONLY IN ITS ANCHOR.
# 24GROUND-P13 (`b3d81302`) EXPORTED the predicate — `known()` became `Known()` — because the closed set
# was closed only at the envelope's own door and a class the product never recognised rode a CLAIM past it.
# Both of this script's strings then named something that does not exist, and the two failures were NOT
# alike:
#
#   - the perl substitution matched nothing and changed the file not at all;
#   - the self-check `grep -qE 'e\.Class\.known\(\)'` ALSO matched nothing — because it, too, was spelled
#     against the departed name — so the "did it apply?" test PASSED and the script `exit 0`ed.
#
# It reported success having mutated nothing: `docs/04` #3, a name pointing at nothing, inside the
# mechanism built to catch names pointing at nothing, and it is the reviewer's own third instance of it.
# `--verify-applies` caught it at r129 only because that runner asks whether the tree CHANGED, not whether
# the script said it did. **A POST-CHECK SPELLED IN THE SAME VOCABULARY AS THE MUTATION FAILS IN THE SAME
# DIRECTION AS THE MUTATION** — if the anchor is wrong, the check that would notice is wrong identically.
# The repair is not a new spelling; it is a PRE-COUNT: assert the anchor is present EXACTLY ONCE BEFORE
# mutating, so a departed name is a loud refusal instead of a silent success.
#
# Verified against CODE, not the comment: the `e.Class.Known()` USE is counted before and is gone after
# (the method DEFINITION `func (c Class) Known() bool` remains and does not contain the string
# `e.Class.Known`). Explicit if/then.
set -eu

f=api/envelope/envelope.go
[ -f "${f}" ] || { echo "g21d: ${f} missing" >&2; exit 1; }

before='	if !e.Class.Known() {'
n="$(grep -cxF "${before}" "${f}" || true)"
if [ "${n}" != "1" ]; then
    echo "g21d: expected the Class check in Validate exactly once, found ${n} in ${f} — this mutant has" >&2
    echo "  ROTTED against the source it targets. Re-author it: find where Validate refuses an unknown or" >&2
    echo "  empty Class and delete THAT, rather than re-spelling this grep." >&2
    exit 1
fi

perl -0pi -e 's/\n\tif !e\.Class\.Known\(\) \{.*?\n\t\}//s' "${f}"

if grep -qF 'e.Class.Known()' "${f}"; then
    echo "g21d: the Class check is still present in Validate — mutation did not apply" >&2
    exit 1
fi
# The Kind check must survive: this mutant is about the CLASS being mandatory, and a mutation that took
# both would red G2.1d for a reason it did not name.
if ! grep -qF 'e.Kind.known()' "${f}"; then
    echo "g21d: over-applied — the Kind check went with it. This mutation deletes the CLASS check only." >&2
    exit 1
fi
if ! buildout=$(go build ./api/envelope/ 2>&1); then
    echo "g21d: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
