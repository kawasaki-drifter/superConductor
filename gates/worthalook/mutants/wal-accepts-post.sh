#!/usr/bin/env sh
# MUTANT (G-WAL-d) — the Tier-2 "worth a look" list gains a PUSH/side-effecting channel: the
# GET-only guard is disabled so the endpoint answers POST too. This is docs/01 §2.4's named
# invariant broken — "a pulled, never-pushed list ... NO way to raise an interrupt ... changes
# only when read." G-WAL-d asserts a POST is refused 405; without the guard it falls through and
# serves 200, so TestGWALd_PullOnly must go RED.
#
# Injected as `if false && ...` (the wire-mutant idiom): r.Method and http.MethodGet stay
# referenced, so the binary STILL BUILDS, BOOTS and SERVES — the gate must catch the lost guard
# by observing the wire (POST→200), not by the build breaking. Runs from repo root; verifies
# against CODE, not comments (explicit if/then, no `grep && exit` ambiguity).
set -eu

f="cmd/scd/worthalook.go"
target='if r.Method != http.MethodGet {'

if ! grep -qF "$target" "$f"; then
    echo "wal-accepts-post: target guard not present in $f — refusing to mutate nothing" >&2
    exit 1
fi

perl -pi -e 's{\Qif r.Method != http.MethodGet {\E}{if false && r.Method != http.MethodGet {}' "$f"

# Verify the mutation took: the disabled guard must now be present.
if ! grep -qF 'if false && r.Method != http.MethodGet {' "$f"; then
    echo "wal-accepts-post: mutation did not apply" >&2
    exit 1
fi
exit 0
