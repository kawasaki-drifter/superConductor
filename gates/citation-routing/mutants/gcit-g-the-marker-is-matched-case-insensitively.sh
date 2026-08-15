#!/usr/bin/env sh
# MUTANT (G-CIT-g, the REFUSE half) — the marker is matched case-insensitively, so `prospective:` in
# ordinary prose declares. CONTRACT.md §5 mutant 4, direction one of two.
#
# LOOSENING IS THE FRIENDLY DEFECT, which is why it ships. Someone trips the census, writes the marker in
# lower case, is refused for a reason that reads like pedantry, and the fix is one call to `toupper`. What
# it costs is the whole property: the declaration stops being an act the citer CHOSE to perform and becomes
# a word that appears in English. "This is prospective: the next round will file it" is now a licence, and
# `24LEDGER-P1`'s escape hatch — recorded was satisfied by writing the string somewhere — is back with a
# longer string.
#
# BOTH DIRECTIONS ARE OWED (see the sibling mutant that narrows the separator set instead), because a
# matcher wrong in only one of them passes a corpus that only ever exercises the other — which is
# `24GATE-P5` exactly: a census that resolves by one-directional adjacency reads one grammar, and every
# mutant written by someone reading the extractor speaks that same grammar.
#
# THE FORM'S OTHER FOUR AXES ARE LEFT STANDING, asserted below: the id shape, the separator set, the subject
# floors and the per-site window. A RED here attributes to the MARKER and nothing else. Measured: under this
# mutation G-CIT-a, G-CIT-d and G-CIT-e stay GREEN and only G-CIT-g reds.
#
# NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE (the census scans `gates/*/mutants/*.sh`).
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='        p = index(L[i], "PROSPECTIVE:")'
replacement='        p = index(toupper(L[i]), "PROSPECTIVE:")'

n_marker="$(grep -cF -- "${anchor}" "${f}" || true)"
if [ "${n_marker}" -ne 1 ]; then
  echo "gcit-g-the-marker-is-matched-case-insensitively: expected exactly one marker scan in ${f}; found" >&2
  echo "                                                ${n_marker}. The declaration pass has been reshaped" >&2
  echo "                                                — re-author this mutant." >&2
  exit 1
fi

A="${anchor}" B="${replacement}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if ! grep -qF -- 'p = index(toupper(L[i]), "PROSPECTIVE:")' "${f}"; then
  echo "gcit-g-the-marker-is-matched-case-insensitively: the case fold was not inserted — mutation did not" >&2
  echo "                                                apply" >&2
  exit 1
fi
if ! grep -qF -- 'if (length(subj) >= MINBYTES && words(subj) >= MINWORDS) RD_STATE = "decl"' "${f}"; then
  echo "gcit-g-the-marker-is-matched-case-insensitively: the subject floors were altered too. This mutant" >&2
  echo "                                                must leave every other axis of the form standing, or" >&2
  echo "                                                a RED cannot attribute to the marker." >&2
  exit 1
fi
if ! grep -qF -- 'if (((i in D) && D[i] == id) || (((i - 1) in D) && D[i - 1] == id)) continue' "${f}"; then
  echo "gcit-g-the-marker-is-matched-case-insensitively: the per-site window was altered too — same reason." >&2
  exit 1
fi
echo "mutant applied: the PROSPECTIVE marker is matched case-insensitively, so the word in prose declares"
