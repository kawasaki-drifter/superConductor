#!/usr/bin/env sh
# MUTANT (G-CIT-i) — the exemption still applies and stops naming the ids it exempted.
#
# AN EXEMPTION NOBODY SEES IS THE THING THIS UNIT WAS FILED ABOUT. `24TRIP-P20` is a finding about a
# citation that went unnoticed because nothing printed it; `24LEDGER-P1` is a finding about two ids that sat
# in no lane because "recorded" was satisfied by writing the string somewhere. A hatch that silently drops
# ids out of the count is the same act performed by the machine: the summary still says `violations=0`, the
# tripwire still goes green, and the only trace that five findings were skipped is a number in a line nobody
# reads as a list. When the list eventually grows — and an exemption list that cannot be read is exactly the
# one that grows — there is no run to audit, only a diff someone would have to go looking for.
#
# THIS IS WHY THE ARM ASSERTS THE ID APPEARS IN THE OUTPUT and not a format: the property is that the
# census cannot exempt in silence. The mutation leaves the summary's aggregate `known-unrouted=<n>` line
# standing, so the census still reports that SOMETHING was exempted — which is precisely the disguise that
# makes this shippable, and precisely why a count is not an announcement.
#
# NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE (the census scans `gates/*/mutants/*.sh`).
#
# VERIFIED AGAINST CODE: the anchor is the printing loop itself; the post-conditions assert the exemption is
# still READ and still APPLIED, so a RED attributes to the silence and not to the hatch disappearing.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

n_print="$(grep -cF -- 'print "KNOWN " id " " knowncount[id]' "${f}" || true)"
if [ "${n_print}" -ne 1 ]; then
  echo "gcit-i-the-exemption-is-silent: expected exactly one exemption announcement in ${f}; found" >&2
  echo "                               ${n_print}. The END block has been reshaped — re-author this mutant." >&2
  exit 1
fi

perl -0pi -e 's/\Q    for (id in knownseen) {\E\n.*?\n    \}\n//s' "${f}"

if grep -qF -- 'print "KNOWN "' "${f}"; then
  echo "gcit-i-the-exemption-is-silent: the announcement survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- '            if (id in known) {' "${f}"; then
  echo "gcit-i-the-exemption-is-silent: the exemption is no longer APPLIED. This mutant silences the hatch;" >&2
  echo "                               it does not remove it, or a RED cannot attribute to the silence." >&2
  exit 1
fi
if ! grep -qF -- 'if (index(line, "var knownUnrouted = map") == 1) inmap = 1' "${f}"; then
  echo "gcit-i-the-exemption-is-silent: the control parse was altered too — same reason." >&2
  exit 1
fi
if ! grep -qF -- 'print "CENSUS: known-unrouted=" nknown' "${f}"; then
  echo "gcit-i-the-exemption-is-silent: the aggregate count line was removed too. It must SURVIVE: the" >&2
  echo "                               mutant's whole point is that a count is not an announcement." >&2
  exit 1
fi
echo "mutant applied: the census exempts ids from the count and never names them"
