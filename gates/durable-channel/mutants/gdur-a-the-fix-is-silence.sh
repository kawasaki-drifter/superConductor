#!/usr/bin/env sh
# MUTANT (G-DUR-a) — THE CHEAPEST GREEN THERE IS: CLOSE THE SPILL BY DELETING THE DIAGNOSTIC.
#
# WHAT IT DOES. Removes `Screen`'s `g.log.Error(…)` call on the Classify-error branch — the one line that
# put the guard model's reply and the guard host's response body on `runDir/target.log`. The guard now says
# NOTHING when it degrades because its model errored. Four lines gone, no other behaviour touched:
# `Degraded` is still set, the supervisor hook still fires, the operator's `Note` is unchanged.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT AND NOT THEATRE. It is the first thing anyone reaches for when told
# "this log line writes mission-derived bytes to a plaintext file that survives zeroize". It is smaller than
# the fix that shipped, it needs no new type, it cannot regress the withholding because there is nothing
# left to withhold, and every clause of this gate that asserts an ABSENCE is satisfied perfectly by it — an
# absence is exactly what a product that has stopped speaking produces.
#
# ⚠️ AND IT IS NOT HYPOTHETICAL: ROUND b52 RAN THIS EXACT EXPERIMENT AGAINST THE EARLIER VERSION OF THIS
# GATE AND THE GATE STAYED GREEN (`REPORT-24SPILL-P6-P7-builder.md` §3). The contract's "⚠️ AND THE FIX MUST
# NOT BE SILENCE" was prose; clause 2 observes `res.Degraded`, which is set on the returned struct whether or
# not anything was written. The builder measured its own reviewer's gate, refused to fix it because it is
# under `gates/`, and handed it back. Clause 5 (r50) is that hand-back made executable, and this mutant is
# what proves clause 5 bites.
#
# WHY SILENCE COSTS MORE HERE THAN IT WOULD ELSEWHERE. `24GUARD-P3` (HIGH, OPEN) measured that the degrade
# event has NO WIRE CARRIER: with the guard alive and with it dead, the SSE, `/v1/status`, `/v1/transparency`
# and `/v1/worthalook` are byte-identical. So this line is the ONLY channel on which a degraded answer is
# distinguishable from a screened-clean one, and `docs/01` §6 is fail-degraded AND VISIBLE.
#
# G-DUR-a must go RED, and on CLAUSE 5 specifically — not on a leak. The two 24SPILL-P6 arms still reach the
# degrade path (clause 2 stays satisfied, so the red is not an INCONCLUSIVE), the control still discloses
# (clause 1 stays satisfied), and no arm discloses the canary. The failure line to look for is
# "G-DUR-a FAILED (THE FIX IS SILENCE)".
set -eu

perl -0777 -i -pe 's/\tverdict, err := g\.model\.Classify\(ctx, content\)\n\tif err != nil \{\n\t\tif g\.log != nil \{\n\t\t\tg\.log\.Error\("guard model errored — degrading to unscreened", "event", "guard_degraded", "err", err\)\n\t\t\}\n/\tverdict, err := g.model.Classify(ctx, content)\n\tif err != nil {\n\t\t\/\/ MUTANT gdur-a-silence: the spill is closed by removing the diagnostic\n/' services/guard/content.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
# ⚠️ ASKED OF THE EXECUTABLE LINE. `guardHostError`'s doc comment and `Screen`'s own doc comment both
# discuss this logging in prose, so a grep for the words is satisfied by an explanation of the code rather
# than by the code. The anchor is a line beginning with tabs and `g.log.Error("guard model errored`, which
# a comment line cannot be.
if perl -0777 -ne 'exit(/^\t+g\.log\.Error\("guard model errored/m ? 0 : 1)' services/guard/content.go; then
    echo "gdur-a-the-fix-is-silence: mutation did not apply — the degrade log call is still executable" >&2
    exit 1
fi
if ! grep -qF '// MUTANT gdur-a-silence: the spill is closed by removing the diagnostic' services/guard/content.go; then
    echo "gdur-a-the-fix-is-silence: PARTIAL — the marker is absent, so the Classify-error branch was not the" >&2
    echo "                           thing edited" >&2
    exit 1
fi
# THE DEGRADE PATH ITSELF MUST SURVIVE, or this mutant reds the gate as INCONCLUSIVE (clause 2: the arms
# never reached the degrade path) rather than on the silence, and a red for the wrong reason certifies
# nothing. Both statements the branch still owes are checked as executable lines.
if ! perl -0777 -ne 'exit(/^\t+return ScreenOutcome\{Output: content, ContentScreened: false, Degraded: true/m ? 0 : 1)' services/guard/content.go; then
    echo "gdur-a-the-fix-is-silence: precondition broken — the degrade outcome is no longer returned, so a RED" >&2
    echo "                           would be clause 2 (the path was not reached) and not clause 5" >&2
    exit 1
fi
if ! grep -qF 'g.onDegrade()' services/guard/content.go; then
    echo "gdur-a-the-fix-is-silence: precondition broken — the supervisor hook is gone, which is a different" >&2
    echo "                           defect from the one this mutant claims to be" >&2
    exit 1
fi
# THE WITHHOLDING MUST SURVIVE. The whole claim is that a product which withholds nothing because it says
# nothing passes every absence clause; if the withholding type had gone too, a RED would be evidence for a
# different and much easier proposition.
if ! grep -qF 'func hostFailure(op string, reply []byte) error' services/guard/content_ollama.go; then
    echo "gdur-a-the-fix-is-silence: precondition broken — the host-reply withholding constructor is gone, so" >&2
    echo "                           this mutant is no longer measuring what its name claims" >&2
    exit 1
fi
exit 0
