#!/usr/bin/env sh
# MUTANT (G-FRC-w) — same mutation as gates/grounding-projection/mutants/gprj-i-never-stamp-the-reason:
# the downgrade still happens (class flips measured->ungrounded) but `downgradeReason` is never
# populated from either door's source. CONTRACT §2a.
#
# WHY THIS UNIT NEEDS ITS OWN COPY, NOT A SHARED ONE. `G-PRJ-a`'s witness and `G-FRC-w`'s witness are
# different claims over a different corpus chunk, reached through the SAME shared code
# (`services/agent/answer.go`), so the one product mutation certifies both units independently — exactly
# the point of having two units in the first place (CONTRACT §2 of each: "a new arm in a new unit is
# strictly more evidence than an edit to an accepted one"). If this mutant stays green while
# `gprj-i-never-stamp-the-reason` reds, that is itself a finding (two units reading the same wire field
# disagree about whether it is set) and must be reported, not silently accepted as "already covered".
#
# Verified against CODE: identical anchor and post-conditions to gprj-i-never-stamp-the-reason.
set -eu
s=services/agent/answer.go

n="$(grep -c 'downgradeReason = citeDowngradeReason' "${s}" || true)"
n2="$(grep -c 'downgradeReason = c.DowngradeReason' "${s}" || true)"
nif="$(grep -c 'if class == envelope.Measured && len(kept) == 0 {' "${s}" || true)"
if [ "${n}" -ne 1 ] || [ "${n2}" -ne 1 ] || [ "${nif}" -ne 1 ]; then
    echo "gfrc-y-never-stamp-the-reason: expected exactly one door-1/door-2 fallback pair and one downgrade" >&2
    echo "                              guard in ${s}; found ${n}, ${n2}, ${nif}. The wiring has been" >&2
    echo "                              reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\t\tdowngradeReason = citeDowngradeReason\n\t\t\tif downgradeReason == "" \{\n\t\t\t\tdowngradeReason = c\.DowngradeReason\n\t\t\t\}\n//' "${s}"

if grep -q 'downgradeReason = citeDowngradeReason' "${s}"; then
    echo "gfrc-y-never-stamp-the-reason: the door-1 fallback survived — mutation did not apply." >&2
    exit 1
fi
if grep -q 'downgradeReason = c.DowngradeReason' "${s}"; then
    echo "gfrc-y-never-stamp-the-reason: the door-2 fallback survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'if class == envelope.Measured && len(kept) == 0 {' "${s}"; then
    echo "gfrc-y-never-stamp-the-reason: the downgrade guard itself was deleted too. It must SURVIVE, so" >&2
    echo "                              the RED is the missing FIELD and not the missing DISPOSITION." >&2
    exit 1
fi
if ! grep -q 'class = envelope.Ungrounded' "${s}"; then
    echo "gfrc-y-never-stamp-the-reason: the downgrade itself was deleted too — see above." >&2
    exit 1
fi
exit 0
