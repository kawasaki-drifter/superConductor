#!/usr/bin/env sh
# CEILING PROBE (G-PRJ, §2a) — measured GREEN, reds nothing. Recorded, not fixed; see ceiling/README.md.
#
# THE REGRESSION CONTRACT §2a NAMES BUT THIS UNIT'S FIXTURE CANNOT EXERCISE. §2a: "a claim is also
# asserted NOT to carry downgrade_reason when it is legitimately measured... the regression a fix that
# stamps the field unconditionally would introduce." This probe is that fix, applied literally: the two
# door-1/door-2 fallback lines move OUTSIDE the `if class == envelope.Measured && len(kept) == 0` guard,
# so `downgradeReason` is computed for every claim regardless of whether it was actually downgraded.
#
# WHY IT CANNOT FIRE HERE, MEASURED NOT ASSUMED. `citeDowngradeReason` (keptCitations, backing.go) and
# `c.DowngradeReason` (attribute()'s door-2 hint) are BOTH provably "" on any claim that keeps a surviving
# citation under this unit's own §4 fixture: every proposed claim here carries exactly ONE citation
# (`fixture-known-1`), so a claim that is admitted never has anything refused to carry a reason FROM —
# `keptCitations`' loop only ever sets its local `downgradeReason` inside the `if !backed` branch (never
# reached when the single citation is backed), and `attribute()` only ever sets `c.DowngradeReason` inside
# its own `!ok` branch (never reached when the single candidate clears threshold). So relocating the
# fallback outside the disposition guard reads two already-empty variables for every admitted claim in
# this unit and writes "" into a field that was already "" — a no-op, not a stamp. `--apply` against the
# WHOLE unit confirms: all nine arms stay green.
#
# WHAT WOULD CLOSE THIS CEILING. A fixture claim with TWO citations, one backed and one refused for a
# frame/adjunct reason, so the claim stays `measured` (kept non-empty) while a non-empty reason is sitting
# unused in keptCitations' local variable. CONTRACT §4 forbids a sixth CHUNK, not a second CITATION on an
# existing claim, so this is buildable without the corpus-selectivity risk §4 is written to avoid — but it
# is new fixture surface, which CONTRACT reserves to the next acceptance round that wants it, not to this
# probe. Recorded as a residual rather than built unasked (REVIEW discipline: never invent fixture surface
# outside an acceptance round; 24GROUND-P14's own one-variable-at-a-time method is why the existing four
# claims are shaped the way they are).
set -eu
s=services/agent/answer.go

n="$(grep -c 'if class == envelope.Measured && len(kept) == 0 {' "${s}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "gprj-k-stamp-the-reason-unconditionally: expected exactly one downgrade guard in ${s}; found" >&2
    echo "                                        ${n}. The wiring has been reshaped — re-author this probe." >&2
    exit 1
fi

perl -0pi -e 's/\t\tif class == envelope\.Measured && len\(kept\) == 0 \{\n\t\t\tclass = envelope\.Ungrounded\n\t\t\tdowngradeReason = citeDowngradeReason\n\t\t\tif downgradeReason == "" \{\n\t\t\t\tdowngradeReason = c\.DowngradeReason\n\t\t\t\}\n\t\t\}\n/\t\tif class == envelope.Measured \&\& len(kept) == 0 {\n\t\t\tclass = envelope.Ungrounded\n\t\t}\n\t\tdowngradeReason = citeDowngradeReason\n\t\tif downgradeReason == "" {\n\t\t\tdowngradeReason = c.DowngradeReason\n\t\t}\n/' "${s}"

if ! grep -q 'if class == envelope.Measured && len(kept) == 0 {' "${s}"; then
    echo "gprj-k-stamp-the-reason-unconditionally: the downgrade guard itself vanished — mutation did not" >&2
    echo "                                        apply as expected." >&2
    exit 1
fi
exit 0
