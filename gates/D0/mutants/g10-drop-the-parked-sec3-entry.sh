#!/usr/bin/env sh
# MUTANT — G0.10: the ONE PROMPT-PROVE §3 property that lives only in the parked block is dropped.
#
# §3 #2, "the sandbox denies network", is carried by no deterministic observation — it needs enforcement
# on real hardware (`TestG12a_NetworkDeniedByEnforcement`, `//go:build gate && livegate`). Its entire
# presence in this round is two printed lines under the unreachable heading, which is what makes it
# `PROMPT-PROVE` §3's own "unreachable-by-prover" case rather than a forgotten one.
#
# Delete those lines and §3 #2 is in NEITHER block. Nothing else notices: G0.6 judges the parked entries
# that remain and is content with a shorter list; G0.7 judges the executed block, which never mentioned
# it; the mutant runner and `just gates` never had an opinion about the index at all. The operator is
# left reading a complete-looking list with one of the five unrecoverable-in-field properties absent —
# and `PROMPT-PROVE` §3 says a property no automated pass can see is itself a finding, which is precisely
# the sentence that stops being true when the property stops being printed.
#
# This mutant is the reason the §3 coverage check is a separate rule from the membership check. Set
# equality against `declaredIndex` cannot catch it: the entry is not an observation and was never in
# that list.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

entry='    echo "  sandbox-denies-network        -> L1.2/TestG12a_NetworkDeniedByEnforcement  (LIVE) "
    echo "        go test -tags '"'"'gate livegate'"'"' -count=1 -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/"
'

if ! grep -qF -- 'sandbox-denies-network' "${f}"; then
  echo "mutant g10-drop-parked: the parked §3 #2 entry was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${entry}" perl -0pi -e 's|\Q$ENV{A}\E||' "${f}"

if grep -qF -- 'sandbox-denies-network' "${f}"; then
  echo "mutant g10-drop-parked: the parked entry is STILL there — nothing was mutated" >&2
  exit 1
fi
# The parked block must still EXIST and still hold entries, or G0.6 reds and this mutant would be
# certifying the wrong gate. Adjacent damage is not the defect.
if ! grep -qF -- 'unreachable-per-round (LIVE hardware' "${f}"; then
  echo "mutant g10-drop-parked: the deletion took the parked heading with it" >&2
  exit 1
fi
if ! grep -qF -- 'run TestG13e ./gates/L1.3/' "${f}"; then
  echo "mutant g10-drop-parked: the deletion took neighbouring parked entries with it" >&2
  exit 1
fi
echo "mutant applied: PROMPT-PROVE §3 #2 (the sandbox denies network) is in neither block"
