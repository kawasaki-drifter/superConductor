#!/usr/bin/env sh
# MUTANT (G-ERR §5.2, THE DEGENERATE): spawnLocked refuses unconditionally on every call AFTER the first —
# tampered or not — by checking c.cmd (nil only before the first successful spawn). This is the mutant
# G-ERR-b exists to catch: a "fix" that buys -a by deleting self-healing outright rather than by
# distinguishing a tampered respawn from a legitimate one. G-ERR-b must go RED (the second, UNCHANGED-
# artifact call now also refuses); G-ERR-a/-c would incidentally also go "green" under this mutant (every
# respawn refused, tampered included) but this mutant is credited to -b, the arm it exists to catch it.
set -eu
f=services/entail/client.go
grep -q 'func (c \*Client) spawnLocked() error {' "${f}" || { echo "g-err-b: anchor not found" >&2; exit 1; }
perl -0pi -e 's/(func \(c \*Client\) spawnLocked\(\) error \{\n)/$1\tif c.cmd != nil {\n\t\treturn fmt.Errorf("entail: respawn refused unconditionally")\n\t}\n/' "${f}"
grep -q 'respawn refused unconditionally' "${f}" || { echo "g-err-b: did not apply" >&2; exit 1; }
exit 0
