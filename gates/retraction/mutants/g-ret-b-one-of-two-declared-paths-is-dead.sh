#!/usr/bin/env sh
# MUTANT — G-RET-b: ONE of a directive's two declared paths stops existing.
#
# OPEN-FINDINGS 24RET-P2, measured by the reviewer on a clean HEAD clone before the fix: unsweepable()
# flagged a directive only when NONE of its paths existed. All three live directives name two paths and
# the second is `gates/superd-resolve` — the DECLARING unit's own directory, which cannot vanish while the
# directive inside it exists. So live >= 1 unconditionally, forever, 3/3, and the check could not fail for
# any directive in the tree. Executed: `mv core/bundlepath core/bundlepath2`, the retracted claim carried
# verbatim into the renamed file, TestGRetA and TestGRetB both PASS.
#
# The sibling mutant kills BOTH paths and reds on the old predicate too; it is the one that could not see
# this gap, because it was written to the implementation's `live == 0` rather than to the contract's
# failure mode. Keep BOTH — the sibling still proves the all-dead case, this one proves the per-path rule.
#
# This mutant repoints the directive rather than performing the rename. Same observable state — the
# directive names a path that is not there, so the sweep skips it silently — and it is the half the gate
# observes. A real `mv` is deliberately NOT used: the runner's restore is a snapshot plus a checkout of
# tracked paths, so a directory rename would leave the new tree untracked and un-restored, poisoning every
# later mutant in the pass.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/gates/superd-resolve/CONTRACT.md"

anchor='RETRACTED "Byte-identical to Anchors.swift'"'"'s runDir" FROM core/bundlepath, gates/superd-resolve'
broken='RETRACTED "Byte-identical to Anchors.swift'"'"'s runDir" FROM core/bundlepath-renamed, gates/superd-resolve'

if ! grep -qF "${anchor}" "${f}"; then
  echo "mutant g-ret-b-one-dead-path: directive not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e "s#\Q${anchor}\E#${broken}#" "${f}"

if ! grep -qF 'FROM core/bundlepath-renamed, gates/superd-resolve' "${f}"; then
  echo "mutant g-ret-b-one-dead-path: the directive was NOT repointed in ${f}" >&2
  exit 1
fi
# The dead path must really be dead...
if [ -e "${root}/core/bundlepath-renamed" ]; then
  echo "mutant g-ret-b-one-dead-path: core/bundlepath-renamed EXISTS — the mutation is vacuous" >&2
  exit 1
fi
# ...and the OTHER path must still be alive and still sweep a file, or this is the sibling mutant (all
# paths dead) wearing a different name, and the per-path rule is not what got exercised.
if [ ! -d "${root}/gates/superd-resolve" ]; then
  echo "mutant g-ret-b-one-dead-path: the surviving path is gone too — this is the all-dead mutant" >&2
  exit 1
fi
if [ ! -f "${root}/gates/superd-resolve/g_sres_test.go" ]; then
  echo "mutant g-ret-b-one-dead-path: gates/superd-resolve sweeps nothing but its own change log —" >&2
  echo "  the surviving path would be unsweepable for a DIFFERENT reason and the mutation is confounded" >&2
  exit 1
fi
echo "mutant applied: one directive names a dead path alongside a live one"
