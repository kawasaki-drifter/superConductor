#!/usr/bin/env sh
# MUTANT (G-GO-wire-i) — reintroduce the exact 24REDACT-P3 defect (prover pass 19, MEASURED): in streamReport,
# drop the `if rep.Lines[i].Text == agent.Unknown { continue }` guard and stream raw `proposed[].Text` again.
# That is the pre-fix form the finding named: the report screen ran on reportText(rep) (which carries the
# literal UNKNOWN for an ungroundable line — AssembleReport, docs/00 §2), so the confabulated prose the answer
# of record WITHHELD still crosses the wire on the provisional `token` channel the screen never saw.
#
# This is the whole property G-GO-wire-i guards: on a SERVED report, a line the `result` withholds as UNKNOWN
# must not stream its drafted prose on ANY channel (screened-text ⊇ streamed-text on the report verb too).
# The mutation restores raw streaming, so the fixture's ungroundable confab ("400-billion-parameter reasoning
# model preloaded", cites fixture-absent-1 → UNKNOWN in the result) leaks as a token — G-GO-wire-i must go RED.
# G-GO-wire-j must STAY GREEN: a grounded line still streams (raw streaming carries grounded prose too), so this
# mutant reds only the teeth, not the control — proving -i observes the DIVERGENCE, not merely "streams tokens."
# The binary still builds and serves (`for i,` → `for _,` so `i` is not left unused).
set -eu

before_guard="$(grep -c 'rep.Lines\[i\].Text == agent.Unknown' cmd/scd/verbs.go)"

# Replace the guarded report token loop (24REDACT-P3 fix) with the raw pre-fix loop that streams every
# proposed line — reproducing "streamReport streams raw proposed[].Text, ignoring the withheld UNKNOWN lines".
perl -0pi -e 's/\tfor i, c := range proposed \{\n\t\tif rep\.Lines\[i\]\.Text == agent\.Unknown \{\n\t\t\tcontinue\n\t\t\}\n\t\tsw\.event\("token", tokenDelta\{Text: c\.Text\}\)\n\t\}/\tfor _, c := range proposed {\n\t\tsw.event("token", tokenDelta{Text: c.Text})\n\t}/' cmd/scd/verbs.go

after_guard="$(grep -c 'rep.Lines\[i\].Text == agent.Unknown' cmd/scd/verbs.go || true)"

# Verify against CODE: the UNKNOWN-line guard the fix added must be GONE (1 -> 0). That guard IS the fix;
# its removal is the defect. (A comment is not evidence — this greps the executable condition.)
if [ "${before_guard}" -ne 1 ] || [ "${after_guard}" -ne 0 ]; then
    echo "g-go-wire-i-leak-withheld-line: guard removal did not apply (agent.Unknown guard ${before_guard} -> ${after_guard}, expected 1 -> 0)" >&2
    exit 1
fi
# And the report loop must still be present and now stream unconditionally (still after the report screen).
rep_screen_ln="$(grep -n 'screenAndMaybeBlock(sw, entry.Tier, reportText(rep))' cmd/scd/verbs.go | head -1 | cut -d: -f1)"
report_loop_ln="$(awk -v s="${rep_screen_ln}" 'NR>s && /range proposed/ {print NR; exit}' cmd/scd/verbs.go)"
if [ -z "${report_loop_ln}" ]; then
    echo "g-go-wire-i-leak-withheld-line: no surviving report token loop after the report screen (line ${rep_screen_ln})" >&2
    exit 1
fi
# The token-emit count is unchanged (2 -> 2): both verbs still stream; only the report guard is gone.
if [ "$(grep -c 'sw.event("token"' cmd/scd/verbs.go)" -ne 2 ]; then
    echo "g-go-wire-i-leak-withheld-line: token-emit count is not 2 after the mutation" >&2
    exit 1
fi
exit 0
