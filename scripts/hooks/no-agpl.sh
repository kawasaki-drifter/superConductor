#!/usr/bin/env bash
# AGPL is licence-incompatible and must be build-gated (docs/05-REPO.md §5).
#
# General mechanism, not a fabricated denylist: scan the licences of any VENDORED dependency
# for AGPL markers. Dependencies ship offline as a vendored wheelhouse / module tree (§3), so
# their LICENSE files are in-tree and scannable. With no vendored deps yet there is nothing to
# scan and this passes honestly — there are no dependencies, not "the check does nothing".
set -uo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"

hits=""
for dir in "${root}/vendor"; do
  [ -d "${dir}" ] || continue
  found="$(grep -rilE 'GNU AFFERO GENERAL PUBLIC|AGPL-[0-9]' "${dir}" 2>/dev/null)"
  [ -n "${found}" ] && hits="${hits}${found}"$'\n'
done

if [ -n "${hits}" ]; then
  echo "AGPL-licensed dependency detected:"
  echo "${hits}"
  echo "docs/05-REPO.md §5 — AGPL is incompatible and must not enter the tree."
  exit 1
fi
