#!/usr/bin/env sh
# MUTANT — G0.15, THE JUDGEMENT HALF: the sentence does not move; the CERTIFICATION under it goes away.
#
# The two siblings move a claim onto an uncertified unit. This one leaves eleven standing claims exactly
# where they are and withdraws the thing they assert, which is the direction this defect actually arrives
# from in this tree: a mutant ROTS (r127 — "a mutant can keep applying and stop redding"), a rot repair
# deletes it, and nothing anywhere re-reads the sentences that called the unit certified. `24GATE-P2`
# measured six rotted mutants across three units in one movement; `REVIEW-r131` repaired six more. Every one
# of those repairs could have ended in this state and no target in the tree would have said so.
#
# THE MUTATION IS THE MINIMUM ONE THE GATE'S OWN FLOOR ADMITS, and that is worth saying plainly rather than
# discovering later: G0.15 requires AT LEAST ONE recorded mutant, so a unit's certification only becomes
# false when the last pair goes. `gates/`+`grounding-support` is chosen because it is the smallest such
# target in the tree (two recorded mutants) carrying the largest standing warrant (eleven claims), so the
# edit is two files and the blast radius is the census's widest.
#
# IT REMOVES THE `.gate` SIDECARS AND LEAVES THE `.sh` SCRIPTS, which is the sharp version of the same
# defect and not a convenience: "the directory is there" is the proxy any reader reaches for, a mutation
# script with no `.gate` is a mutation the runner has no pattern to assert RED with, and G0.15's judgement
# control builds that exact halfway state in a temp dir. This drives it in the LIVE tree, where the claims
# are real — a control that manufactures its own state can only certify the half that reads it (pass 154).
#
# WHICH GATE CATCHES IT. G0.15 reds, naming eleven claims. `just mutants` would eventually report the unit
# UNCOVERED — but it exits 1 before and after any normal round (21 standing MISSING lines) and `24GATE-P1`
# measures that its verdict is read by no role; and coverage is a statement about the UNIT, never about the
# sentences elsewhere in the tree that rest on it. That gap is the whole finding.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"

unit="gates/"'grounding-support'
d="${root}/${unit}/mutants"

if [ ! -d "${d}" ]; then
  echo "mutant g15-decertify: ${unit} has no mutants/ directory — the mutant misread the tree" >&2
  exit 1
fi

pairs=0
for msh in "${d}/"*.sh; do
  [ -f "${msh}" ] || continue
  if [ -f "${msh%.sh}.gate" ]; then
    pairs=$((pairs + 1))
  fi
done
if [ "${pairs}" -lt 1 ]; then
  echo "mutant g15-decertify: ${unit} is ALREADY certified by nothing — there is nothing to withdraw" >&2
  exit 1
fi

# The claims that must go false have to exist, or this mutant reds an empty set and certifies nothing.
# Counted the way the gate counts: the unit's own path token, anywhere in the standing corpus.
cited="$(grep -RIl -- "${unit}" "${root}/api" "${root}/services" "${root}/cmd" "${root}/gates" \
  "${root}/scripts" "${root}/docs" 2>/dev/null | wc -l | tr -d ' ')"
if [ "${cited}" -lt 2 ]; then
  echo "mutant g15-decertify: only ${cited} file(s) in the standing corpus name ${unit} — the warrant this" >&2
  echo "         mutant withdraws is gone, so the mutation would prove nothing. Re-point it." >&2
  exit 1
fi

rm -f "${d}/"*.gate

after=0
for msh in "${d}/"*.sh; do
  [ -f "${msh}" ] || continue
  if [ -f "${msh%.sh}.gate" ]; then
    after=$((after + 1))
  fi
done
if [ "${after}" -ne 0 ]; then
  echo "mutant g15-decertify: ${after} recorded mutant(s) survive — the unit is still certified and" >&2
  echo "         nothing was mutated" >&2
  exit 1
fi

# FAITHFUL, NOT ADJACENT. This is a unit that LOST its certification, not a unit that was deleted:
#   - the mutation scripts must survive, or the edit is "the mutants were removed" and the halfway state
#     (a script the runner cannot assert RED with) is never exercised;
#   - the unit must remain a UNIT, or G0.15 stops recognising the path and skips all eleven claims — the
#     mutation would then be invisible rather than caught, and the mutant would report success while the
#     gate stayed green for the opposite reason.
scripts_left=0
for msh in "${d}/"*.sh; do
  [ -f "${msh}" ] || continue
  scripts_left=$((scripts_left + 1))
done
if [ "${scripts_left}" -lt 1 ]; then
  echo "mutant g15-decertify: the mutation scripts were removed too — that is a deleted mutants/ dir," >&2
  echo "         not a lost certification. The mutation is not the defect." >&2
  exit 1
fi
if ! ls "${root}/${unit}"/g*_*.go >/dev/null 2>&1; then
  echo "mutant g15-decertify: ${unit} no longer holds a gate file — it is not a unit any more and G0.15" >&2
  echo "         would skip every claim about it. The mutation is not the defect." >&2
  exit 1
fi
if [ ! -f "${root}/${unit}/CONTRACT.md" ]; then
  echo "mutant g15-decertify: the unit's contract was lost — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: a unit cited as certified across the corpus has lost every recorded mutant (24GROUND-P18 re-opened)"
