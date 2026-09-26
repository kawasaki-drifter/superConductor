#!/usr/bin/env sh
# MUTANT for G-PEH-tally-c (24RETR-P21 Phase E harness, gates/phase-e-harness/CONTRACT.md §2 addendum,
# PerCase field). Swaps which field gets the EXPECTED verdict and which gets the RAW backs() verdict in the
# CaseRecord{} literal: TrueLabel gets `verdict` (what backs() returned) and Prediction gets
# `c.ExpectedVerdict` (the gold label) -- exactly backwards from CONTRACT.md's field meanings. A later
# re-diagnosis reading PerCase to find which cases a model actually got wrong would read every miss
# backwards -- the gold label would look like the model's guess and vice versa -- while `Correct` itself
# (computed independently, not from these two fields) stays numerically right, so nothing about the
# existing bucket totals looks wrong at a glance.
set -eu

target=eval/phase2/gradelib/gradelib.go
[ -f "${target}" ] || { echo "g-peh-tally-d: ${target} missing" >&2; exit 1; }

before='TrueLabel: c.ExpectedVerdict, Prediction: verdict,'
after='TrueLabel: verdict, Prediction: c.ExpectedVerdict,'

if [ "$(grep -cF "${before}" "${target}")" != "1" ]; then
    echo "g-peh-tally-d: the CaseRecord literal is not in the expected shape — ROTTED" >&2
    exit 1
fi

perl -pi -e "s/\Q${before}\E/${after}/" "${target}"

# --- Verify against CODE, never against a comment ---------------------------------------------------------
if grep -qF "${before}" "${target}"; then
    echo "g-peh-tally-d: original TrueLabel/Prediction assignment SURVIVES — mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF "${after}" "${target}")" != "1" ]; then
    echo "g-peh-tally-d: swapped assignment not found post-mutation — mutation did not land as expected" >&2
    exit 1
fi

# --- Over-application guard: only this one line changed, nothing else in the file --------------------------
if ! git diff --quiet HEAD -- ':!'"${target}"; then
    echo "g-peh-tally-d: over-applied — a file other than ${target} was modified" >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${target}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${added}" != "1" ] || [ "${removed}" != "1" ]; then
    echo "g-peh-tally-d: expected exactly 1 added / 1 removed line (the CaseRecord field swap), got +${added}/-${removed}:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! grep -qF 'CaseID: c.ID,' "${target}"; then
    echo "g-peh-tally-d: over-applied — the CaseID field was disturbed" >&2
    exit 1
fi
if ! grep -qF 'Correct: isCorrect,' "${target}"; then
    echo "g-peh-tally-d: over-applied — the Correct field was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build -o /dev/null ./eval/phase2/gradelib/ 2>&1); then
    echo "g-peh-tally-d: mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-peh-tally-d applied: CaseRecord.TrueLabel/Prediction swapped — PerCase now records backs()'s verdict as the gold label and the gold label as the prediction"
