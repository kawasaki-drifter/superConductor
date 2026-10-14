#!/usr/bin/env sh
# MUTANT (G-CODEaj, D-13, 24CODE-P36/24CODE-P37) — shredEffect releases actMu the INSTANT
# endSessionForZeroize() returns, instead of holding it through the whole cryptoshred.Shred call
# (including the code-mirror half's own Destroy AND Gone, where D-13's lever fires). This is the
# exact pre-fix shape 24CODE-P36 measured (91-93%/1800 real concurrent trials): a brand-new
# openWorkspace call can register into codeRoot() while THIS SAME root's shred walk is still in
# flight. It is also the cheapest-looking almost-fix D-C5's own ruling named and rejected: widening
# the span only up to Destroy, not through Gone.
#
# A real ship-able bug: calling the returned unlock func immediately instead of deferring it past
# Shred — reverting 24CODE-P37's own fix by one line.
#
# .gate: TestGCodeajZeroize$ — G-CODEaj's own race assertion is the only gate in this unit built to
# see this shape; the broader TestCode$/TestCodeZeroize$ siblings never raced a concurrent
# openWorkspace against an in-flight zeroize shred before this unit existed.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeaj-shrink-span-to-destroy.sh
set -eu

target=cmd/scd/main.go
if [ ! -f "${target}" ]; then
    echo "g-codeaj-shrink-span-to-destroy: ${target} missing — CODE unbuilt." >&2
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
				if s.codeAgent != nil {
					unlockActMu := s.codeAgent.endSessionForZeroize()
					unlockActMu() // MUTANT g-codeaj-shrink-span-to-destroy: released right after Destroy, span shrunk back.
				}
				return cryptoshred.Shred(shredHalves...)
			}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeaj-shrink-span-to-destroy: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeaj-shrink-span-to-destroy' "${target}" || { echo "g-codeaj-shrink-span-to-destroy: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
