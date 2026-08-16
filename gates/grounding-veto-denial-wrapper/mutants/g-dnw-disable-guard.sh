#!/usr/bin/env sh
# MUTANT (G-DNW, direction 1 of CONTRACT.md §4): the call site short-circuits denialGuard so it never fires
# — the same shape a reviewer could ship by accident (a stray `false &&` while debugging, left in). All four
# denial-wrapped chunks fall through to the always-Entailment stub and are ADMITTED.
set -eu
f=api/grounding/support.go
grep -q "if !denialGuard(chunkText, claim) {" "${f}" || { echo "g-dnw-disable-guard: anchor not found" >&2; exit 1; }
perl -0pi -e 's/if !denialGuard\(chunkText, claim\) \{/if false \&\& !denialGuard(chunkText, claim) {/' "${f}"
grep -q "if false && !denialGuard(chunkText, claim) {" "${f}" || { echo "g-dnw-disable-guard: did not apply" >&2; exit 1; }
exit 0
