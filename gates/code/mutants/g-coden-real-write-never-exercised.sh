#!/usr/bin/env sh
# MUTANT (G-CODEn) — apply() writes the file and mints an apply_id exactly as before, but the
# capability.Invoke call for "apply" is dropped entirely: the capability stays "never-fired" forever,
# even after a real write. Distinct from g-coden-apply-never-registered (that mutant removes the NAME
# from /v1/status entirely; this one keeps the name registered but never exercises it) and from
# g-coden-all-refused-marks-exercised (the opposite direction). A real ship-able bug: copy-pasting the
# apply registration from b15 without also wiring its Invoke call at the one site that should fire it.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
#
# .gate is TestCode$: this subtest depends on applyID minted by GCODEk's real-write apply call earlier
# in the same sequential run.
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-coden: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''		if e.reg != nil {
			// Marks the "apply" capability exercised — only a call that actually wrote at least one
			// file counts (docs/04 #14: "it executed" is not "it worked"); an all-refused call (zero
			// Applied, applyID stays "") must not flip it (C12, G-CODEn). This fires regardless of the
			// supersede check above: the write to disk happened for real, under the session that was
			// open at the time; whether the resulting apply_id is later revertable is independent of
			// whether the capability was exercised.
			_, _ = e.reg.Invoke(context.Background(), "apply", nil)
		}
	}'''
replacement = '''		// MUTANT g-coden: the Invoke call for "apply" is dropped -- a real write never exercises it.
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-coden: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-coden' "${target}" || { echo "g-coden: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
