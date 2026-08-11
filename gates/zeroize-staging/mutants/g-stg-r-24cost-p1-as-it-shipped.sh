#!/usr/bin/env sh
# MUTANT for G-STG-r (THE REOPEN'S READ IS BOUNDED BY THE BOX, NOT BY WHAT THE ARTEFACT CLAIMS — obligations
# 12/13/14, CONTRACT.md §13, OPEN-FINDINGS 24COST-P1). THE DEFECT EXACTLY AS IT SHIPPED: the read is
# `os.ReadFile` on an operator-supplied path, and the deferred shred does not recover.
#
# THE DEFECT: `os.ReadFile` sizes its buffer from the artefact's APPARENT size, so a staging corpus of 1 PiB
# apparent / 8 KiB allocated takes ReopenCorpus out through an EIGHTH exit its contract does not enumerate —
# `makeslice: cap out of range`. The deferred shred still runs on that exit, `ShredCorpusFile` refuses
# CORRECTLY (24STAGE-P5's overwriteInfeasible, working as designed), builds "the promoted plaintext corpus
# SURVIVED its shred", assigns it to the NAMED RETURN — and the unwinding panic throws that value away.
# MEASURED (prover pass 43, HEAD aeffbac0) over real HTTP: the operator gets `EOF`, the canary is readable at
# the staging path, and GET /v1/status still answers {"alive":true}.
#
# BOTH HALVES AT ONCE, and that is the finding of this acceptance rather than laziness. THE BUILDER MEASURED
# IT FIRST (REPORT-24COST-P1-24CITE-P1-builder.md §3) and this reviewer re-measured it: with the bound
# present and the recover deleted G-STG-r is GREEN, and with the recover present and the bound deleted
# G-STG-r is GREEN — because the defer then catches the panic, `err` names the staging path and the canary
# is readable, which satisfies every arm. So this is the ONE mutation that reds G-STG-r, and it reds it for
# both halves at once. THE SEPARATION IS G-STG-u's, added at this acceptance on the ALLOCATION axis, and its
# own mutant deletes exactly one half (g-stg-u-the-bound-is-decided-after-the-read.sh). The residual is
# recorded rather than papered over: obligation 13's recover has NO gate that reds on its deletion alone,
# because once the bound lands there is no reachable panic left for a fixture to drive it with
# (REVIEW-24COST-P1-24CITE-P1-accept.md §4).
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is `sealed_open.go:100` as it stood for the whole 24STAGE saga —
# `corpus, err := os.ReadFile(plaintextCorpusPath)` under a `#nosec G304` comment reading "provision staging
# path, operator-scoped" — with the defer written the way the other six refusals taught, i.e. as a shred and
# nothing else. Neither half looks like a removal; together they are the code that shipped.
#
# EFFECT: ReopenCorpus PANICS over the 1 PiB fixture and the panic escapes the gate's recover-wrapper ->
# G-STG-r RED on arm 1. G-STG-s stays green (an ordinary corpus never enters this regime).
set -eu

f="services/knowledge/sealed_open.go"
[ -f "${f}" ] || { echo "mutant g-stg-r-as-shipped: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'corpus, err := readStagedCorpus(plaintextCorpusPath, filepath.Dir(oldWork))' "${f}")" != "1" ]; then
    echo "mutant g-stg-r-as-shipped: the bounded read is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
# ANCHORED ON THE SITE, NOT ON A COUNT OF THE IDIOM — RE-AUTHORED 2026-07-30 at the acceptance of
# `24COST-P2`. ROT CLASS: **COUNT COLLISION**, and it is the reviewer's, diagnosed by the builder as a new
# class (H-r10-1). This check used to be `grep -cF 'if r := recover(); r != nil {' == 1`. The ledger's rule
# *"a line with a TWIN makes an ABSENCE guard unsatisfiable -> COUNT, or anchor on the BRANCH"* is what put
# the count here, and BR-4 then legitimately added a SECOND deferred recover to this very file — the
# teardown beside this shred. **A COUNT OF A PRODUCT IDIOM IS AN ASSERTION THAT THE IDIOM WILL NEVER BE
# USED TWICE**, and *give the class one home* and *ask the same question one component up* are both
# instructions to use it twice. The repair is the one `g-l33e` got: a distinctive line INSIDE the branch
# being perturbed, which no second use of the idiom can collide with.
if [ "$(grep -cF 'unwound := fmt.Errorf("knowledge: reopen: the reopen of %q did not return' "${f}")" != "1" ]; then
    echo "mutant g-stg-r-as-shipped: ReopenCorpus's deferred recover is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# HALF ONE — the read is not bounded.
perl -0pi -e 's#\Q	corpus, err := readStagedCorpus(plaintextCorpusPath, filepath.Dir(oldWork))\E#\tcorpus, err := os.ReadFile(plaintextCorpusPath) // MUTANT g-stg-r-as-shipped: G304 waived, provision staging path, operator-scoped#' "${f}"
# HALF TWO — the unwinding exit discards what the destruction found.
#
# ⭐ RE-ANCHORED 2026-08-11 (REVIEW-r84). ROT CLASS: **A REGEX WHOSE TERMINATOR WAS A NEIGHBOURING
# STATEMENT**, and it is the reviewer's. This substitution used to end `...\n\t\t}\n\t\tserr :=
# ShredCorpusFile` — it deleted the recover block by matching *up to the statement that follows it*. The
# 24SPILL-P47 fix (`43c5e069`) then placed the engine-words seam AND its eighteen-line comment into exactly
# that gap, so the pattern stopped matching, half two silently did not land, and the post-check below caught
# it only as `marker count is not 2`. Nothing was wrong with the product: a legitimate insertion BETWEEN two
# statements rotted a mutant anchored ACROSS them.
# ⭐ THE LAW, WHICH IS THE SAME ONE THIS FILE ALREADY RECORDS ONE PARAGRAPH UP, ASKED OF SPAN INSTEAD OF
# COUNT: **AN ANCHOR THAT REACHES OUTSIDE THE CODE IT PERTURBS IS AN ASSERTION THAT NOTHING WILL EVER BE
# ADDED BESIDE IT**, and *the enumeration is short by whichever exit is added next* is a promise that things
# WILL be added beside it. The repair is the same one the count got: anchor INSIDE the branch being
# perturbed, at BOTH ends. The start is the recover and its own distinctive first statement (asserted unique
# by the pre-check above, so it cannot collide with BR-4's defer); the end is this branch's own closing
# `err = unwound` tail, which BR-4's defer does not have because it re-panics instead of assigning.
# ⚠️ WHAT IS DELIBERATELY *NOT* DELETED: the seam line `err = withheldEngineWords(roleMission, err)` now
# living in that gap. This mutant restores 24COST-P1 as it shipped and nothing else; taking the seam with it
# would red gates/engine-words-seam too and the RED would be ambiguous between two findings.
perl -0pi -e 's#\t\tif r := recover\(\); r != nil \{\n\t\t\tunwound := fmt\.Errorf\("knowledge: reopen: the reopen of.*?\n\t\t\t\terr = unwound\n\t\t\t\}\n\t\t\}\n#\t\t// MUTANT g-stg-r-as-shipped: the defer shreds and does not recover\n#s' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# The file's PROSE mentions `recover()` three times (lines 76 and the defer's own commentary) and mentions
# the bound by name. Neither is a mechanism, and grepping for either would be this project's own recorded
# defect — a self-check fooled by a comment (docs/04 #5).
if [ "$(grep -cF 'MUTANT g-stg-r-as-shipped' "${f}")" != "2" ]; then
    echo "mutant g-stg-r-as-shipped: both halves must land; marker count is not 2" >&2
    exit 1
fi
if grep -qF 'readStagedCorpus(' "${f}"; then
    echo "mutant g-stg-r-as-shipped: the reopen still calls the bounded read — half one did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'corpus, err := os.ReadFile(plaintextCorpusPath)' "${f}")" != "1" ]; then
    echo "mutant g-stg-r-as-shipped: the unbounded read was not installed exactly once" >&2
    exit 1
fi
# The DELETION post-check, asked of THIS BRANCH ONLY, for the same reason the pre-check is: BR-4's defer in
# OpenSealed is a second `if r := recover(); r != nil {` in this file and it must survive untouched.
if grep -qF 'unwound := fmt.Errorf("knowledge: reopen: the reopen of' "${f}"; then
    echo "mutant g-stg-r-as-shipped: ReopenCorpus's defer still recovers — half two did not land" >&2
    exit 1
fi
if ! grep -qF 'panic(r) // the panic is NOT swallowed' "${f}"; then
    echo "mutant g-stg-r-as-shipped: over-applied — BR-4's teardown defer (G-BR-c) was disturbed; this" >&2
    echo "  mutant deletes ReopenCorpus's recover and nothing else's" >&2
    exit 1
fi
# ⭐ AND THE ENGINE-WORDS SEAM MUST SURVIVE, MECHANICALLY (added 2026-08-11 with the re-anchoring above). It
# sits in the gap this mutation used to reach across, so "I did not take it with me" is a claim that has to be
# checked rather than asserted in a comment — docs/04 #5, in the file that records that law. If it went too,
# gates/engine-words-seam would red alongside and this mutant's RED would name two findings at once.
if ! grep -qF 'err = withheldEngineWords(roleMission, err)' "${f}"; then
    echo "mutant g-stg-r-as-shipped: over-applied — ReopenCorpus's engine-words seam (24SPILL-P47) was" >&2
    echo "  deleted along with the recover. This mutant restores 24COST-P1 as it shipped and touches" >&2
    echo "  nothing else." >&2
    exit 1
fi

# Over-application, in both directions.
#  - THE SHRED-ON-EVERY-EXIT DEFER MUST SURVIVE. It is obligation 3 (24STAGE-P1) and four other gates stand
#    on it; a mutant that removed the whole defer would red them and name none of this.
if ! grep -qF 'serr := ShredCorpusFile(plaintextCorpusPath)' "${f}"; then
    echo "mutant g-stg-r-as-shipped: over-applied — the deferred shred was disturbed" >&2
    exit 1
fi
if ! grep -qF 'SURVIVED its shred' "${f}"; then
    echo "mutant g-stg-r-as-shipped: over-applied — the survivor report was disturbed" >&2
    exit 1
fi
#  - the BOUND ITSELF must still exist in the tree, untouched. What this mutant deletes is the CALL, which is
#    how the defect shipped; gutting readInfeasible instead would red G-STG-u for a different reason and
#    would leave this mutant claiming a property it did not test.
# (RE-ANCHORED 2026-07-30: `readInfeasible` no longer exists. BR-3 split it — WHAT THE BOUND IS stayed in
#  staged_read.go as `readBound`, the ENFORCEMENT moved to core/artefact.ReadWhole, the one home over ten
#  sites. Both halves must stand, and this mutant must touch neither: what it deletes is the CALL.)
if ! grep -qF 'func readBound(path, corpusDir string) (int64, error) {' services/knowledge/staged_read.go; then
    echo "mutant g-stg-r-as-shipped: over-applied — readBound was disturbed" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- services/knowledge/staged_read.go core/artefact/; then
    echo "mutant g-stg-r-as-shipped: over-applied — the bound's own source was modified; this mutant" >&2
    echo "  deletes the CALL, at the call site, and leaves the mechanism whole" >&2
    exit 1
fi
#  - the empty-corpus refusal must survive, or G-REOPEN-f reds instead.
if ! grep -qF 'refusing to reopen onto nothing' "${f}"; then
    echo "mutant g-stg-r-as-shipped: over-applied — the empty-corpus refusal was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: eleven lines out (one call site + the ten-line recover block), two in.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "11" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-r-as-shipped: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation restores the unbounded read and drops the ten-line recover block:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-r-as-shipped: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-r-as-shipped applied: the reopen reads whatever size the artefact claims, and unwinds"
