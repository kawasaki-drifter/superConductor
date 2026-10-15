#!/usr/bin/env sh
# MUTANT (G-CODEc) — the terminal result is served without ever being recorded.
#
# The pre-named acceptance mutant (CONTRACT.md "Mutants"): serve the terminal result regardless of the
# record append — reproduced here as the sharpest observable form, skip the record call entirely, the
# `24REC-P4` shape on a new verb. The handler still stamps and serves the Code envelope exactly as
# before; it simply never appends it to the append-only record first. A real ship-able bug: an "early
# return" refactor that drops the record call while leaving the serve path intact.
#
# RE-AUTHORED round r32 (24CODE-P17's D-9 record lever, built b30, moved the record call under the SAME
# actMu span the supersede re-check already holds (H-code-k discharge) and switched `record(ctx, env)`
# — a parameter — to `e.record(ctx, env)`, a field read). The old perl anchor matched neither change, so
# --verify-applies correctly ROTTED it. Re-derived as a python3 exact-match substitution, the same idiom
# every other post-D-9 mutant in this file now uses, so this one mutation (the record call never
# happens) still lands without also touching the actMu span itself — that span is G-CODEaa's own
# property, not this gate's.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codec: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	// THE RECORD, before the one channel this verb has (C9, 24REC-P4).
	if rerr := e.record(ctx, env); rerr != nil {
		e.actMu.Unlock()
		sw.event("error", map[string]string{"error": "code: the result could not be recorded, so it is " +
			"not served: " + rerr.Error()})
		return
	}
	e.actMu.Unlock()
'''
replacement = '''	// MUTANT g-codec: the record is never appended; the handler serves anyway.
	e.actMu.Unlock()
'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codec: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'MUTANT g-codec' "${target}"; then
    echo "g-codec: the skip-record substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
if grep -q 'if rerr := e.record(ctx, env); rerr != nil {' "${target}"; then
    echo "g-codec: the original record-gating block is still present in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
