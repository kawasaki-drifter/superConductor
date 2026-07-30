#!/usr/bin/env sh
# MUTANT for G-STG-t (THE BYTES THE READ CONSUMES ARE BOUNDED, NOT MERELY THE NUMBER THE BOUND WAS DECIDED
# FROM — obligation 16, gates/zeroize-staging/CONTRACT.md §15, OPEN-FINDINGS 24COST-P3).
#
# THE MUTATION IS ONE WRAPPER: `io.ReadAll(io.LimitReader(f, fi.Size()+1))` becomes `io.ReadAll(f)`, and
# EVERYTHING ELSE IS LEFT STANDING — the pre-read bound, the entry-type refusal, and the after-the-fact
# `int64(len(body)) > fi.Size()` growth check with its full operator-facing wording.
#
# WHY THAT PARTICULAR RESIDUE IS THE POINT OF THIS MUTANT. The surviving check REPORTS the violation
# perfectly. It names the artefact, names the size it was admitted at, and says IT GREW AFTER IT WAS SIZED,
# so what it cost is not what it claimed — every word true, composed after the box has already paid for the
# gigabyte. THE BUILDER MEASURED EXACTLY THIS, expecting the gate to go green on the check, and it did not
# (REPORT-24COST-P2-24STAGE-P8-builder.md §2): `G-STG-t FAILED … the reopen ADMITTED a staging corpus of
# 33554432 bytes and then CONSUMED 2193240216 — 65.4x the bound it was admitted under`.
#
#   A FIX THAT *REPORTS* A PROPERTY IS NOT A FIX THAT *HOLDS* IT.
#
# That is §15's own law one level down and applied to the fix §15 obliged. `fi.Size()` bounds a DECISION;
# only `io.LimitReader` bounds a READ. A gate that read the returned error would be GREEN over this mutant —
# the error is there, it is correct, and it is honest — which is precisely why G-STG-t asserts ALLOCATION
# and is the only arm in this unit that can tell the two apart.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, and it is the most likely single edit anyone will ever make here: the
# wrapper looks redundant beside a check that already catches the case and already produces the better error
# message. Deleting it is one token, leaves every test green except this one, and leaves a function whose
# doc comment still argues at length for the property it no longer has. The prover measured the unwrapped
# form consuming 526,336x the size its bound was computed from.
#
# WRITTEN AT THE ONE HOME, WHICH IS WHERE THE PROPERTY NOW LIVES. Obligation 16 was deliberately NOT
# implemented in `staged_read.go`: written there it would have covered this one read and left the other nine
# with the decision bounded and the read unbounded (BR-3). So this mutant certifies ten sites, not one.
#
# EFFECT: the artefact is admitted at 32 MiB, grows to 1 GiB mid-read, and `io.ReadAll` follows it to EOF ->
# TotalAlloc delta blows through the 256 MiB budget -> G-STG-t RED. G-STG-s stays green (an ordinary corpus
# does not grow, so an unwrapped read of it costs exactly what a wrapped one does) and G-STG-r stays green
# (its artefact is refused before the read starts, so the wrapper is never reached).
set -eu

f="core/artefact/read.go"
[ -f "${f}" ] || { echo "mutant g-stg-t-unwrapped: ${f} missing" >&2; exit 1; }

# RE-ANCHORED 2026-07-30 at 24COST-P7's acceptance, and the repair is one line. The MUTATION below never
# moved: it is obligation 16's LimitReader and that is still in ReadWhole. What moved is one of this script's
# OVER-APPLICATION checks — the entry-type refusal is now in `core/artefact/open.go` (BR-7's one home for the
# open), so grepping read.go for it reported ROTTED over a mutant whose subject was untouched. The check is
# pointed at the new address rather than deleted: it is what keeps this RED attributable to obligation 16
# instead of shared out with obligation 12.
o="core/artefact/open.go"
[ -f "${o}" ] || { echo "mutant g-stg-t-unwrapped: ${o} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the exact expression being perturbed. `ReadWhole` is
# BR-3's one home and will grow callers, not copies — so an anchor that named the idiom rather than the
# function would be the count collision this round diagnosed (H-r10-1) waiting to happen.
if [ "$(grep -cF 'func ReadWhole(path string, max int64) ([]byte, error) {' "${f}")" != "1" ]; then
    echo "mutant g-stg-t-unwrapped: ReadWhole is not where this mutant expects it — it has ROTTED against" >&2
    echo "  the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${f}")" != "1" ]; then
    echo "mutant g-stg-t-unwrapped: the bounded read is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))\E#\tbody, rerr := io.ReadAll(f) // MUTANT g-stg-t-unwrapped: the growth check below already catches this#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# This function's doc comment contains a four-paragraph argument FOR the wrapper, including the sentence
# "only a LimitReader bounds a READ". None of it is a mechanism. A post-check that grepped the prose would
# report the mutation as not landed over a gutted read — docs/04 #5, the defect that once defeated this
# reviewer's own verification.
grep -qF 'MUTANT g-stg-t-unwrapped' "${f}" || { echo "mutant g-stg-t-unwrapped: marker absent" >&2; exit 1; }
# The deletion post-check names the EXECUTABLE LINE, not the idiom. MEASURED at authoring: a first draft
# asked `grep -qF 'io.LimitReader('` and reported the mutation as not landed over a correctly mutated tree
# — because `ControlFileMax`'s doc comment QUOTES the idiom (`io.ReadAll(io.LimitReader(r.Body, 1<<20))`,
# the product's own precedent for the figure). A post-check reading a comment is docs/04 #5, and it caught
# this reviewer inside the very mutant whose commentary warns about it.
if grep -qF '	body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${f}"; then
    echo "mutant g-stg-t-unwrapped: the read is still wrapped — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'body, rerr := io.ReadAll(f)' "${f}")" != "1" ]; then
    echo "mutant g-stg-t-unwrapped: the unwrapped read was not installed exactly once" >&2
    exit 1
fi

# Over-application, and the FIRST of these is the whole construction of this mutant.
#  - THE GROWTH CHECK MUST SURVIVE, with its wording intact. Deleting it too would produce a product that
#    is silently wrong instead of loudly wrong, and the mutant would then be indistinguishable from "the
#    refusal is silent" — a different defect with a different repair. What this mutant asserts is that a
#    correct, honest, complete REPORT of the violation is not a fix for it.
if ! grep -qF 'if int64(len(body)) > fi.Size() {' "${f}"; then
    echo "mutant g-stg-t-unwrapped: over-applied — the after-the-fact growth check was disturbed. It must" >&2
    echo "  SURVIVE: this mutant's claim is that reporting the property is not holding it" >&2
    exit 1
fi
if ! grep -qF 'IT GREW AFTER IT WAS SIZED' "${f}"; then
    echo "mutant g-stg-t-unwrapped: over-applied — the growth refusal's wording was disturbed" >&2
    exit 1
fi
#  - THE PRE-READ BOUND MUST SURVIVE. Removing it is g-stg-u's mutation (obligation 12), and a mutant that
#    took both halves would red two gates and certify neither obligation on its own.
if ! grep -qF 'if fi.Size() > max {' "${f}"; then
    echo "mutant g-stg-t-unwrapped: over-applied — the pre-read bound was disturbed; that is obligation 12" >&2
    exit 1
fi
#  - the non-regular refusal is obligation 12's other half and G-STG-k's subject on the destruction side. It
#    lives in open.go since 24COST-P7 (BR-7): ReadWhole is a CALLER of the precondition now, not its owner.
if ! grep -qF 'if !fi.Mode().IsRegular() {' "${o}"; then
    echo "mutant g-stg-t-unwrapped: over-applied — the non-regular refusal was disturbed" >&2
    exit 1
fi
#  - WHAT THE BOUND IS stays where it is: this mutant perturbs the one home and nothing else, so a RED here
#    cannot be confused with g-stg-s's constant ceiling.
if ! git diff --quiet HEAD -- services/knowledge/; then
    echo "mutant g-stg-t-unwrapped: over-applied — services/knowledge was modified" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-t-unwrapped: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation removes exactly the LimitReader:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./core/artefact/ ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-t-unwrapped: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-t-unwrapped applied: the read follows the artefact to EOF, and reports that it did"
