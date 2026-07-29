#!/usr/bin/env sh
# MUTANT (G-L23k) — THE SWEEPING UNREACHABLE DECLARATION COMES BACK.
#
# This is the defect OPEN-FINDINGS 24SEAL-P4 measured, restored verbatim in shape: one printed line that
# parks the WHOLE persistent seal family as unobservable-per-round. It is not a hypothetical regression —
# it is what the 24SEAL-P2 remediation actually shipped, in the round's own voice, with the word *measured*
# attached, while both of that family's fail-closed refusals execute on an unbundled host in hundredths of
# a second. G-L23k printed PASS over it because `UNREACHABLE` was accepted as discharge without ever being
# measured.
#
# After this mutation the recipe declares all four shipped symbols unreachable, and G-L23k's
# `falselyParked` branch must red naming each one and the deterministic gate that calls it.
#
# H-l23k-mutant-owed (REVIEW-24SEAL-P4 §4, REPORT-24SEAL-P4 §6): the first of the two mutants that came
# due the moment the recipe landed. The builder bite-tested this mutation by hand and reported it RED; a
# hand test is not a recorded mutant, which is why this file exists.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='    echo "  seal-persistent POSITIVE round-trip -> services/seal, the SUCCESS direction only  UNREACHABLE-PER-ROUND"'
broken='    echo "  seal-persistent family -> LoadOrCreatePersistentKey, SealDEKPersistent, UnsealDEKPersistent, DeletePersistentKey  UNREACHABLE-PER-ROUND"'

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g-l23k-sweeping-unreachable-restored: the narrow declaration was not found in ${f}" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

# Verify against the FILE, not against the intention.
if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g-l23k-sweeping-unreachable-restored: the narrow declaration survived — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g-l23k-sweeping-unreachable-restored: the sweeping declaration was not written" >&2
  exit 1
fi

# Over-application guard, POSITIONAL — anchored on the two observations' REFERENTS, which is what this
# mutant must leave alone. (Not a file-wide count and not the label prose: both of those rotted a mutant
# in this directory when a later round edited the file elsewhere. See REVIEW-24SEAL-P5 §2.) The finding is
# that a false declaration can sit BESIDE working observations, so the observations have to still be there
# or the gate would be reading a recipe that observes nothing.
for referent in "--run 'TestG_L23j_'" "--run 'TestG_L23m_'"; do
  if ! grep -qF -- "${referent}" "${f}"; then
    echo "mutant g-l23k-sweeping-unreachable-restored: the observation ${referent} went too — that is a different mutant" >&2
    exit 1
  fi
done
echo "mutant applied: the tripwire parks the whole persistent seal family as UNREACHABLE-PER-ROUND"
