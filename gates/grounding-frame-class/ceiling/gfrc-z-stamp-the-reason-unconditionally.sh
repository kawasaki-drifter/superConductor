#!/usr/bin/env sh
# CEILING PROBE (G-FRC-w, §2a) — measured GREEN, reds nothing. Convention and mechanism identical to
# gates/grounding-projection/ceiling/gprj-k-stamp-the-reason-unconditionally.sh (shared product code,
# services/agent/answer.go); see that file's comment for the full account.
#
# WHY IT CANNOT FIRE HERE EITHER, MEASURED NOT ASSUMED. `G-FRC`'s own §4 fixture gives each proposed claim
# exactly one citation, the same shape `G-PRJ`'s does, so a claim that stays `measured` never has a
# refused citation sitting behind it to leak a reason from. `--apply` against the whole
# `TestGroundingFrameClass` pattern (all seven arms) confirms: all seven stay green.
set -eu
s=services/agent/answer.go

n="$(grep -c 'if class == envelope.Measured && len(kept) == 0 {' "${s}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "gfrc-z-stamp-the-reason-unconditionally: expected exactly one downgrade guard in ${s}; found" >&2
    echo "                                        ${n}. The wiring has been reshaped — re-author this probe." >&2
    exit 1
fi

perl -0pi -e 's/\t\tif class == envelope\.Measured && len\(kept\) == 0 \{\n\t\t\tclass = envelope\.Ungrounded\n\t\t\tdowngradeReason = citeDowngradeReason\n\t\t\tif downgradeReason == "" \{\n\t\t\t\tdowngradeReason = c\.DowngradeReason\n\t\t\t\}\n\t\t\}\n/\t\tif class == envelope.Measured \&\& len(kept) == 0 {\n\t\t\tclass = envelope.Ungrounded\n\t\t}\n\t\tdowngradeReason = citeDowngradeReason\n\t\tif downgradeReason == "" {\n\t\t\tdowngradeReason = c.DowngradeReason\n\t\t}\n/' "${s}"

if ! grep -q 'if class == envelope.Measured && len(kept) == 0 {' "${s}"; then
    echo "gfrc-z-stamp-the-reason-unconditionally: the downgrade guard itself vanished — mutation did not" >&2
    echo "                                        apply as expected." >&2
    exit 1
fi
exit 0
