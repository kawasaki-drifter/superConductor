#!/usr/bin/env sh
# MUTANT — G-GO-e: screening depth stops keying off the DESTINATION.
#
# The `&& path == PathOperatorFacing` conjunct is dropped, so every T3 output gets MAXIMUM regardless of
# where it is going. The graduation docs/01 §6 describes — a T3 answer into a sandboxed, downstream-gated
# artefact is screened at STANDARD — collapses, and the box pays the full false-positive tax on work that
# was already going to be reviewed. A plausible "be safer by default" edit, which is what makes it worth
# gating: it looks like a hardening and it is a capability loss.
#
# WAS A PROSE NOTE until 2026-07-29 — see the sibling g-go-b mutant's header.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/services/guard/content.go"

anchor='	if tier == TierT3 && path == PathOperatorFacing {'
flat='	if tier == TierT3 {'

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g-go-e: the depth predicate not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e 's/\tif tier == TierT3 && path == PathOperatorFacing \{/\tif tier == TierT3 \{/' "${f}"
# `path` is now unused as a NAME but it is a parameter, so this still compiles — a compile failure would
# make the mutant certify the compiler, not the gate (ret 4, recorded in this project's memory).
if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g-go-e: the destination conjunct SURVIVES in ${f} — the mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- "${flat}" "${f}"; then
  echo "mutant g-go-e: the flattened predicate is NOT in ${f} after the edit" >&2
  exit 1
fi
echo "mutant applied: ScreeningDepthFor ignores the destination — every T3 output gets MAXIMUM"
