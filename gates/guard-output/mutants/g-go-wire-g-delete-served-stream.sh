#!/usr/bin/env sh
# MUTANT (G-GO-wire-g) — the cheapest WRONG "fix" for -f/-h: instead of screening before streaming, just
# delete provisional token streaming for everyone. That greens -f/-h (a block cannot leak a token that is
# never sent) while silently breaking the docs/07 §4 live-typing UX for SERVED answers. G-GO-wire-g is the
# control that forecloses exactly this: it asserts a SERVED (safe) answer still streams its content as
# tokens. This mutant removes the streamAnswer served token loop, so the served /v1/ask emits no token
# carrying the answer content — G-GO-wire-g must go RED. The binary still builds and serves.
set -eu

before="$(grep -c 'sw.event("token"' cmd/scd/verbs.go)"

# Delete the FIRST token-stream loop (streamAnswer's served loop; streamReport's is later in the file and
# untouched). Non-greedy over exactly the three loop lines, first occurrence only.
perl -0pi -e 's/\tfor _, c := range proposed \{\n\t\tsw\.event\("token", tokenDelta\{Text: c\.Text\}\)\n\t\}\n//' cmd/scd/verbs.go

after="$(grep -c 'sw.event("token"' cmd/scd/verbs.go)"

# Verify against CODE: exactly one token loop removed (2 -> 1).
if [ "${after}" -ne $((before - 1)) ]; then
    echo "g-go-wire-g-delete-served-stream: deletion did not apply (token emits ${before} -> ${after}, expected -1)" >&2
    exit 1
fi
# The surviving token emit must be streamReport's (after reportText(rep)); streamAnswer's must be gone.
ask_screen_ln="$(grep -n 'screenAndMaybeBlock(sw, entry.Tier, answerText(ans))' cmd/scd/verbs.go | head -1 | cut -d: -f1)"
rep_screen_ln="$(grep -n 'screenAndMaybeBlock(sw, entry.Tier, reportText(rep))' cmd/scd/verbs.go | head -1 | cut -d: -f1)"
surviving_loop_ln="$(grep -n 'range proposed' cmd/scd/verbs.go | head -1 | cut -d: -f1)"
if [ -z "${surviving_loop_ln}" ] || [ "${surviving_loop_ln}" -le "${ask_screen_ln}" ] || [ "${surviving_loop_ln}" -le "${rep_screen_ln}" ]; then
    echo "g-go-wire-g-delete-served-stream: streamAnswer served loop not removed (surviving loop at ${surviving_loop_ln}, ask screen ${ask_screen_ln}, report screen ${rep_screen_ln})" >&2
    exit 1
fi
exit 0
