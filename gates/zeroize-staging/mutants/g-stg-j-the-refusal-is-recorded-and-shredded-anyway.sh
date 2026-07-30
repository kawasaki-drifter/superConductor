#!/usr/bin/env sh
# MUTANT for G-STG-j (the shred is bounded by INODE, not by PATH — 24STAGE-P4), and it is the version of the
# defect that a code review PASSES.
#
# THE DEFECT: the refusal is recorded and the file is shredded anyway. One `break`. The report is complete and
# correct — the entry is named in sc.refusals, ShredStagingDir returns non-nil, stagingPlaintextGone answers
# (false, err), the operator gets a 500 that names the path — and the operator's bytes are gone. Everything
# that LOOKS like the fix is present; the only thing missing is the part where the destruction does not happen.
#
# It is not a hypothetical shape. "Record it and carry on" is the default reflex of every error-collecting
# loop in this file (sc.unknown, sc.refusals and the survivors join in ShredStagingDir all work that way), and
# it is the one place in the traversal where the collection must ALSO be a decision not to act.
#
# THE POINT OF THIS MUTANT is that G-STG-j's first assertion is not the refusal but the BYTES: a gate that
# only checked "the shred reports an error naming the entry" would be green here, and this project has shipped
# that mistake — a report about a destruction, standing in for the destruction (24ZERO-P2, docs/04 #1).
#
# EFFECT: the operator's file outside the staging dir is overwritten with random bytes while the refusal names
# it correctly -> G-STG-j RED.
set -eu

f="services/knowledge/staging_shred.go"
[ -f "${f}" ] || { echo "mutant g-stg-j: ${f} missing" >&2; exit 1; }

anchor='				break // NOT plaintext this destruction may touch. See containmentRefusal.'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-stg-j-refusal: the break that withholds a refused entry from sc.plaintext not found — the" >&2
    echo "  mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q				break // NOT plaintext this destruction may touch. See containmentRefusal.\E#\t\t\t\t// MUTANT g-stg-j-refusal: the refusal is RECORDED and the file is shredded anyway — the report is\n\t\t\t\t// perfect and the operator'"'"'s bytes are gone.#' "${f}"

# --- Verification: the deleted thing must be GONE, and nothing else may have moved ---------------------
grep -qF 'MUTANT g-stg-j-refusal' "${f}" || { echo "mutant g-stg-j-refusal: marker not present after mutation" >&2; exit 1; }
# The DELETION post-check (H-p3-7). There must be no `break` left in the traversal's switch: the one this
# mutant removes is the only one, and a mutation that did not land looks exactly like one that did.
if grep -qF 'break // NOT plaintext this destruction may touch' "${f}"; then
    echo "mutant g-stg-j-refusal: the break SURVIVES — the mutation did not land." >&2
    exit 1
fi
# The refusal must still be RECORDED, or this mutant reds the gate as the plain no-bound mutant
# (g-stg-j-24stage-p4-as-it-shipped) instead of as the report-without-the-act one it claims to be.
#
# RE-AUTHORED 2026-07-30 (24STAGE-P5 acceptance, reviewer, and this one is MINE TWICE OVER). This guard
# COUNTED `sc.refusals = append(sc.refusals, refusal)` and required exactly 1. Obligation 10 introduced a
# SECOND, entirely legitimate refusal of the same shape (filesystemRefusal), so the count became 2 and the
# mutant aborted with the message "the refusal is no longer recorded" — A FALSE STATEMENT NAMING THE WRONG
# CAUSE. The refusal was recorded; the product grew another one. That is §3(a)'s own sentence — *a count is
# only evidence if the thing counted occurs nowhere else* — failing inside a mutant written in the same hour
# as the sentence, and the builder was right to refuse to repair it and right not to rename its variable to
# keep my count at 1 (REPORT-24STAGE-P5-builder.md §4).
#
# The repair is the CONTAINMENT refusal's own recording, checked as the adjacent PAIR that is unique in this
# file, plus the diff guard below which already proves nothing else moved.
if ! perl -0ne 'exit(index($_, "if refusal := containmentRefusal(root, p, info); refusal != nil {\n\t\t\t\tsc.refusals = append(sc.refusals, refusal)") >= 0 ? 0 : 1)' "${f}"; then
    echo "mutant g-stg-j-refusal: the CONTAINMENT refusal is no longer recorded — this mutant deletes the BREAK only." >&2
    exit 1
fi
if [ "$(grep -cF 'containmentRefusal(root, p, info)' "${f}")" != "1" ]; then
    echo "mutant g-stg-j-refusal: the containment check itself was disturbed — this mutant deletes the BREAK only." >&2
    exit 1
fi
# GUARD THE DIFF: one line out, two in, nothing else in the file. (Why this form and not a grep over
# neighbouring lines: REPORT-24STAGE-P4-24SWEEP-P3-builder.md §4 — a guard pinned to a line a live row will
# change accuses the fix instead of catching over-application.)
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-j-refusal: the mutation's diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation removes exactly the break and adds a two-line marker comment:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-j-refusal: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-j-refusal applied: the entry is refused in the report and destroyed on the disk"
