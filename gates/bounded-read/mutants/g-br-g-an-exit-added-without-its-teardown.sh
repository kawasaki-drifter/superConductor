#!/usr/bin/env sh
# MUTANT for G-BR-g (BR-6 — WHATEVER EXIT A REFUSAL TAKES, THE SCRATCH IS DETACHED ON THE WAY OUT;
# gates/bounded-read/CONTRACT.md §4, OPEN-FINDINGS 24COST-P4 and 24ZERO-P3 fix property 3).
#
# THE DEFECT: one of `OpenSealed`'s four return-based refusals is written WITHOUT its copy of
# `detachOnFailure()`. The RAM scratch is mounted BEFORE the ciphertext is read, so an exit that forgets the
# teardown leaves an `sc-*` volume mounted that nobody now holds a handle to — on a box whose operator has no
# terminal to find it with (`docs/00` §5).
#
# THE EXIT CHOSEN IS THE ONE THIS ROUND MADE REACHABLE, and that is the whole argument for the mutant. Before
# BR-5 landed, a sealed store that was a FIFO did not reach this refusal at all: `ReadWhole`'s open never
# returned, so `OpenSealedDB` never returned, so this branch was dead over that input and only a
# size-tampered store could drive it. **BR-5 turned a hang into a refusal, and a refusal is an EXIT** — which
# is exactly the shape `24COST-P1`'s law describes (*a destruction enumerated per-exit is short by whichever
# exit is added next*) and exactly what `OpenSealed`'s own BR-4 comment says it is guarding against, two
# paragraphs above the line this mutant edits.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: the teardown here is FOUR HAND-WRITTEN COPIES, one per exit, each added
# as that exit was built — the source says so in those words. A fifth exit, or a fourth one edited during a
# refactor, drops its copy silently: `errors.Join(err, derr)` with a nil `derr` reads identically to one with
# a successful detach, the function still returns a legible refusal naming the real problem, and every test
# that asserts on the ERROR passes. Nothing about the diff looks like a leak. That is not a hypothesis about
# this codebase — it is the defect `24ZERO-P3` already found here once, and BR-4's defer exists because the
# same enumeration was short by the PANIC exit.
#
# WHY THE `defer` DOES NOT COVER IT, which is the question a reader will ask: BR-4's defer fires only inside
# `if r := recover(); r != nil`. A refusal that RETURNS does not panic, so the defer's body never runs. The
# two obligations are genuinely separate — but the two GATES are not, and that is measured rather than
# assumed.
#
# [CORRECTED 2026-07-30, MEASURED. This header first claimed *"`G-BR-c` drives the panic exit and stays GREEN
# under this mutation, because the defer it is about is untouched."* **That is false: `G-BR-c` goes RED too.**
# The reason is the asymmetry `gates/bounded-read/CONTRACT.md` §3 already records from the other side —
# **with BR-1 in place there is no reachable panic left for a fixture to drive BR-4 with**, so `G-BR-c`'s 1 PiB
# fixture now takes the very RETURN exit this mutant strips, and its census observes the leak. `G-BR-c` does
# not assert *"the panic exit tore down"*; it asserts *"no `sc-*` volume is left mounted"*, and that assertion
# is honest about whichever exit the call actually took. The overlap is a property of the defect, not a gap in
# either gate — the same shape `g-br-c-the-unwinding-exit-leaks-the-scratch` records for its own containment
# of `g-br-b`'s mutation. What `G-BR-g` adds over `G-BR-c` is the axis: `G-BR-c` varies apparent SIZE and
# `G-BR-g` varies ENTRY TYPE, and only `G-BR-g` has a branch that can express *"the call never returned"*.
# Recorded here because a reasoned separation claim that nobody ran is exactly what this exam exists to
# refuse.]
#
# EFFECT: `OpenSealed` over a sealed path that is a FIFO refuses correctly, returns a legible error — and
# leaves `/Volumes/sc-gbrgprobe-*` mounted -> G-BR-g RED on its BR-6 branch ("the call RETURNED and still
# left %v mounted"). G-BR-c stays GREEN. The gate sweeps the volume afterwards; on the operator's box nothing
# would have.
set -eu

o="services/knowledge/sealed_open.go"
[ -f "${o}" ] || { echo "mutant g-br-g-exit-without-teardown: ${o} missing" >&2; exit 1; }

# Anchored on the SITE — the whole refusal block, matched as one unit. NOT a count of
# `derr := detachOnFailure()`: there are THREE of them and they are meant to be three, so a count would
# assert the enumeration never grows, which is the very thing this mutant exists to say cannot be asserted.
# ⭐ RE-AUTHORED 2026-08-11 (REVIEW-r84). ROT CLASS: **AN ANCHOR ON A NEIGHBOURING DECLARATION RATHER THAN ON
# THE MUTATED CODE.** This read
#     `func OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int) (*SealedStore, error) {`
# and `43c5e069` (the 24SPILL-P47 fix) changed the RETURN LIST to `(ss *SealedStore, err error)` — named
# returns, which is precisely what the engine-words seam's top-level defer needs in order to rewrite `err` on
# every exit. A legitimate, in-scope strengthening rotted this mutant, and nothing in four subsequent passes
# noticed (H-b85-2). ⭐ THE MUTATION DOES NOT TOUCH THE SIGNATURE — it edits one refusal block in the body —
# so pinning the return list made this mutant hostage to a line it has no opinion about. What it must assert
# is that there is exactly ONE `OpenSealed` and that its PARAMETERS (the frozen call contract, 19 call sites)
# are the ones this mutant reasons about. The load-bearing anchor was always the next check: the refusal
# block itself, byte-exact, unchanged below.
if [ "$(grep -cF 'func OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)' "${o}")" != "1" ]; then
    echo "mutant g-br-g-exit-without-teardown: OpenSealed is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if ! perl -0ne 'exit(index($_, "	sdb, err := OpenSealedDB(sealedPath, workPath, key)\n	if err != nil {\n		derr := detachOnFailure()\n		key.destroy()\n		return nil, errors.Join(fmt.Errorf(\"knowledge: open sealed db: %w\", err), derr)\n	}\n") >= 0 ? 0 : 1)' "${o}"; then
    echo "mutant g-br-g-exit-without-teardown: the sealed-store refusal is not the shape this mutant" >&2
    echo "  expects — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The exit keeps its refusal, its message, its key destruction and its errors.Join — and stops tearing the
# scratch down. `derr` becomes a nil error rather than being deleted, because deleting it would change the
# refusal's SHAPE and this defect's whole character is that the refusal looks exactly the same.
perl -0pi -e 's#\Q		derr := detachOnFailure()\E\n\Q		key.destroy()\E\n\Q		return nil, errors.Join(fmt.Errorf("knowledge: open sealed db: %w", err), derr)\E\n#\t\tvar derr error // MUTANT g-br-g-exit-without-teardown: this exit was written without its teardown copy\n\t\tkey.destroy()\n\t\treturn nil, errors.Join(fmt.Errorf("knowledge: open sealed db: %w", err), derr)\n#' "${o}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# The twelve-line BR-4 comment two paragraphs up — *"the property is 'whatever exit this function takes', and
# only a defer says that"* — and `detachOnFailure`'s own comment about its failure being JOINED rather than
# dropped BOTH SURVIVE, over a tree with an exit that joins nothing. docs/04 #5. Nothing below reads a comment.
grep -qF 'MUTANT g-br-g-exit-without-teardown' "${o}" || {
    echo "mutant g-br-g-exit-without-teardown: marker absent" >&2; exit 1; }
if grep -qF 'knowledge: open sealed db: %w", err), derr)' "${o}" &&
   perl -0ne 'exit(index($_, "		derr := detachOnFailure()\n		key.destroy()\n		return nil, errors.Join(fmt.Errorf(\"knowledge: open sealed db: %w\", err), derr)") >= 0 ? 0 : 1)' "${o}"; then
    echo "mutant g-br-g-exit-without-teardown: the sealed-store exit still tears the scratch down — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'var derr error // MUTANT g-br-g-exit-without-teardown' "${o}")" != "1" ]; then
    echo "mutant g-br-g-exit-without-teardown: the teardown-free exit was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE OTHER TWO RETURN-BASED TEARDOWNS MUST SURVIVE. They are 24ZERO-P3's own gates' subject; removing
#    them would red G-L23q and friends and make this RED ambiguous between findings.
if [ "$(grep -cF 'derr := detachOnFailure()' "${o}")" != "2" ]; then
    echo "mutant g-br-g-exit-without-teardown: over-applied — the other RETURN-joined teardowns were" >&2
    echo "  disturbed; this mutant drops exactly ONE exit's copy" >&2
    exit 1
fi
#  - BR-4's DEFER MUST SURVIVE. It is G-BR-c's subject, and the whole claim here is that a defer over the
#    PANIC exit does not cover a RETURN exit — if the defer went too, the two obligations would be
#    indistinguishable and G-BR-c would red alongside.
if ! grep -qF 'panic(r) // the panic is NOT swallowed' "${o}"; then
    echo "mutant g-br-g-exit-without-teardown: over-applied — BR-4's teardown defer (G-BR-c) was disturbed" >&2
    exit 1
fi
if ! grep -qF '_ = detachOnFailure()' "${o}"; then
    echo "mutant g-br-g-exit-without-teardown: over-applied — the unwinding exit's teardown was disturbed" >&2
    exit 1
fi
#  - THE TEARDOWN MECHANISM ITSELF MUST SURVIVE WHOLE, including its idempotence. The finding is about an
#    EXIT, never about the teardown.
if ! grep -qF 'detachOnFailure := func() error {' "${o}"; then
    echo "mutant g-br-g-exit-without-teardown: over-applied — the teardown itself was disturbed" >&2
    exit 1
fi
#  - THE REFUSAL MUST STILL HAPPEN AND STILL BE LEGIBLE, or the gate reds because the call never returned
#    (G-BR-e's finding) rather than because it leaked.
if ! grep -qF 'sdb, err := OpenSealedDB(sealedPath, workPath, key)' "${o}"; then
    echo "mutant g-br-g-exit-without-teardown: over-applied — the sealed-store open was disturbed" >&2
    exit 1
fi
if ! grep -qF 'knowledge: open sealed db: %w' "${o}"; then
    echo "mutant g-br-g-exit-without-teardown: over-applied — the refusal's message was disturbed" >&2
    exit 1
fi
#  - AND BR-5 MUST BE UNTOUCHED: this mutant depends on the refusal being REACHED over a fifo, which is
#    exactly what this round landed. If the one home were perturbed the call would hang and the RED would be
#    G-BR-e's.
if ! git diff --quiet HEAD -- core/artefact/; then
    echo "mutant g-br-g-exit-without-teardown: over-applied — the one home was modified" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${o}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-br-g-exit-without-teardown: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation drops exactly one exit's teardown call:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${o}" || true)" ]; then
    echo "mutant g-br-g-exit-without-teardown: the mutation touched files other than ${o}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-br-g-exit-without-teardown: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-g-exit-without-teardown applied: the sealed-store refusal returns with the scratch mounted"
