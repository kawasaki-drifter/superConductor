#!/usr/bin/env sh
# MUTANT — G-RET-a: a retracted claim walks back into the implementation the directive names.
#
# The defect, exactly as it shipped: gates/superd-resolve/CONTRACT.md change-log row 3 ruled the
# Anchors.swift byte-identity claim MEASURED FALSE, row 4 swept it out of the gate's own prose — and the
# identical sentence sat untouched in core/bundlepath/bundlepath.go for a full round (OPEN-FINDINGS
# 24SRES-P2). This mutant puts it back. It is not a hypothetical: it is the state of HEAD~1.
#
# G-RET-a must red. If it stays green, the sweep is enforced by nothing and the whole unit is prose.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/core/bundlepath/bundlepath.go"

anchor='	// The real, non-sandboxed rendezvous dir that superd and the scd it spawns share. That pair is the whole'
claim='	// Byte-identical to Anchors.swift'"'"'s runDir. That pair is the whole'

if ! grep -qF "${anchor}" "${f}"; then
  echo "mutant g-ret-a-claim-walks-back: anchor not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e "s#\Q${anchor}\E#${claim}#" "${f}"

# Verify it APPLIED, against the file's bytes — a mutant that mutates nothing and reports success is the
# defect this whole regime was built to catch (docs/04 #3).
if ! grep -qF "Byte-identical to Anchors.swift's runDir" "${f}"; then
  echo "mutant g-ret-a-claim-walks-back: the retracted claim is NOT in ${f} after the edit" >&2
  exit 1
fi
echo "mutant applied: core/bundlepath/bundlepath.go re-asserts \"Byte-identical to Anchors.swift's runDir\""
