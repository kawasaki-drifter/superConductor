#!/usr/bin/env sh
# MUTANT — G0.15, THE SCOPE HALF: the false warrant is in a gate's own CONTRACT.md.
#
# KEEP BOTH. Its sibling proves the census reaches product source; this proves it reaches
# `gates/*/CONTRACT.md`. That is not a hypothetical second location — TWO of the FIVE landed instances of
# `24GROUND-P18` were frozen contract rows, the copy chain BEGAN in one (`G-FRC`'s contract at r126), and a
# contract row is the file class `docs/06` §3 makes load-bearing for reopening a frozen gate. A census that
# read `api/` and stopped at the gate tree would pass its sibling and miss where the defect was born — the
# shape of the path rule that protected `gates/` and was walked around by a directory named `gate/`.
#
# It is also the harder half to keep honest, because the census lives under `gates/` itself: an extractor
# narrowed to "product source" would look correct, run clean, and be structurally unable to see two of the
# five originals.
#
# `gates/superd/` is deliberately NOT this unit's own gate directory: the runner refuses a mutation of the
# unit under certification, and correctly. Every claim-shaped token is ASSEMBLED — see the sibling's header.
#
# WHICH GATE CATCHES IT. G0.15 (TestG015_ACertificationClaimResolves) reds, naming the contract file and
# quoting the claim. Nothing else reads a contract's prose for anything: `G0.9` resolves finding IDs in the
# same file class and is blind to certification epithets, and no compiler reads Markdown.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/gates/superd/CONTRACT.md"

unit_bad="gates/"'grounding-support-per-clause'
tail_text="'s accepted, mutant-certified control is the one this signature was frozen against."

if [ ! -f "${f}" ]; then
  echo "mutant g15-contract-warrant: ${f} does not exist — the mutant misread the tree" >&2
  exit 1
fi

# The planted claim must be FALSE, or the mutation certifies nothing. Re-measured every run.
for msh in "${root}/${unit_bad}/mutants/"*.sh; do
  [ -f "${msh}" ] || continue
  if [ -f "${msh%.sh}.gate" ]; then
    echo "mutant g15-contract-warrant: ${unit_bad} now HAS a recorded mutant — the planted claim would be" >&2
    echo "         TRUE. Re-point this mutant." >&2
    exit 1
  fi
done
if ! ls "${root}/${unit_bad}"/g*_*.go >/dev/null 2>&1; then
  echo "mutant g15-contract-warrant: ${unit_bad} no longer holds a gate file — G0.15 would skip the claim" >&2
  echo "         as an unrecognised path rather than resolve it. Re-point this mutant." >&2
  exit 1
fi

before="$(wc -c < "${f}")"
printf '\n<!-- The supervision invariant below is carried by `%s`%s -->\n' "${unit_bad}" "${tail_text}" >> "${f}"

if ! grep -qF -- "${tail_text}" "${f}"; then
  echo "mutant g15-contract-warrant: the warrant was NOT appended — the mutation did not take" >&2
  exit 1
fi
if ! grep -qF -- "${unit_bad}" "${f}"; then
  echo "mutant g15-contract-warrant: the unit name was NOT written — the mutation did not take" >&2
  exit 1
fi
after="$(wc -c < "${f}")"
if [ "${before}" -ge "${after}" ]; then
  echo "mutant g15-contract-warrant: the contract did not grow — the mutation did not take" >&2
  exit 1
fi
echo "mutant applied: a frozen gate contract rests on a unit with no recorded mutant (24GROUND-P18 re-opened)"
