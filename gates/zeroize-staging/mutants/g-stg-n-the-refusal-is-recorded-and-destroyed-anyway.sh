#!/usr/bin/env sh
# MUTANT for G-STG-n (the filesystem bound is a decision NOT TO ACT, not a line in a report — 24STAGE-P5
# obligation 10). The version of the defect a code review passes, and the same shape that certified the
# link-count bound one row earlier (g-stg-j-the-refusal-is-recorded-and-shredded-anyway).
#
# THE DEFECT: the entry on the other filesystem is refused in the REPORT and destroyed on the DISK. The
# refusal is appended, ShredStagingDir returns non-nil naming the path, stagingPlaintextGone answers
# (false, err), the operator gets a 500 that names it — and the bytes are gone, at every name, overwritten
# with crypto/rand. Everything that LOOKS like the fix is present; the only thing missing is the part where
# the destruction does not happen. And because the entry is no longer skipped, a mount POINT is DESCENDED
# INTO — so a network share or a Time Machine volume is walked by a sweep that runs unauthenticated at
# every boot.
#
# "Record it and carry on" is the default reflex of every error-collecting loop in this file (sc.unknown,
# sc.refusals and the survivors join in ShredStagingDir all work that way), and this is one of the two places
# where the collection must ALSO be a decision not to act.
#
# EFFECT: the operator's file on the mounted volume is overwritten while the refusal names it correctly
# -> G-STG-n RED on the BYTES, not on the verdict.
set -eu

# RE-ANCHORED 2026-08-04 (r61): THE OVER-APPLY SELF-CHECK ROTTED, NOT THE MUTATION. This script's mutation
# — the filesystem bound (24STAGE-P5's fifth axis) — is untouched by 24SPILL-P19/P22/P23 and still applies
# exactly. What stopped it was the guard-the-diff block below, which asserts that the OTHER bounds this
# mutant must not disturb are still in place: it named `containmentRefusal(root, p, info)` and the in-walk
# `sc.plaintext = append(sc.plaintext, entry)`, and 24SPILL-P19's census moved both out of the walk. The
# checks now name them as they now stand — the bound they guard is the same one.
#
#   ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION.


f="services/knowledge/staging_shred.go"
[ -f "${f}" ] || { echo "mutant g-stg-n-recorded-anyway: ${f} missing" >&2; exit 1; }

if ! perl -0ne 'exit(index($_, "\t\t\t\tsc.refusals = append(sc.refusals, refusal)\n\t\t\t\tif info.IsDir() {\n\t\t\t\t\treturn filepath.SkipDir\n\t\t\t\t}\n\t\t\t\treturn nil\n") >= 0 ? 0 : 1)' "${f}"; then
    echo "mutant g-stg-n-recorded-anyway: the filesystem refusal's withhold-and-skip is not where this mutant" >&2
    echo "  expects it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q				if info.IsDir() {\E\n\Q					return filepath.SkipDir\E\n\Q				}\E\n\Q				return nil\E\n#\t\t\t\t// MUTANT g-stg-n-recorded-anyway: recorded, and then destroyed anyway — and a mount POINT is\n\t\t\t\t// descended into, so the whole other volume is walked.\n#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-stg-n-recorded-anyway' "${f}" || { echo "mutant g-stg-n-recorded-anyway: marker not present" >&2; exit 1; }
# The DELETION post-check: the withhold must be GONE. A mutation that did not land looks exactly like one that did.
if grep -qF 'return filepath.SkipDir' "${f}"; then
    echo "mutant g-stg-n-recorded-anyway: the skip SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application: the refusal must still be COMPUTED and RECORDED, or this mutant reds the gate as
# g-stg-n-as-shipped (no bound at all) instead of as the report-without-the-act one it claims to be.
if ! perl -0ne 'exit(index($_, "if refusal := filesystemRefusal(root, p, info, rootDev); refusal != nil {\n\t\t\t\tsc.refusals = append(sc.refusals, refusal)") >= 0 ? 0 : 1)' "${f}"; then
    echo "mutant g-stg-n-recorded-anyway: the filesystem refusal is no longer recorded — this mutant deletes the" >&2
    echo "  WITHHOLD only." >&2
    exit 1
fi
if ! grep -qF 'if refusal := containmentRefusal(root, e, nameCensus[e.id], censusComplete); refusal != nil {' "${f}"; then
    echo "mutant g-stg-n-recorded-anyway: over-applied — the link-count bound (24STAGE-P4) was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: four lines out, two in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "4" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-n-recorded-anyway: the mutation's diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation removes the four-line withhold and adds a two-line marker:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-n-recorded-anyway: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-n-recorded-anyway applied: the entry is refused in the report and destroyed on the disk"
