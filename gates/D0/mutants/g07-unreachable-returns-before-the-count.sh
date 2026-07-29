#!/usr/bin/env sh
# MUTANT — G0.7: the UNREACHABLE verdict is returned before the membership count is checked.
#
# OPEN-FINDINGS 24TRIP-P8, put back exactly as it was. The skip branch exited 0 ABOVE the count check,
# so under `--skip unreachable` the declared `--want` was inert at every value: `2`, `5`, `99` and `1`
# over one selection all produced byte-identical output and exit 0. The declared count was not merely
# unchecked, it was not printed, so the operator could not check it either.
#
# LIVE AT THE TIME on tripwire #1 — `just tripwire` printed
# `seal-fails-closed (§3 #1) … UNREACHABLE-THIS-ROUND (3 skipped)` against `--want 4`: four members,
# three skipped, one actually RAN, and the output did not say so. Any of the four could have been
# renamed, deleted or retagged and the line would have printed exactly what it printed. `docs/00` §3
# makes the seal the whole product.
#
# The mutation is an ORDERING one, which is what the defect was — two independent and individually
# correct rules ("a skip is not a pass" and "the count must match") conflated by which ran first. The
# branch, its message and its exit path are left intact and simply moved back above the arithmetic; a
# mutation that deleted the count check outright would also be caught by a gate that merely greps for
# the word "want".
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/tripwire-observe.sh"

anchor='selected=$((ran + skipped))
if [ "${selected}" -ne "${want}" ]; then'
broken='if [ "${skipped}" -gt 0 ] && [ "${skip}" = "unreachable" ]; then
  emit "UNREACHABLE-THIS-ROUND (${skipped} skipped — a SKIP is NOT a pass)${note:+ · ${note}}"
  exit 0
fi
selected=$((ran + skipped))
if [ "${selected}" -ne "${want}" ]; then'

if ! grep -qF -- 'selected=$((ran + skipped))' "${f}"; then
  echo "mutant g07-unreachable-order: the membership arithmetic was not found in ${f} — the mutant misread the observer" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

# Verify against the file's bytes, and verify the ORDER — the whole defect is which line comes first.
if ! grep -qF -- 'if [ "${skipped}" -gt 0 ] && [ "${skip}" = "unreachable" ]; then' "${f}"; then
  echo "mutant g07-unreachable-order: the early return was not written" >&2
  exit 1
fi
early="$(grep -n 'if \[ "${skipped}" -gt 0 \] && \[ "${skip}" = "unreachable" \]; then' "${f}" | head -1 | cut -d: -f1)"
count="$(grep -n 'selected=\$((ran + skipped))' "${f}" | head -1 | cut -d: -f1)"
if [ "${early}" -ge "${count}" ]; then
  echo "mutant g07-unreachable-order: the early return landed BELOW the count check (${early} >= ${count}) — the defect is the ordering, and this ordering is correct" >&2
  exit 1
fi
echo "mutant applied: --skip unreachable returns before the count check, so --want is inert at any value"
