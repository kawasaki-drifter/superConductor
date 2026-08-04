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
# RE-ANCHORED 2026-08-04 (r61) — 24SPILL-P19's CENSUS moved the containment decision out of the walk and
# into a loop over the collected `regulars`, so the statement that withholds a refused entry from
# sc.plaintext is now a `continue` at three tabs, not a `break` at four, and containmentRefusal's arguments
# changed with it. THE MUTATION IS UNCHANGED IN SUBSTANCE: delete the statement, and the entry is refused
# in the report AND shredded on the disk.
set -eu

f="services/knowledge/staging_shred.go"
[ -f "${f}" ] || { echo "mutant g-stg-j: ${f} missing" >&2; exit 1; }

anchor='			continue // NOT plaintext this destruction may touch. See containmentRefusal.'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-stg-j-refusal: the break that withholds a refused entry from sc.plaintext not found — the" >&2
    echo "  mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q			continue // NOT plaintext this destruction may touch. See containmentRefusal.\E#\t\t\t// MUTANT g-stg-j-refusal: the refusal is RECORDED and the file is shredded anyway — the report is\n\t\t\t// perfect and the operator'"'"'s bytes are gone.#' "${f}"

# --- Verification: the deleted thing must be GONE, and nothing else may have moved ---------------------
grep -qF 'MUTANT g-stg-j-refusal' "${f}" || { echo "mutant g-stg-j-refusal: marker not present after mutation" >&2; exit 1; }
# The DELETION post-check (H-p3-7). There must be no `break` left in the traversal's switch: the one this
# mutant removes is the only one, and a mutation that did not land looks exactly like one that did.
if grep -qF 'continue // NOT plaintext this destruction may touch' "${f}"; then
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
if ! perl -0ne 'exit(index($_, "if refusal := containmentRefusal(root, e, nameCensus[e.id], censusComplete); refusal != nil {\n\t\t\tsc.refusals = append(sc.refusals, refusal)") >= 0 ? 0 : 1)' "${f}"; then
    echo "mutant g-stg-j-refusal: the CONTAINMENT refusal is no longer recorded — this mutant deletes the BREAK only." >&2
    exit 1
fi
if [ "$(grep -cF 'containmentRefusal(root, e, nameCensus[e.id], censusComplete)' "${f}")" != "1" ]; then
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

# --- SITE 2: the DESTRUCTION stops asking how many names the object has (obligation 12, 24STAGE-P6) -----
#
# RE-AUTHORED 2026-07-30 (24STAGE-P6 acceptance, reviewer's — the SECOND time this script has been re-authored,
# and the two reasons are different: the first was a broken count guard of mine, this one is a second site
# arriving). It MEASURED GREEN at a61d5b2, correctly: with the `break` gone the entry reaches shredFile, and
# obligation 12 re-decides the link count on the OPEN DESCRIPTOR and refuses it there. The builder measured
# which decision holds it (REPORT-24STAGE-P6-builder.md §4): D3.
#
# THE MUTANT'S THESIS IS UNCHANGED AND IS WHY THIS PAIRING IS THE RIGHT ONE — "the report is perfect and the
# bytes are gone." The traversal still RECORDS the containment refusal (only the `break` goes), so
# ShredStagingDir still returns non-nil, still names the entry, and stagingPlaintextGone still answers
# (false, err): the operator gets a 500 they can act on. And the operator's bytes are overwritten with
# crypto/rand anyway, because neither site now withholds the entry from the overwrite. That is precisely the
# defect a code review passes, which is this mutant's whole reason to exist, and it is the same second site
# g-stg-j-24stage-p4-as-it-shipped uses — deliberately, because the DESTRUCTION half of the fix is one
# decision and the two traversal halves it pairs with are different defects.
s="services/knowledge/seal_db.go"
[ -f "${s}" ] || { echo "mutant g-stg-j-refusal: ${s} missing" >&2; exit 1; }

anchor2='	names, ok := hardLinkCount(fi)'
if ! grep -qxF "${anchor2}" "${s}"; then
    echo "mutant g-stg-j-refusal: descriptorRefusal's link count is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	names, ok := hardLinkCount(fi)\E\n.*?\Qdirectory the product owns", path, names)\E\n\Q	}\E\n#\t// MUTANT g-stg-j-refusal: the descriptor is checked for being a REGULAR FILE and nothing else.\n#s' "${s}"

grep -qF 'MUTANT g-stg-j-refusal' "${s}" || { echo "mutant g-stg-j-refusal: marker not present in ${s}" >&2; exit 1; }
# Deletion post-checks, exact-line rather than by count (staging_shred.go has its own hardLinkCount call, and a
# count guard over a recurring idiom is the rot class REPORT-24STAGE-P6-builder.md §4 diagnosed).
if grep -qxF "${anchor2}" "${s}"; then
    echo "mutant g-stg-j-refusal: descriptorRefusal's link count SURVIVES — the mutation did not land." >&2
    exit 1
fi
if grep -qF 'is a regular file with %d names (hard links)' "${s}"; then
    echo "mutant g-stg-j-refusal: the descriptor's multiple-names refusal SURVIVES — the mutation did not land." >&2
    exit 1
fi
# Over-application. Everything that makes this "the report is perfect" must survive: the entry-type half of
# descriptorRefusal, its early RETURN before the unlink, and the feasibility refusal beside it.
grep -qF 'if !fi.Mode().IsRegular() {' "${s}" ||
    { echo "mutant g-stg-j-refusal: over-applied — descriptorRefusal's entry-type check was disturbed" >&2; exit 1; }
grep -qF 'if refusal := descriptorRefusal(t.display, fi); refusal != nil {' "${s}" ||
    { echo "mutant g-stg-j-refusal: over-applied — shredFile no longer consults descriptorRefusal at all" >&2; exit 1; }
grep -qF 'if refusal := overwriteInfeasible(t.display, fi); refusal != nil {' "${s}" ||
    { echo "mutant g-stg-j-refusal: over-applied — the feasibility refusal (G-STG-l) was disturbed" >&2; exit 1; }
# GUARD THE DIFF for this file by ADDED lines only: the deleted block is two multi-line error MESSAGES, and
# pinning their line count pins prose a contract amendment may reword — the guard would then accuse the fix.
as="$(git diff -U0 HEAD -- "${s}" | grep -c '^+[^+]' || true)"
if [ "${as}" != "1" ]; then
    echo "mutant g-stg-j-refusal: the descriptor mutation ADDED ${as} lines, not the single marker comment:" >&2
    git diff -U0 HEAD -- "${s}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-j-refusal: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-j-refusal applied: the entry is refused in the report, at both sites, and destroyed on the disk"
