#!/usr/bin/env sh
# MUTANT for G-BR-d (ANTI-VACUITY: A GENUINE LOADOUT MUST STILL LOAD AND A GENUINE DEK BLOB MUST STILL BE
# INSPECTED — gates/bounded-read/CONTRACT.md §2, and §3's note that on sites 1, 5 and 6 this is BOOT).
#
# THE DEFECT: one character in the overshoot detector. `int64(len(body)) > fi.Size()` becomes
# `>= fi.Size()`, and every COMPLETE artefact is refused as though it had grown during the read — because a
# complete read of an artefact of size N returns exactly N bytes, which is the one value the correct
# comparison must admit and this one rejects.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, AND WHY THIS PARTICULAR ONE. An off-by-one in a boundary comparison is
# the most ordinary bug there is, and this comparison is unusually easy to get backwards because the read
# ABOVE it is deliberately `fi.Size()+1`: the `+1` is there so that overshoot is DETECTABLE, and the natural
# misreading of "I allowed one extra byte" is "so anything reaching the size is already too much". The two
# lines argue for each other. Nothing else in the function would catch it, and the refusal it produces is
# fluent, specific and completely wrong — it tells the operator something is writing to the path the
# appliance was pointed at while the appliance is reading it, over an artefact nobody has touched.
#
# WHAT IT COSTS, and it is the reason G-BR-d exists rather than being assumed: this refuses EVERY artefact
# in the class at once. Sites 1, 5 and 6 are the sealed store, the operator pubkey and the mission key —
# reads the daemon does to come up at all — so this does not degrade the appliance, IT STOPS IT BOOTING,
# with a legible refusal naming an artefact the operator will find intact when they go and look. That is
# `24STAGE-P4`'s refusal-used-as-an-excuse arriving on the read side, and `docs/01` §7's over-refusal.
#
# WHY THE FINDING-GATES CANNOT SEE IT, WHICH IS THE POINT OF AN ANTI-VACUITY ARM: G-BR-a, G-BR-b and G-BR-c
# all drive a size-TAMPERED artefact and all assert that it is REFUSED. A bound that refuses everything
# satisfies every one of them, and it satisfies them for the wrong reason. **A RULE THAT REJECTS EVERYTHING
# PASSES "REJECTS A SIZE-TAMPERED ARTEFACT."** Only the control can tell a bound from a wall.
#
# IT IS ALSO THE ONE MUTANT IN THIS UNIT THAT PERTURBS THE ONE HOME, and that is deliberate: BR-3's whole
# claim is that ten sites inherit one answer, so a wrong answer there is wrong at ten sites. The other three
# mutants un-plumb a CALLER precisely because the class is what this unit is about; this one asks the
# complementary question, and the two together are what make BR-3 mean something.
#
# EFFECT: `LoadManifest` refuses a genuine 230-byte loadout and `dekblob.Inspect` refuses a genuine wrapped
# DEK -> G-BR-d RED on both subtests. G-BR-a/b/c stay GREEN, every one of them, over a product that can no
# longer read anything at all.
set -eu

f="core/artefact/read.go"
[ -f "${f}" ] || { echo "mutant g-br-d-refuses-everything: ${f} missing" >&2; exit 1; }

# RE-ANCHORED 2026-07-30 at 24COST-P7's acceptance, and the diagnosis matters more than the repair. This
# mutant's SUBJECT — the overshoot detector's comparison — did not move an inch: it is decision 4, one of the
# two ReadWhole kept. What moved is one OVER-APPLICATION check. BR-7 took the entry-type refusal out of
# read.go and into open.go, so a grep for it in read.go failed and the runner reported ROTTED over a mutation
# that still applies perfectly. **That is the coverage check working, not misfiring** — the alternative is a
# guard that silently stops guarding, which is how a mutant becomes theatre.
o="core/artefact/open.go"
[ -f "${o}" ] || { echo "mutant g-br-d-refuses-everything: ${o} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the exact comparison being perturbed.
if [ "$(grep -cF 'func ReadWhole(path string, max int64) ([]byte, error) {' "${f}")" != "1" ]; then
    echo "mutant g-br-d-refuses-everything: ReadWhole is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	if int64(len(body)) > fi.Size() {' "${f}")" != "1" ]; then
    echo "mutant g-br-d-refuses-everything: the overshoot detector is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's|\Q	if int64(len(body)) > fi.Size() {\E|\tif int64(len(body)) >= fi.Size() { // MUTANT g-br-d-refuses-everything|' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-br-d-refuses-everything' "${f}" || { echo "mutant g-br-d-refuses-everything: marker absent" >&2; exit 1; }
if grep -qF 'if int64(len(body)) > fi.Size() {' "${f}"; then
    echo "mutant g-br-d-refuses-everything: the comparison is unchanged — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'if int64(len(body)) >= fi.Size() {' "${f}")" != "1" ]; then
    echo "mutant g-br-d-refuses-everything: the off-by-one was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE `+1` MUST SURVIVE. It is what makes the comparison reachable at all, and removing it would turn
#    this into a SILENT TRUNCATION — a different defect, in the opposite direction, that no gate in this
#    unit observes (recorded as a hole at this acceptance rather than smuggled in under this mutant's name).
if ! grep -qF 'body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${f}"; then
    echo "mutant g-br-d-refuses-everything: over-applied — the LimitReader or its +1 was disturbed" >&2
    exit 1
fi
#  - THE PRE-READ BOUND MUST SURVIVE, or G-BR-a/b/c would red alongside G-BR-d and this mutant would stop
#    being a statement about over-refusal. The whole claim here is that the finding-gates stay GREEN.
if ! grep -qF 'if fi.Size() > max {' "${f}"; then
    echo "mutant g-br-d-refuses-everything: over-applied — the pre-read bound (BR-1) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if !fi.Mode().IsRegular() {' "${o}"; then
    echo "mutant g-br-d-refuses-everything: over-applied — the non-regular refusal was disturbed" >&2
    exit 1
fi
#  - and ControlFileMax is untouched: a mutant that shrank the constant would be a DIFFERENT over-refusal,
#    one that spares small artefacts, and it could not red both of G-BR-d's subtests.
if ! grep -qxF 'const ControlFileMax = 1 << 20' "${f}"; then
    echo "mutant g-br-d-refuses-everything: over-applied — ControlFileMax was disturbed" >&2
    exit 1
fi
#  - no caller is touched: this mutant is about the one home's ANSWER, not about who asks it.
if ! git diff --quiet HEAD -- services/ cmd/ core/dekblob/ core/capability/; then
    echo "mutant g-br-d-refuses-everything: over-applied — a call site was modified" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-br-d-refuses-everything: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation changes exactly the overshoot detector's comparison:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./core/artefact/ 2>&1); then
    echo "mutant g-br-d-refuses-everything: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-d-refuses-everything applied: every complete artefact is refused as having grown"
