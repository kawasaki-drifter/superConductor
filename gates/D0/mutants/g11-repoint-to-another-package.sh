#!/usr/bin/env sh
# MUTANT — G0.11: a tripwire is repointed ACROSS PACKAGES, and keeps its teeth marking.
#
# OPEN-FINDINGS 24TRIP-P10, the GENERALITY case, reproduced on the line the prover used:
# `provenance-never-launders` — `PROMPT-PROVE` §3 #3 — moved from
# `TestG12g_SandboxProvenanceIsComputedOnly` in `./gates/L1.2/` to `TestGStoreD_AvailableIsCheap` in
# `./gates/STORE/`. Measured at `dbc5c77`: `just tripwire` exit 0 green, `gates/D0` ok 97.586s.
#
# It is the cheapest real move, not the most exotic one: in a tree of 46 green gate packages the
# substitute a person reaches for is whatever is nearest and green, and `--pkg` is one token like any
# other. The surviving line then names teeth (`g12g-launder-measured`) that live in a DIFFERENT unit
# from its own `--pkg` — which is the third binding this one edit breaks, and the reason the diagnosis
# lists more than one problem. G0.8 resolves teeth names tree-wide, so nothing objected to that either.
#
# WHY IT IS A REAL DEFECT: `TestGStoreD_AvailableIsCheap` is a real, green, `-tags gate` test selecting
# exactly one test — so the observer counts 1 of 1 and prints green, and the tier-launder property
# `docs/01` §2.3 rests on is observed by nothing. The gate in gates/L1.2 survives, so `just gates` and
# `just mutants` are unaffected.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor="        --run 'TestG12g_SandboxProvenanceIsComputedOnly' --pkg ./gates/L1.2/ \\"
broken="        --run 'TestGStoreD_AvailableIsCheap' --pkg ./gates/STORE/ \\"

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g11-repoint-pkg: the §3 #3 selection was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g11-repoint-pkg: the line still selects TestG12g_ in ./gates/L1.2/ — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g11-repoint-pkg: the cross-package selection was not written" >&2
  exit 1
fi
if ! grep -qF -- 'obs --label "provenance-never-launders" --want 1' "${f}"; then
  echo "mutant g11-repoint-pkg: the label went with it — that is a deletion (G0.10), not a repoint" >&2
  exit 1
fi
echo "mutant applied: PROMPT-PROVE §3 #3 now observes a STORE availability test, under its own name and teeth"
