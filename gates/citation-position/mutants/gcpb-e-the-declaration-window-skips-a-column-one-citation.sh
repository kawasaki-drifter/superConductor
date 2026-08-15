#!/usr/bin/env sh
# MUTANT (G-CPB-e) — the per-site declaration window is applied to a citation that sits inside its line
# and NOT to one that begins its line. CONTRACT.md §5 mutant 6.
#
# THIS IS THE HALF-FIX, AND IT IS THE MOST LIKELY REAL DEFECT IN THIS FAMILY. The position fix lands in
# the extractor, so the census now SEES a citation at the first byte of a line; if the coverage lookup is
# then made position-aware — by an author who reasons that a line beginning with an id is a heading or a
# row rather than a sentence — the declaration silently stops covering it. The citer writes a
# declaration, the census reads the declaration, counts it, and reports the covered site as UNROUTED
# anyway. A false accusation with a remedy already applied is worse than the blindness it replaced: the
# only way out is to indent the line.
#
# NO ID-SHAPED TOKEN WITH NO LEDGER ROW IS WRITTEN AS A LITERAL IN THIS FILE — the census scans
# `gates/*/mutants/*.sh`. The ids named in prose all have rows.
#
# VERIFIED AGAINST CODE, NEVER COMMENTS: exactly one per-site window before the edit; after it the window
# is position-conditioned, the RECOGNISER is untouched in both directions (or a RED would attribute to the
# position axis rather than to the scope), and the census still runs to its own END.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='            if (((i in D) && D[i] == id) || (((i - 1) in D) && D[i - 1] == id)) continue'
mutant='            if (index(L[i], id) != 1 && (((i in D) && D[i] == id) || (((i - 1) in D) && D[i - 1] == id))) continue'

n="$(grep -cF -- "${anchor}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
  echo "gcpb-e-the-declaration-window-skips-a-column-one-citation: expected exactly one per-site window" >&2
  echo "                                                          in ${f}; found ${n}. Re-author." >&2
  exit 1
fi

A="${anchor}" B="${mutant}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "gcpb-e-the-declaration-window-skips-a-column-one-citation: the window survived — did not apply" >&2
  exit 1
fi
if ! grep -qF -- "${mutant}" "${f}"; then
  echo "gcpb-e-the-declaration-window-skips-a-column-one-citation: the mutated window is not in the file" >&2
  exit 1
fi
if ! grep -qF -- '        if (start > 1) before = substr(line, start - 1, 1)' "${f}"; then
  echo "gcpb-e-the-declaration-window-skips-a-column-one-citation: the recogniser was altered too. This" >&2
  echo "                                                          mutant must leave it standing, or a RED" >&2
  echo "                                                          cannot attribute to the per-site scope." >&2
  exit 1
fi
if ! grep -qF -- '        if (!wordchar(before) && !wordchar(substr(line, start + RLENGTH, 1))) {' "${f}"; then
  echo "gcpb-e-the-declaration-window-skips-a-column-one-citation: the boundary test was altered too —" >&2
  echo "                                                          same reason." >&2
  exit 1
fi

probe="$(mktemp -d)"
out="$(sh "${f}" --check --root "${probe}" 2>&1 || true)"
rm -rf "${probe}"
case "${out}" in
*"CENSUS: CANNOT ANSWER"*) ;;
*)
  echo "gcpb-e-the-declaration-window-skips-a-column-one-citation: the mutated census does not run to its" >&2
  echo "                                                          own END — it answered: ${out}" >&2
  exit 1
  ;;
esac
echo "mutant applied: a declaration does not cover a citation that begins its line"
