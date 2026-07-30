#!/usr/bin/env sh
# MUTANT for G-BR-c (A NON-RETURN EXIT DOES NOT LEAK A MOUNTED VOLUME — BR-4,
# gates/bounded-read/CONTRACT.md §2/§3). THE DEFECT EXACTLY AS IT SHIPPED, BOTH HALVES.
#
# THE DEFECT: `OpenSealed` mounts the mission's RAM scratch BEFORE it reads the sealed ciphertext, and joins
# `detachOnFailure()` into every RETURN-based refusal — four of them, each written as a fail-closed path was
# added. THE PANIC JOINS NOTHING, because a named-return teardown is only reached if the function returns.
# MEASURED by the prover with a volume census around one call:
#
#	OpenSealedDB(sealed, work, key)   PANIC: runtime error: makeslice: cap out of range
#	volumes before: []
#	volumes after:  [/Volumes/sc-p44probe-f0e1fc74]      <- nobody holding a handle
#
# That is `24ZERO-P3` fix property 3 on the one exit its enumeration does not have, which is `24COST-P1`'s
# own lesson — *a destruction enumerated per-exit is short by whichever exit is added next* — one file over.
#
# WHY THIS MUTANT NECESSARILY CONTAINS `g-br-b`'s, AND WHY THAT IS THE HONEST SHAPE RATHER THAN SLACK IN THE
# EXAM. CONTRACT.md §3 states the asymmetry in advance and the builder measured both directions before
# trusting either green (REPORT-24COST-P2-24STAGE-P8-builder.md §8, probes D1 and D2):
#
#	BR-1 off at the sealed store, BR-4's defer left in   ->  G-BR-b RED, G-BR-c GREEN
#	...and BR-4's defer also removed                     ->  G-BR-c RED
#	                                                         "left 1 RAM scratch volume(s) mounted"
#
# **WITH BR-1 IN PLACE THERE IS NO REACHABLE PANIC LEFT FOR A FIXTURE TO DRIVE BR-4 WITH.** A mutant that
# could isolate BR-4 would be a second, unfixed instance of BR-1 — so the containment is a property of the
# defect, not a gap. The two gates stay separable in the direction that matters: `g-br-b`'s mutation reds
# G-BR-b ALONE, which is what proves BR-4 is doing work this mutant's first half does not.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: neither half looks like a removal. The read is an `os.ReadFile` under a
# `#nosec` annotation that reads as though the question had been asked, and the teardown is four correct
# copies joined into four returns — the shape every reviewer signs off, and the one that is short by
# whichever exit is added next.
#
# EFFECT: `OpenSealed` unwinds over the 1 PiB fixture with no teardown -> a `/Volumes/sc-gbrcprobe-*` RAM
# disk is left mounted that nobody holds a handle to -> G-BR-c RED. (The gate sweeps it afterwards; on the
# operator's box nothing would have.)
set -eu

f="services/knowledge/seal_db.go"
o="services/knowledge/sealed_open.go"
[ -f "${f}" ] || { echo "mutant g-br-c-leaks-scratch: ${f} missing" >&2; exit 1; }
[ -f "${o}" ] || { echo "mutant g-br-c-leaks-scratch: ${o} missing" >&2; exit 1; }

# --- ANCHORS, all on SITES: an enclosing function or a line unique to the branch being perturbed --------
if [ "$(grep -cF 'func OpenSealedDB(sealedPath, workPath string, key *MissionKey) (*SealedDB, error) {' "${f}")" != "1" ]; then
    echo "mutant g-br-c-leaks-scratch: OpenSealedDB is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	ct, err := artefact.ReadWhole(sealedPath, bound)' "${f}")" != "1" ]; then
    echo "mutant g-br-c-leaks-scratch: the bounded read is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	bound, ok := availableBytes(filepath.Dir(workPath))' "${f}")" != "1" ]; then
    echo "mutant g-br-c-leaks-scratch: the bound's own query is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cxF '	"superconductor/core/artefact"' "${f}")" != "1" ]; then
    echo "mutant g-br-c-leaks-scratch: the artefact import is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
# NOT a count of `if r := recover(); r != nil {`, which occurs TWICE in this file — ReopenCorpus's shred
# defer is the other, and it is G-STG-r's subject. That count is exactly what rotted two of this round's
# mutants (H-r10-1, the COUNT COLLISION class): a count of a product idiom asserts the idiom will never be
# used twice, and BR-4 is the fix that used it twice. The anchor is the one line unique to THIS defer.
if [ "$(grep -cF '			panic(r) // the panic is NOT swallowed' "${o}")" != "1" ]; then
    echo "mutant g-br-c-leaks-scratch: BR-4's teardown defer is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# --- HALF ONE — the read is not bounded (this is g-br-b's mutation, and §3 says it must be here) --------
perl -0pi -e 's|\Q	bound, ok := availableBytes(filepath.Dir(workPath))\E|\t_, ok := availableBytes(filepath.Dir(workPath)) // MUTANT g-br-c-leaks-scratch|' "${f}"
perl -0pi -e 's|\Q	ct, err := artefact.ReadWhole(sealedPath, bound)\E|\tct, err := os.ReadFile(sealedPath) // MUTANT g-br-c-leaks-scratch: loadout-configured path|' "${f}"
perl -0pi -e 's|\Q	"superconductor/core/artefact"\E\n||' "${f}"

# --- HALF TWO — the unwinding exit tears nothing down --------------------------------------------------
# The four RETURN-joined copies of detachOnFailure() are LEFT IN PLACE, which is the point: this is the
# enumeration as it stood, correct on every exit it has and short by the one it does not.
perl -0pi -e 's|\tdefer func\(\) \{\n\t\tif r := recover\(\); r != nil \{\n\t\t\t_ = detachOnFailure\(\)\n.*?\n\t\t\}\n\t\}\(\)\n|\t// MUTANT g-br-c-leaks-scratch: the four returns above each tear the scratch down\n|s' "${o}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# BOTH FILES KEEP THEIR PROSE. OpenSealedDB still says THE CIPHERTEXT READ IS BOUNDED and OpenSealed still
# carries the paragraph explaining why the teardown is a defer and not a fifth copy — over a tree that has
# neither. That is docs/04 #5, so nothing below reads a comment.
if [ "$(grep -cF 'MUTANT g-br-c-leaks-scratch' "${f}")" != "2" ]; then
    echo "mutant g-br-c-leaks-scratch: both reads-half edits must land; marker count in ${f} is not 2" >&2
    exit 1
fi
if [ "$(grep -cF 'MUTANT g-br-c-leaks-scratch' "${o}")" != "1" ]; then
    echo "mutant g-br-c-leaks-scratch: the teardown half did not land; marker absent in ${o}" >&2
    exit 1
fi
if grep -qF 'artefact.ReadWhole(' "${f}"; then
    echo "mutant g-br-c-leaks-scratch: the sealed store is still read through the one home" >&2
    exit 1
fi
if grep -qF 'panic(r) // the panic is NOT swallowed' "${o}"; then
    echo "mutant g-br-c-leaks-scratch: BR-4's teardown defer SURVIVES — half two did not land" >&2
    exit 1
fi
if grep -qF '_ = detachOnFailure()' "${o}"; then
    echo "mutant g-br-c-leaks-scratch: the unwinding exit still tears the scratch down" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE FOUR RETURN-BASED TEARDOWNS MUST SURVIVE. They are 24ZERO-P3's own gates' subject; removing them
#    would red G-L23q and friends and would make this RED ambiguous between two findings.
if [ "$(grep -cF 'derr := detachOnFailure()' "${o}")" != "3" ]; then
    echo "mutant g-br-c-leaks-scratch: over-applied — the RETURN-joined teardowns were disturbed" >&2
    exit 1
fi
if ! grep -qF 'detachOnFailure := func() error {' "${o}"; then
    echo "mutant g-br-c-leaks-scratch: over-applied — the teardown itself was disturbed; what this mutant" >&2
    echo "  deletes is the DEFER that covers the non-return exit" >&2
    exit 1
fi
#  - REOPENCORPUS'S OWN RECOVER MUST SURVIVE. It is the second use of the idiom in this file, it is
#    G-STG-r's subject, and it is the reason this mutant anchors on `panic(r)` rather than on a count.
if ! grep -qF 'unwound := fmt.Errorf("knowledge: reopen: the reopen of' "${o}"; then
    echo "mutant g-br-c-leaks-scratch: over-applied — ReopenCorpus's recover (G-STG-r) was disturbed" >&2
    exit 1
fi
#  - THE ONE HOME MUST BE UNTOUCHED: the finding is about a site and an exit, never about the mechanism.
if ! git diff --quiet HEAD -- core/artefact/; then
    echo "mutant g-br-c-leaks-scratch: over-applied — the one home was modified" >&2
    exit 1
fi
#  - and the statfs must still be taken, so the RED cannot be read as "the free space is never consulted".
if ! grep -qF 'availableBytes(filepath.Dir(workPath))' "${f}"; then
    echo "mutant g-br-c-leaks-scratch: over-applied — the volume query was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: three out / two in in seal_db.go, seven out / one in in sealed_open.go, two files.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "3" ] || [ "${added}" != "2" ]; then
    echo "mutant g-br-c-leaks-scratch: the diff against HEAD in ${f} is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${o}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "7" ] || [ "${added}" != "1" ]; then
    echo "mutant g-br-c-leaks-scratch: the diff against HEAD in ${o} is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation deletes exactly BR-4's teardown defer:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-br-c-leaks-scratch: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-c-leaks-scratch applied: the read is unbounded again and the unwind tears nothing down"
