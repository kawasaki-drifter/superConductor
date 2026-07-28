#!/usr/bin/env sh
# MUTANT — G-RET-b, half one: a directive that sweeps nothing.
#
# The failure mode the contract names: "a retraction that sweeps nothing reads exactly like a retraction
# that swept everything." A package gets renamed a year after the retraction was recorded, the directive
# still names the old path, filesUnder() returns nil, violations() finds nothing, and G-RET-a reports a
# clean sweep over a claim that is sitting untouched in the renamed file. This is docs/04 #3 — a check
# that checks nothing and reports success — inside the mechanism built to stop exactly that.
#
# The mutation repoints ONE directive at a path that does not exist. Both paths must die: unsweepable()
# requires live == 0, which is the deliberately conservative reading (a directive that still sweeps one
# real path is doing its job). G-RET-b must red.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/gates/superd-resolve/CONTRACT.md"

anchor='RETRACTED "Byte-identical to Anchors.swift'"'"'s runDir" FROM core/bundlepath, gates/superd-resolve'
broken='RETRACTED "Byte-identical to Anchors.swift'"'"'s runDir" FROM core/bundlepath-renamed, gates/superd-resolve-renamed'

if ! grep -qF "${anchor}" "${f}"; then
  echo "mutant g-ret-b-dead-path: directive not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e "s#\Q${anchor}\E#${broken}#" "${f}"

if ! grep -qF 'FROM core/bundlepath-renamed, gates/superd-resolve-renamed' "${f}"; then
  echo "mutant g-ret-b-dead-path: the directive was NOT repointed in ${f}" >&2
  exit 1
fi
# ...and the paths it now names really must not exist, or the mutation is vacuous.
for p in core/bundlepath-renamed gates/superd-resolve-renamed; do
  if [ -e "${root}/${p}" ]; then
    echo "mutant g-ret-b-dead-path: ${p} EXISTS — the mutation is vacuous" >&2
    exit 1
  fi
done
echo "mutant applied: one directive now names only paths that do not exist"
