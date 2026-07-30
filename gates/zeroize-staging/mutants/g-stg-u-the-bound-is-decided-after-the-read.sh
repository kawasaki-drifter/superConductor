#!/usr/bin/env sh
# MUTANT for G-STG-u (THE READ IS NOT ATTEMPTED — obligation 12, CONTRACT.md §13, OPEN-FINDINGS 24COST-P1).
# EXACTLY ONE HALF: the pre-read bound is deleted and the deferred `recover()` is left in place.
#
# THE DEFECT, AND IT IS NOW THE ONE THIS GATE IS ACTUALLY NAMED FOR. The artefact is opened on a descriptor,
# stat'd, and its size compared against the bound — AFTER the bytes have been consumed instead of before.
# `ReadWhole` keeps the LimitReader, so the read is still capped at what the artefact CLAIMED, and it keeps a
# refusal that names the artefact and the bound. Every word of the refusal is true. The box has already paid.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, and why it is the most plausible edit anyone will ever make to this
# function: post-read the code already has `len(body)` and `max` in scope, so checking there looks like the
# same check done once instead of twice, and it deletes eight lines. THE BUILDER MEASURED THIS EXACT SHAPE
# and reported it as the sharpest thing in its round (REPORT-24COST-P2-24STAGE-P8-builder.md §2): with the
# enforcement removed and the after-the-fact check left in place, *"the refusal is correct, honest, names the
# artefact — and the box has already paid the two gigabytes."* A FIX THAT REPORTS A PROPERTY IS NOT A FIX
# THAT HOLDS IT, and a gate that reads the returned error cannot tell the two apart. G-STG-u asserts
# ALLOCATION, which is the only axis that can.
#
# RE-ANCHORED 2026-07-30 AT THE ACCEPTANCE OF `24COST-P2` — ROT CLASS: *the anchor pins a line the fix MOVED*
# (builder's `H-r10-1`). This mutant used to delete `readInfeasible(path, fi, corpusDir)`'s call in
# `staged_read.go`. BR-3 moved the mechanism to `core/artefact.ReadWhole` — the one home over ten sites — so
# the mutation moves with it. That is not a relocation of convenience: the property G-STG-u observes is now
# implemented there, and a mutant left pointing at the old site would certify a line that no longer decides
# anything. The RE-ANCHORED mutant certifies ten sites where the old one certified one.
#
# EFFECT: the 2 GiB-apparent staging corpus is admitted, `io.ReadAll` consumes what it claimed, TotalAlloc
# delta goes from ~1 MiB to ~2 GiB -> G-STG-u RED. G-STG-s stays green (an ordinary corpus is admitted by a
# bound that is asked too late, just as it is by one asked in time), and G-STG-t stays green in the sense
# that matters — it is not in this mutant's `.gate`, and its own mutation is the LimitReader, not this.
set -eu

f="core/artefact/read.go"
[ -f "${f}" ] || { echo "mutant g-stg-u-unbounded: ${f} missing" >&2; exit 1; }

# RE-ANCHORED 2026-07-30 at 24COST-P7's acceptance. The MUTATION — deleting obligation 12's pre-read size
# bound — is untouched and still lives in ReadWhole. TWO of this script's over-application checks moved with
# BR-7: the entry-type refusal and the descriptor stat are now in `core/artefact/open.go`, which ReadWhole
# CALLS. Both are re-pointed rather than dropped; each is what stops this RED being read as some other
# obligation's.
o="core/artefact/open.go"
[ -f "${o}" ] || { echo "mutant g-stg-u-unbounded: ${o} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the one branch being perturbed. `ReadWhole` is BR-3's
# one home, so "which function" is not a formality here — it is the whole reason this anchor is stable
# across the next nine callers.
if [ "$(grep -cF 'func ReadWhole(path string, max int64) ([]byte, error) {' "${f}")" != "1" ]; then
    echo "mutant g-stg-u-unbounded: ReadWhole is not where this mutant expects it — it has ROTTED against" >&2
    echo "  the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	if fi.Size() > max {' "${f}")" != "1" ]; then
    echo "mutant g-stg-u-unbounded: the pre-read comparison is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	if int64(len(body)) > fi.Size() {' "${f}")" != "1" ]; then
    echo "mutant g-stg-u-unbounded: the post-read comparison is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# HALF ONE — the decision is no longer taken before the read. The whole `if fi.Size() > max { … }` block goes.
# NOTE for whoever edits this next: \Q…\E cannot be used for a multi-line anchor. Inside it a `\n` is quoted
# to a literal backslash-n and the pattern silently matches nothing — measured on this mutant's predecessor,
# and the runner caught it as FAILED TO APPLY, which is the behaviour that stops a rotted mutant being silent.
perl -0pi -e 's#\tif fi\.Size\(\) > max \{\n.*?\n\t\}\n#\t// MUTANT g-stg-u-unbounded: the same comparison is made below, once, on what was actually read\n#s' "${f}"
# HALF TWO — ...it is taken afterwards instead, against `max`, so the parameter is still consulted and the
# refusal still names the bound. This is what keeps the mutation HONEST-LOOKING, which is the point of it.
perl -0pi -e 's#\Q	if int64(len(body)) > fi.Size() {\E#\tif int64(len(body)) > max { // MUTANT g-stg-u-unbounded#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# This file's PROSE argues for the pre-read bound at length (the four numbered decisions in the doc comment)
# and none of it is a mechanism. Grepping for any of it would be this project's own recorded defect — a
# self-check fooled by a comment (docs/04 #5) — so every check below reads executable text only.
if [ "$(grep -cF 'MUTANT g-stg-u-unbounded' "${f}")" != "2" ]; then
    echo "mutant g-stg-u-unbounded: both edits must land; marker count is not 2" >&2
    exit 1
fi
if grep -qF 'if fi.Size() > max {' "${f}"; then
    echo "mutant g-stg-u-unbounded: the pre-read comparison survives — half one did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'if int64(len(body)) > max {' "${f}")" != "1" ]; then
    echo "mutant g-stg-u-unbounded: the post-read comparison was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE READ MUST STILL BE THE SAME READ. This mutant's claim is about WHEN the bound is applied, not about
#    the reader. Removing the LimitReader would be g-stg-t's mutant (obligation 16) under another name, and
#    the RED would then be shared out between two findings.
if ! grep -qF 'body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${f}"; then
    echo "mutant g-stg-u-unbounded: over-applied — the LimitReader was disturbed; that is obligation 16" >&2
    exit 1
fi
#  - the NON-REGULAR refusal must survive: it is part of obligation 12 (no size bound binds a FIFO) and it is
#    G-STG-k's subject on the destruction side. A mutant that removed it would red elsewhere.
if ! grep -qF 'if !fi.Mode().IsRegular() {' "${o}"; then
    echo "mutant g-stg-u-unbounded: over-applied — the non-regular refusal was disturbed" >&2
    exit 1
fi
#  - and the artefact must still be SIZED on the descriptor, or the mutation would be "it is never stat'd",
#    which is a louder and different defect.
if ! grep -qF 'fi, serr := f.Stat()' "${o}"; then
    echo "mutant g-stg-u-unbounded: over-applied — the descriptor stat was disturbed" >&2
    exit 1
fi
#  - THE DEFERRED RECOVER MUST SURVIVE, and this is the whole point of the mutant: it deletes ONE half. If
#    the recover went too, this would red G-STG-r and certify nothing about obligation 12 on its own.
if ! grep -qF 'if r := recover(); r != nil {' services/knowledge/sealed_open.go; then
    echo "mutant g-stg-u-unbounded: over-applied — the deferred recover was disturbed; this mutant must" >&2
    echo "  delete exactly one half of the fix" >&2
    exit 1
fi
#  - WHAT THE BOUND IS stays where it is. This mutant deletes the ENFORCEMENT; gutting readBound instead
#    would be g-stg-s's mutant, and the two must not be able to stand in for one another.
if ! git diff --quiet HEAD -- services/knowledge/; then
    echo "mutant g-stg-u-unbounded: over-applied — services/knowledge was modified; this mutant perturbs" >&2
    echo "  the one home and nothing else" >&2
    exit 1
fi

# GUARD THE DIFF: the eight-line pre-read block out plus the post-read comparison, two lines in.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "9" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-u-unbounded: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation moves the comparison from before the read to after it:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./core/artefact/ ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-u-unbounded: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-u-unbounded applied: the artefact is sized, read, and only then asked about"
