#!/usr/bin/env sh
# MUTANT (G-CODEaj, D-13, 24CODE-P36/24CODE-P37) — actMu's span around the code-mirror half's shred is
# shrunk back to just Destroy: the wrapper releases it the instant realDestroy() returns instead of
# holding it through Gone (where D-13's pause lever fires). This is the exact pre-fix shape
# 24CODE-P36 measured (91-93%/1800 real concurrent trials): a brand-new openWorkspace call can resume
# and register into codeRoot() while THIS SAME root's shred walk is still in flight. It is also the
# cheapest-looking almost-fix D-C5's own ruling named and rejected: widening the span only up to
# Destroy, not through Gone.
#
# RE-ANCHORED round r70 (24CODE-P51 round, following D-18/`b73a39e11`): D-18 moved actMu entirely off
# `endSessionForZeroize`'s own return (it now locks/unlocks that call plainly, like every other entry
# point) and onto the code-mirror half's own `Destroy`/`Gone` wrapper in `main.go` instead — `Destroy`
# acquires `actMu`, `Gone` is where the pause lever fires, and `clearZeroizing` (deferred in
# `shredEffect`, after the WHOLE `cryptoshred.Shred` call returns) is what actually releases it. The
# "shrink the span" bug this mutant reproduces is now a `defer` added to the `Destroy` wrapper itself —
# releasing right after `Destroy`, before `Gone`'s pause ever runs — not a change to `shredEffect`.
#
# A real ship-able bug: a future refactor of this wrapper that "simplifies" the lock/unlock into one
# function instead of trusting the paired `clearZeroizing` release, reintroducing the exact race this
# unit exists to close.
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
anchor = '''			realDestroy := mirrorHalf.Destroy
			mirrorHalf.Destroy = func() error {
				if s.codeAgent != nil {
					s.codeAgent.actMu.Lock()
				}
				return realDestroy()
			}'''
replacement = '''			realDestroy := mirrorHalf.Destroy
			mirrorHalf.Destroy = func() error {
				if s.codeAgent != nil {
					s.codeAgent.actMu.Lock()
					defer s.codeAgent.actMu.Unlock() // MUTANT g-codeaj-shrink-span-to-destroy: released right after Destroy, span shrunk back.
				}
				return realDestroy()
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
