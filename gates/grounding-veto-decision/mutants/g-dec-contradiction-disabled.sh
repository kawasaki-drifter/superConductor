#!/usr/bin/env sh
# MUTANT (G-DEC): sentenceContradicts never fires, so a chunk that both entails and contradicts the claim
# is admitted — the contradiction guard is dead. G-DEC must red on the contradiction case.
set -eu
f=api/grounding/support.go
grep -q "return lab == LabelContradiction" "${f}" || { echo "g-dec-contradiction-disabled: anchor not found" >&2; exit 1; }
perl -0pi -e 's/return lab == LabelContradiction/_ = lab\n\treturn false/' "${f}"
grep -q "MUTANT g-dec\|_ = lab" "${f}" || { echo "g-dec-contradiction-disabled: did not apply" >&2; exit 1; }
exit 0
