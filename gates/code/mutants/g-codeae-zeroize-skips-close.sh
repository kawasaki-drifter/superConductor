#!/usr/bin/env sh
# MUTANT (G-CODEae, D-11, 24CODE-P19) — the zeroize shred effect never ends the open Code session: the
# `if s.codeAgent != nil { s.codeAgent.closeSession() }` guard is defeated, so `shredEffect` goes
# straight to `cryptoshred.Shred(shredHalves...)` exactly as the unfixed `24CODE-P19` handler did. A
# task paused mid-turn (D-11's lever) then resumes into a `Mirror` that was never closed, and its
# `edit` tool call's `os.MkdirAll` recreates the directory structure the shred just removed.
#
# A real ship-able bug: a future refactor of the zeroize composition that reorders `shredHalves`
# construction and drops this guard along the way, indistinguishable from "zeroize still compiles and
# still returns 200" on a casual read — the same shape every prior amendment in this file guards against
# for its own named defect.
#
# .gate: TestCodeZeroize$ — the separate sealed-boot test function this amendment added (not a
# TestCode subtest; it needs `-mission-key-file`/`-op-pubkey-file`, which `just run`'s own boot lacks).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeae-zeroize-skips-close.sh
set -eu

target=cmd/scd/main.go
if [ ! -f "${target}" ]; then
    echo "g-codeae-zeroize-skips-close: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''			shredEffect := func() error {
				if s.codeAgent != nil {
					unlockActMu := s.codeAgent.endSessionForZeroize()
					defer unlockActMu()
				}
				return cryptoshred.Shred(shredHalves...)
			}'''
replacement = '''			shredEffect := func() error {
				// MUTANT g-codeae-zeroize-skips-close: the session-close guard never runs.
				if false {
					unlockActMu := s.codeAgent.endSessionForZeroize()
					defer unlockActMu()
				}
				return cryptoshred.Shred(shredHalves...)
			}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeae-zeroize-skips-close: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeae-zeroize-skips-close' "${target}" || { echo "g-codeae-zeroize-skips-close: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
