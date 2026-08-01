#!/usr/bin/env sh
# MUTANT (G-GO-wire-j) — the cheapest WRONG "fix" for -i: instead of bounding the report token channel to the
# emitted lines, just delete report streaming for everyone. That greens -i trivially (a withheld line cannot
# leak a token that is never sent) while silently dropping the docs/07 §4 live-typing UX for SERVED reports.
# G-GO-wire-j is the control that forecloses exactly this: a SERVED report must still stream a GROUNDED line's
# prose as a token. This mutant removes streamReport's entire token loop, so no token carries the grounded
# phrase — G-GO-wire-j must go RED. (streamAnswer's loop and `proposed` (still used by toClaims) are untouched,
# so the binary still builds and serves.)
# ⚠️ RE-AUTHORED 2026-08-02 (REVIEW r51). ONE LINE: the positional cross-check named
# `screenAndMaybeBlock(sw, entry.Tier, reportText(rep))`, which 24REC-P4 split into `e.screen(entry.Tier,
# reportText(rep))` plus an explicit emit. The DELETION this mutant performs never rotted — only the check
# that the surviving loop is streamAnswer's. It failed LOUDLY (empty line number), which is the direction a
# rotted self-check must fail in.
set -eu

before="$(grep -c 'sw.event("token"' cmd/scd/verbs.go)"

# Delete the ENTIRE streamReport guarded token loop (the six lines of the 24REDACT-P3 fix). streamAnswer's
# served loop is earlier in the file and is the `for _, c := range proposed` form, so this uniquely targets the
# report loop (the `for i, c := range proposed` + agent.Unknown guard form).
perl -0pi -e 's/\tfor i, c := range proposed \{\n\t\tif rep\.Lines\[i\]\.Text == agent\.Unknown \{\n\t\t\tcontinue\n\t\t\}\n\t\tsw\.event\("token", tokenDelta\{Text: c\.Text\}\)\n\t\}\n//' cmd/scd/verbs.go

after="$(grep -c 'sw.event("token"' cmd/scd/verbs.go)"

# Verify against CODE: exactly the report token loop was removed (2 -> 1 token emits).
if [ "${after}" -ne $((before - 1)) ]; then
    echo "g-go-wire-j-delete-report-stream: deletion did not apply (token emits ${before} -> ${after}, expected -1)" >&2
    exit 1
fi
# The UNKNOWN-line guard must be gone with the loop (it lived only inside that loop).
if [ "$(grep -c 'rep.Lines\[i\].Text == agent.Unknown' cmd/scd/verbs.go)" -ne 0 ]; then
    echo "g-go-wire-j-delete-report-stream: the report loop's UNKNOWN guard survived — wrong loop removed" >&2
    exit 1
fi
# The surviving token emit must be streamAnswer's: it sits BEFORE the report screen (reportText(rep)).
surviving_loop_ln="$(grep -n 'range proposed' cmd/scd/verbs.go | head -1 | cut -d: -f1)"
rep_screen_ln="$(grep -n 'e.screen(entry.Tier, reportText(rep))' cmd/scd/verbs.go | head -1 | cut -d: -f1)"
if [ -z "${surviving_loop_ln}" ] || [ -z "${rep_screen_ln}" ] || [ "${surviving_loop_ln}" -ge "${rep_screen_ln}" ]; then
    echo "g-go-wire-j-delete-report-stream: streamReport loop not removed (surviving loop ${surviving_loop_ln}, report screen ${rep_screen_ln})" >&2
    exit 1
fi
exit 0
