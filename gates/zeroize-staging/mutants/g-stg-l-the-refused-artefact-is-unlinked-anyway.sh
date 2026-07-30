#!/usr/bin/env sh
# MUTANT for G-STG-l (an artefact the destruction cannot process is refused AND LEFT WHERE IT IS —
# 24STAGE-P5). The builder's defect class 5, and it is the version a code review passes.
#
# THE DEFECT: the refusal is computed, recorded as a cause — and the unlink runs anyway. One `return` becomes
# an append. Everything that LOOKS like the fix is present: the artefact is measured, the volume is consulted,
# the refusal names the path and says the artefact was NOT destroyed. Then the entry is removed, the Lstat
# oracle downstream sees an absence, and the whole call returns nil.
#
# WHAT IT COSTS: an entry removed WITHOUT its bytes being overwritten is 24STAGE-P2 exactly — the directory
# entry goes, the plaintext stays on the medium, and nothing is left to name it. It is strictly worse than the
# defect this obligation was written for: there, the artefact survived and the operator was told nothing;
# here, the artefact's bytes survive on the disk, the artefact's NAME does not, and the operator is told
# {"zeroized":true}. "Refusing means leaving it exactly where it is and SAYING SO" is the sentence in the
# product that this mutant deletes.
#
# EFFECT: the unprocessable artefact is gone from the directory, ShredStagingDir reports nil, and Gone answers
# TRUE over a staging dir whose plaintext is on the medium -> G-STG-l RED.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-stg-l-unlinked-anyway: ${f} missing" >&2; exit 1; }

# RE-AUTHORED 2026-07-30 (24STAGE-P6 acceptance) — THE MUTANT ROTTED, LOUDLY, AND IT IS THE REVIEWER'S.
#
# This script anchored on `[ "$(grep -cxF '\t\t\treturn refusal' "${f}")" != "1" ]` — EXACTLY ONE early return
# of that shape in the file. Obligation 12 (24STAGE-P6) legitimately added a SECOND, descriptorRefusal's, so
# the count became 2 and the script refused to apply. The failure was loud and its stated cause was accurate,
# which is the behaviour to want from a rotted mutant — but it is STILL my own §7.1 sentence from the previous
# round failing at a different line: *a count is only evidence if the thing counted occurs nowhere else.*
# Worse, the perl below was ALSO wrong in the same way and would have been silent about it: `_ = f.Close()`
# followed by `return refusal` now matches TWICE, and a non-global s### takes the FIRST — descriptorRefusal's,
# which is the wrong branch and a different mutant's subject entirely.
#
# THE REPAIR, and it generalises: anchor on the BRANCH, not on the idiom. Both halves below now start from the
# `overwriteInfeasible` line, which names this mutant's own subject and occurs once.
anchor='		} else if refusal := overwriteInfeasible(t.display, fi); refusal != nil {'
if [ "$(grep -cxF "${anchor}" "${f}")" != "1" ]; then
    echo "mutant g-stg-l-unlinked-anyway: the feasibility refusal's branch is not where this mutant expects it" >&2
    echo "  — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#(\Q		} else if refusal := overwriteInfeasible(t.display, fi); refusal != nil {\E\n.*?)\Q			_ = f.Close()\E\n\Q			return refusal\E#${1}\t\t\t_ = f.Close()\n\t\t\tcauses = append(causes, refusal) // MUTANT g-stg-l-unlinked-anyway: recorded, and unlinked anyway#s' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-stg-l-unlinked-anyway' "${f}" || { echo "mutant g-stg-l-unlinked-anyway: marker not present" >&2; exit 1; }
# The DELETION post-check, asked of THIS BRANCH rather than of a count: nothing between the feasibility
# refusal's condition and the end of the file may still return a refusal. (There is no later one, so a match
# here means either the mutation missed or a branch appeared that this mutant does not know about — both are
# reasons to refuse to apply rather than to certify.)
if perl -0ne 'exit(/overwriteInfeasible\(path, fi\); refusal != nil \{.*?return refusal/s ? 0 : 1)' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: the feasibility branch's early return SURVIVES — the mutation did" >&2
    echo "  not land on the branch this mutant is about." >&2
    exit 1
fi
# ...and the OTHER early return — obligation 12's, on the descriptor — must be UNTOUCHED. Without this check
# the mutation could land on the wrong branch and the script would still report success, which is docs/04 #3
# (a name pointing at nothing) inside the mechanism built to catch names pointing at nothing.
if ! perl -0ne 'exit(index($_, "} else if refusal := descriptorRefusal(t.display, fi); refusal != nil {\n\t\t\t_ = f.Close()\n\t\t\treturn refusal") >= 0 ? 0 : 1)' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: over-applied — obligation 12's refusal (descriptorRefusal) no longer" >&2
    echo "  returns before the unlink; that is g-stg-j's subject, not this one." >&2
    exit 1
fi

# Over-application: the refusal must still be COMPUTED and the unlink must still be there, or this stops being
# "the report is perfect and the bytes are gone" and becomes g-stg-l-as-shipped's mutation.
if ! grep -qF 'if refusal := overwriteInfeasible(t.display, fi); refusal != nil {' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: over-applied — the feasibility check itself was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if need := fi.Size() - allocated; need > available {' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: over-applied — the refusal's own condition was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if rerr := t.remove(); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: over-applied — the unlink was disturbed" >&2
    exit 1
fi
if ! grep -qF 'window := int64(shredWindowBytes)' "${f}"; then
    echo "mutant g-stg-l-unlinked-anyway: over-applied — the bounded window (G-PT-j) was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file. (Measured at authoring: the anchored
# `_ = f.Close()` line is re-emitted unchanged, so git reports -1/+1. The first version of this guard asserted
# -2/+2 and the runner correctly refused the mutant.)
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-l-unlinked-anyway: the mutation's diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation replaces the refusal's early return with a recorded cause:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-l-unlinked-anyway: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-l-unlinked-anyway applied: the refused artefact is unlinked without being overwritten"
