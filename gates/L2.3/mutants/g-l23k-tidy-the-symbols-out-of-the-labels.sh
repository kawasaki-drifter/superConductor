#!/usr/bin/env sh
# MUTANT (G-L23k) — THE INDEX STOPS NAMING THE SHIPPING FAMILY, WHILE STILL RUNNING IT.
#
# The second half of G-L23k is 24SEAL-P2 itself: every seal function the SHIPPING binary links must be
# NAMED on a tripwire line. This mutation is the way that breaks in real life — not by deleting an
# observation, but by TIDYING a label. The two persistent `obs` lines carry their symbols in the label
# text, which reads like decoration; strip them and the lines keep running, keep counting, keep printing
# green, and the round stops saying anything about `SealDEKPersistent` or `UnsealDEKPersistent`. An
# operator reading the index would see a tidy seal block and no gap.
#
# That is a bug someone could plausibly ship — it is a cosmetic edit — and it is the exact silence
# 24SEAL-P2 measured: the round certifying `docs/00` §3 over symbols the binary does not contain, while
# the shipped path is named by nobody.
#
# H-l23k-mutant-owed, the second of the two owed mutants. REVIEW-24SEAL-P4 §4 promised "the reference scan
# stubbed to find nothing"; that mutation is ILLEGAL under the runner's own rule — the scan lives in
# gates/L2.3/g_l23k_shipped_seal_family_test.go and a mutant may not modify the gate dir it certifies
# (scripts/mutants.sh: SELF-MUTATION). This mutant reaches the other branch of the same gate from outside
# the unit instead, and the substitution is recorded in REVIEW-24SEAL-P5 §6 rather than left as a quiet
# swap. The scanner's own halves are exercised in-gate by l23kCheckRefScanner on synthesized input.
#
# G-L23k must go RED on the `unobserved` branch, naming SealDEKPersistent and UnsealDEKPersistent.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='--label "seal-persistent-fails-closed (§3 #1): SealDEKPersistent, UnsealDEKPersistent" --want 3'
broken='--label "seal-persistent-fails-closed (§3 #1)" --want 3'

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g-l23k-tidy-the-symbols-out-of-the-labels: the persistent fails-closed label was not found in ${f}" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g-l23k-tidy-the-symbols-out-of-the-labels: the symbols survived in the label — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g-l23k-tidy-the-symbols-out-of-the-labels: the tidied label was not written" >&2
  exit 1
fi

# Over-application guard, POSITIONAL. The OBSERVATION must survive untouched — the whole point is that the
# tests still run and the round still prints a count while the claim about the shipped symbols is gone. If
# the selection moved too, this is a different mutant (that one is g11's shape, in gates/D0).
if ! grep -qF -- "--run 'TestG_L23m_' --pkg ./gates/L2.3/" "${f}"; then
  echo "mutant g-l23k-tidy-the-symbols-out-of-the-labels: the observation's --run/--pkg changed too — that is a different mutant" >&2
  exit 1
fi
echo "mutant applied: the shipping seal family still runs every round and is named by no tripwire line"
