#!/usr/bin/env sh
# MUTANT for G-BR-f (THE ENTRY-TYPE REFUSAL EXISTS AT ALL — gates/bounded-read/CONTRACT.md §4, the CONTROL
# that makes G-BR-e's red attributable).
#
# THE DEFECT: the class's one home stops asking WHAT it opened. The size bound is fully present, the
# `LimitReader` is fully present, `O_NONBLOCK` is fully present — every arithmetic question about the artefact
# is asked and answered correctly, and the one question about the KIND of object is gone.
#
# WHY THAT IS NOT A SMALL DEFECT: **a size bound cannot bind a FIFO.** Its apparent size is 0, so
# `fi.Size() > max` passes; `io.LimitReader(f, fi.Size()+1)` then bounds the read at ONE BYTE of an object
# whose content is unbounded and whose end never arrives. The read of a whole artefact this process did not
# create becomes a wait for a byte that may never come — on the boot path, under launchd `KeepAlive`, with no
# crash and no log line. `open.go`'s own refusal says this in one sentence — *"a named pipe reports 0 bytes
# and delivers as many as it likes"* — and this mutant deletes the sentence's mechanism and keeps every
# paragraph that argues for it.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: the entry-type clause is the only one of the four decisions in this
# class that is not arithmetic, and it is therefore the only one that looks redundant beside a `LimitReader`
# that is visibly, provably bounding the read. Deleting it reads as a simplification. `kindName` is left in
# the package, uncalled, which is what that simplification actually looks like in a diff.
#
# WHAT THIS MUTANT IS FOR, AND IT IS THE HALF THE TRAP WOULD HAVE EATEN: G-BR-e's finding is that a defence
# PRESENT was never REACHED. That claim is only meaningful if the defence exists, and G-BR-f is the arm that
# establishes it — with a writer attached, the open completes and the refusal fires. This mutant is what
# proves G-BR-f is load-bearing rather than decorative: without it, "the product has no entry-type refusal at
# all" would be indistinguishable from "the refusal is present and unreached", and 24COST-P4 would be
# unattributable in exactly the direction its own row warns about.
#
# **THIS MUTANT FOUND A VACUOUS GATE ON ITS FIRST RUN, AND THE GATE WAS THE REVIEWER'S** (recorded in
# REVIEW-24STAGE-P9-24GUARD-P1-24COST-P4-accept.md). G-BR-f originally asserted `err != nil` and nothing else,
# and it STAYED GREEN under this mutation. The reason is a platform fact nobody had checked: **`O_NONBLOCK`
# survives the open and reaches the READ**, so `read(2)` on a non-blocking fifo whose peer has written
# nothing yet returns `EAGAIN` and `io.ReadAll` hands back *"resource temporarily unavailable"*. An error came
# back, so the assertion passed, with the refusal deleted outright.
#
# The first draft of this header predicted the RED would land on the gate's `!returned` branch — it reasoned
# that the read would HANG. **That was wrong, and it was wrong in the direction that matters**: the mutation
# was measured, the gate was green, and the gate was amended to assert the refusal's own claim (*"It was NOT
# read"*) as an EFFECT — a known payload in the pipe, every byte of which must survive the call. Recorded
# here rather than quietly corrected, because the lesson is the one this whole regime turns on: *measure the
# mutation, never reason it*.
#
# ------------------------------------------------------------------------------------------------------
# RE-AUTHORED 2026-07-30 at 24COST-P7's acceptance. The clause did not change by one character; its ADDRESS
# did. BR-7 moved the entry-type decision out of `ReadWhole` and into `openDecided` (`core/artefact/open.go`),
# so that a streaming Merkle hash over a 21 GB blob — which may never buffer, and so could never call
# `ReadWhole` — asks the same question. **The mutation therefore now reaches `verifyBlob` and both append
# logs as well as the whole-file reads.** This mutant is recorded against G-BR-f; the streaming arm's own
# narrow mutant, which leaves the whole-file path alone, is
# `g-br-i-o-nonblock-alone-is-not-a-decision.sh`.
#
# EFFECT: with the entry-type refusal gone, a FIFO WITH A WRITER ATTACHED is read as an artefact — the read
# reaches `io.ReadAll` and CONSUMES from the pipe -> G-BR-f RED on its consumed-bytes assertion.
#
# RE-EXPRESSED at the 24SEC-2 acceptance (2026-07-31), INTENT UNCHANGED. 24SEC-2's containment half
# made blobPath return (string, error), which forced the derivation out of argument position and broke
# the BR-7 one-home witness line this script is pinned to. The builder predicted 2 casualties in
# gates/STORE and measured 6 (these four are the tree-wide half it scoped out of the prediction, and it
# said so). Re-pointed at the anchor as it now stands; the CLAIM is untouched --- verifyBlob still
# reaches the one home, and this script still perturbs exactly that reach.
# RE-EXPRESSED at the 24SEC-3 acceptance (2026-07-31), INTENT UNCHANGED, and this one is an
# OVER-APPLICATION check rather than the mutation: 24SEC-3 gave verifyBlob's streaming open the
# no-follow bit (artefact.OpenRegular -> artefact.OpenRegularNoFollow), so the witness line this script
# asserts it did NOT disturb no longer existed and the mutant read as ROTTED. Re-pointed at the symbol
# as it now stands. The claim is unchanged and is if anything stronger: verifyBlob still reaches BR-7's
# one home, by a second ENTRY POINT into the same openDecided, and this script still asserts it was not
# perturbed. Predicted by the builder in TODO-24SEC-3-builder.md before the code, and measured.
set -eu

s="core/artefact/open.go"
r="core/artefact/read.go"
o="core/artefact/open_unix.go"
[ -f "${s}" ] || { echo "mutant g-br-f-no-entry-type: ${s} missing" >&2; exit 1; }
[ -f "${r}" ] || { echo "mutant g-br-f-no-entry-type: ${r} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the clause's own opening line, matched exactly.
if [ "$(grep -cF 'func openDecided(path string, flags int, perm os.FileMode, verb string) (*os.File, os.FileInfo, error) {' "${s}")" != "1" ]; then
    echo "mutant g-br-f-no-entry-type: openDecided is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	if !fi.Mode().IsRegular() {' "${s}")" != "1" ]; then
    echo "mutant g-br-f-no-entry-type: the entry-type clause is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if !fi.Mode().IsRegular() {\E\n.*?\Qpath, kindName(fi.Mode()), verb)\E\n\Q	}\E\n#\t// MUTANT g-br-f-no-entry-type: the caller\x27s bound covers the read, whatever this is.\n#s' "${s}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# `OpenRegular`'s doc comment states the precondition in full — *"DECIDES WHAT IT IS BEFORE ANY BYTE MOVES"*
# — and `ReadWhole`'s four numbered decisions still enumerate *"IT IS A REGULAR FILE"* with the measurement
# from the destruction side of the same artefact class, above a function that no longer asks. So does
# `open_unix.go`'s citation of BR-5. ALL SURVIVE. docs/04 #5. Nothing below reads a comment.
grep -qF 'MUTANT g-br-f-no-entry-type' "${s}" || {
    echo "mutant g-br-f-no-entry-type: marker absent" >&2; exit 1; }
if grep -qxF '	if !fi.Mode().IsRegular() {' "${s}"; then
    echo "mutant g-br-f-no-entry-type: the entry-type clause SURVIVES — the mutation did not land" >&2
    exit 1
fi
if grep -qF 'A named pipe reports 0 bytes and ' "${s}"; then
    echo "mutant g-br-f-no-entry-type: the entry-type refusal's text SURVIVES — the mutation did not land" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - BR-5's PRECONDITION MUST SURVIVE. If the open went back to blocking as well, this mutant would be
#    g-br-e's and the RED would be shared between two findings. The whole value of this pair is that the
#    two decisions — the open and the question asked of what it opened — are perturbable separately.
if ! grep -qF 'flags|entryTypeOpenFlags' "${s}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — BR-5's open precondition (g-br-e's subject) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qxF 'const entryTypeOpenFlags = syscall.O_NONBLOCK' "${o}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — BR-5's precondition constant was disturbed" >&2
    exit 1
fi
#  - THE SIZING AND THE ARITHMETIC MUST SURVIVE, all of it, wherever BR-7 left it. The claim is precisely
#    that they are ALL present and that they do not amount to a bound on an object that is not a file.
if ! grep -qF 'fi, serr := f.Stat()' "${s}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — the stat was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if fi.Size() > max {' "${r}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — BR-1's size bound (G-BR-a/b) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${r}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — 24COST-P3's LimitReader (G-BR-d) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'IT GREW AFTER IT WAS SIZED' "${r}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — the overshoot refusal was disturbed" >&2
    exit 1
fi
#  - AND THE STREAMING CALLER MUST STILL GO THROUGH THE ONE HOME. If `verifyBlob` were unplumbed as well,
#    this mutant would be g-br-h's and the class claim would be perturbed twice over.
if ! grep -qF 'f, _, err := artefact.OpenRegularNoFollow(path)' services/inference/ollama_store.go; then
    echo "mutant g-br-f-no-entry-type: over-applied — verifyBlob's use of the one home (BR-7) was disturbed" >&2
    exit 1
fi
#  - and the callers are untouched: this is about the one home, never about who calls it.
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant g-br-f-no-entry-type: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF BY ADDED LINES: the deleted block is one multi-line error MESSAGE, so pinning its line count
# pins prose a contract amendment may reword, and a guard pinned to a line a live row will change ACCUSES THE
# FIX (REPORT-24STAGE-P4-24SWEEP-P3-builder.md §4). The exact-string deletion checks above prove it landed.
added="$(git diff -U0 HEAD -- "${s}" | grep -c '^+[^+]' || true)"
if [ "${added}" != "1" ]; then
    echo "mutant g-br-f-no-entry-type: the mutation ADDED ${added} lines, not the single marker comment:" >&2
    git diff -U0 HEAD -- "${s}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-br-f-no-entry-type: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-f-no-entry-type applied: whatever the class opened is an artefact"
