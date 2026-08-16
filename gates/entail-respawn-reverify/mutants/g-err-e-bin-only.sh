#!/usr/bin/env sh
# MUTANT (G-ERR §5.4, BIN-ONLY): spawnLocked's re-verification loop is narrowed to the bin artifact only,
# leaving ortLib/model/tokenizer re-exec'd on respawn with no digest check at all — a fix that satisfies
# CONTRACT.md's letter (re-verify "the pinned digest," picking bin as the obvious one) without its actual
# breadth. G-ERR-a/-b, which only ever vary bin's digest, cannot see this (the named, deliberate gap
# CONTRACT.md §5.4 recorded at authoring time) — G-ERR-c, added at acceptance for exactly this reason, must
# go RED.
set -eu
f=services/entail/client.go
grep -q 'for _, a := range \[\]Pinned{c.bin, c.ortLib, c.model, c.tokenizer} {' "${f}" \
  || { echo "g-err-e: anchor not found" >&2; exit 1; }
perl -0pi -e 's/for _, a := range \[\]Pinned\{c\.bin, c\.ortLib, c\.model, c\.tokenizer\} \{/for _, a := range []Pinned{c.bin} {/' "${f}"
grep -q 'for _, a := range \[\]Pinned{c.bin} {' "${f}" || { echo "g-err-e: did not apply" >&2; exit 1; }
exit 0
