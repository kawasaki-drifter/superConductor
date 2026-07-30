#!/usr/bin/env sh
# MUTANT for G-BR-f (THE ENTRY-TYPE REFUSAL EXISTS AT ALL — gates/bounded-read/CONTRACT.md §4, the CONTROL
# that makes G-BR-e's red attributable).
#
# THE DEFECT: `ReadWhole` stops asking WHAT it opened. The size bound is fully present, the `LimitReader` is
# fully present, `O_NONBLOCK` is fully present — every arithmetic question about the artefact is asked and
# answered correctly, and the one question about the KIND of object is gone.
#
# WHY THAT IS NOT A SMALL DEFECT: **a size bound cannot bind a FIFO.** Its apparent size is 0, so
# `fi.Size() > max` passes; `io.LimitReader(f, fi.Size()+1)` then bounds the read at ONE BYTE of an object
# whose content is unbounded and whose end never arrives. The read of a whole artefact this process did not
# create becomes a wait for a byte that may never come — on the boot path, under launchd `KeepAlive`, with no
# crash and no log line. `read.go`'s own longest paragraph says this in one sentence — *"a named pipe reports
# 0 bytes and delivers as many as it likes"* — and this mutant deletes the sentence's mechanism and keeps the
# sentence.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: the entry-type clause is the only one of the four decisions in this
# function that is not arithmetic, and it is therefore the only one that looks redundant beside a `LimitReader`
# that is visibly, provably bounding the read. Deleting it reads as a simplification. `kindName` is left in the
# file, uncalled, which is what that simplification actually looks like in a diff.
#
# WHAT THIS MUTANT IS FOR, AND IT IS THE HALF THE TRAP WOULD HAVE EATEN: G-BR-e's finding is that a defence
# PRESENT was never REACHED. That claim is only meaningful if the defence exists, and G-BR-f is the arm that
# establishes it — with a writer attached, the open completes and the refusal fires. This mutant is what
# proves G-BR-f is load-bearing rather than decorative: without it, "the product has no entry-type refusal at
# all" would be indistinguishable from "the refusal is present and unreached", and 24COST-P4 would be
# unattributable in exactly the direction its own row warns about.
#
# EFFECT: with the entry-type refusal gone, a FIFO WITH A WRITER ATTACHED is read as an artefact and the read
# does not come back -> G-BR-f RED. **THE RED LANDS ON G-BR-f's `!returned` BRANCH, NOT ITS `err == nil`
# BRANCH, AND THAT IS MEASURED RATHER THAN ASSUMED** — the fixture's writer opens the pipe and never writes,
# so with nothing left to refuse the object, `io.ReadAll` waits on a byte that never arrives. That branch's
# own text says the outcome is *"a different and larger finding than 24COST-P4"*, and it is: a product with no
# entry-type refusal hangs on a fifo whether or not anybody is holding the other end. Recorded here rather
# than left for a future reader to rediscover from a confusing message.
set -eu

s="core/artefact/read.go"
[ -f "${s}" ] || { echo "mutant g-br-f-no-entry-type: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the clause's own opening line, matched exactly.
if [ "$(grep -cF 'func ReadWhole(path string, max int64) ([]byte, error) {' "${s}")" != "1" ]; then
    echo "mutant g-br-f-no-entry-type: ReadWhole is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	if !fi.Mode().IsRegular() {' "${s}")" != "1" ]; then
    echo "mutant g-br-f-no-entry-type: the entry-type clause is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if !fi.Mode().IsRegular() {\E\n.*?\Qpath, kindName(fi.Mode()))\E\n\Q	}\E\n#\t// MUTANT g-br-f-no-entry-type: the LimitReader below bounds the read, whatever this is.\n#s' "${s}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# Decision 1 of `ReadWhole`'s four — *"IT IS A REGULAR FILE. A size bound cannot bind a FIFO"*, with the
# measurement from the destruction side of the same artefact class — SURVIVES INTACT above a function that no
# longer asks. So does the header's citation of BR-5. docs/04 #5. Nothing below reads a comment.
grep -qF 'MUTANT g-br-f-no-entry-type' "${s}" || {
    echo "mutant g-br-f-no-entry-type: marker absent" >&2; exit 1; }
if grep -qxF '	if !fi.Mode().IsRegular() {' "${s}"; then
    echo "mutant g-br-f-no-entry-type: the entry-type clause SURVIVES — the mutation did not land" >&2
    exit 1
fi
if grep -qF 'a named pipe reports 0 bytes and delivers as many as it ' "${s}"; then
    echo "mutant g-br-f-no-entry-type: the entry-type refusal's text SURVIVES — the mutation did not land" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - BR-5's PRECONDITION MUST SURVIVE. If the open went back to blocking as well, this mutant would be
#    g-br-e's and the RED would be shared between two findings. The whole value of this pair is that the
#    two decisions — the open and the question asked of what it opened — are perturbable separately.
if ! grep -qF 'os.O_RDONLY|readOpenFlags' "${s}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — BR-5's open precondition (g-br-e's subject) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qxF 'const readOpenFlags = syscall.O_NONBLOCK' core/artefact/open_unix.go; then
    echo "mutant g-br-f-no-entry-type: over-applied — BR-5's precondition constant was disturbed" >&2
    exit 1
fi
#  - THE SIZING AND THE ARITHMETIC MUST SURVIVE, all of it. The claim is precisely that they are ALL present
#    and that they do not amount to a bound on an object that is not a file.
if ! grep -qF 'fi, serr := f.Stat()' "${s}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — the stat was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if fi.Size() > max {' "${s}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — BR-1's size bound (G-BR-a/b) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${s}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — 24COST-P3's LimitReader (G-BR-d) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'IT GREW AFTER IT WAS SIZED' "${s}"; then
    echo "mutant g-br-f-no-entry-type: over-applied — the overshoot refusal was disturbed" >&2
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
echo "mutant g-br-f-no-entry-type applied: whatever the read opened is an artefact"
