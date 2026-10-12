#!/usr/bin/env sh
# MUTANT (m-c13-second-open-allowed) — Open must refuse a SECOND open on a root that already has an
# open session, never silently replace it (CONTRACT.md §C13: "enforced by refusing the SECOND Open,
# never by silently replacing the first, which would orphan its mirror").
#
# Delete Sessions.Open's one-per-root enforcement in services/codeagent/session.go — both the
# fast-path check (before building a mirror) and the race-closing recheck (right before
# registering the session) are the same control measured twice; this mutant drops both, so a
# second, sequential (non-racing) Open on the same root succeeds instead of being refused.
# TestGL39C13a_SecondOpenOnSameRootRefused must go RED (the second Open now succeeds).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c13-second-open-allowed.sh   (gate, deterministic)
set -eu

target=services/codeagent/session.go
if [ ! -f "${target}" ]; then
    echo "m-c13-second-open-allowed: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'ss.mu.Lock()' "${target}")" != "3" ]; then
    echo "m-c13-second-open-allowed: expected exactly four ss.mu.Lock() call sites — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor1 = '''	ss.mu.Lock()
	if _, exists := ss.open[ws.Root()]; exists {
		ss.mu.Unlock()
		return nil, fmt.Errorf("codeagent: a session is already open for workspace %q — close it first", ws.Root())
	}
	ss.mu.Unlock()

	m, err := NewMirror(ws, base, maxBytes)'''
replacement1 = '''	// MUTANT m-c13-second-open-allowed: the fast-path one-per-root refusal is deleted
	m, err := NewMirror(ws, base, maxBytes)'''

anchor2 = '''	ss.mu.Lock()
	defer ss.mu.Unlock()
	if _, exists := ss.open[ws.Root()]; exists {
		// Lost a race between the unlock above and here — refuse the second winner, leaving its
		// mirror to close rather than orphaning the FIRST session's.
		_ = m.Close()
		return nil, fmt.Errorf("codeagent: a session is already open for workspace %q — close it first", ws.Root())
	}
	ss.open[ws.Root()] = s'''
replacement2 = '''	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.open[ws.Root()] = s // MUTANT m-c13-second-open-allowed: the race-closing recheck is deleted too'''

with open(path) as f:
    src = f.read()
if anchor1 not in src:
    print("m-c13-second-open-allowed: anchor1 block not found verbatim", file=sys.stderr)
    sys.exit(1)
if anchor2 not in src:
    print("m-c13-second-open-allowed: anchor2 block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor1, replacement1, 1)
src = src.replace(anchor2, replacement2, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c13-second-open-allowed' "${target}" || { echo "m-c13-second-open-allowed: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
