#!/usr/bin/env sh
# MUTANT (G-CIT-i) — the exemption parse keys on the ID rather than on the DECLARATION: any id-shaped token
# anywhere in the exam's control file is exempt from the census.
#
# PRESENCE ANYWHERE IN A FILE IS NOT A DECLARATION, and this is the tree's most expensive recurring lesson.
# `24LEDGER-P1`: at the commit that filed it, `grep -c` answered 2 for an id that had NO row, because the
# new rows MENTIONED the unrouted ids in their bodies — which is why the census's own ledger parser reads
# the first `|`-cell of a `|` line and not the file. The exemption list is read out of a file whose entire
# subject is discussing ids: entries it considered and rejected, ids named in its doc comments, the
# assembled tokens in its own negative controls. A parse this wide exempts real unrouted findings, silently,
# and — this is the part that made the arm necessary — EVERY OTHER ARM OF THIS GATE STAYS GREEN, because
# all eight of them drive a tree with no `gates/D0/` in it and therefore an empty exemption set.
#
# IT IS ALSO THE SIMPLER CODE. The mutation deletes the in-map state machine and keeps the rest of the loop
# byte-identical; nothing about the result looks wrong, the `KNOWN` lines still print, the ceiling still
# applies, and on the live tree it currently parses the SAME five ids — so it would ship green here and
# start exempting the moment the control's prose named a sixth.
#
# NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE (the census scans `gates/*/mutants/*.sh`).
#
# VERIFIED AGAINST CODE: the anchor is the state machine itself with its punctuation; the post-conditions
# assert the map-block condition is gone, that the exemption is still APPLIED and still PRINTED, and that
# the ceiling survives — so a RED attributes to the parse and not to the hatch disappearing.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='        if (index(line, "var knownUnrouted = map") == 1) inmap = 1
        else if (inmap && index(line, "}") == 1) inmap = 0
        else if (inmap && match(line, "\"" IDRE "\"[ \t]*:")) {
            id = substr(line, RSTART + 1, RLENGTH - 1)
            sub(/"[ \t]*:$/, "", id)'
replacement='        if (match(line, IDRE)) {
            id = substr(line, RSTART, RLENGTH)'

n_anchor="$(grep -cF -- 'if (index(line, "var knownUnrouted = map") == 1) inmap = 1' "${f}" || true)"
if [ "${n_anchor}" -ne 1 ]; then
  echo "gcit-i-any-id-in-the-control-file-is-exempt: expected exactly one control-file parse in ${f}; found" >&2
  echo "                                            ${n_anchor}. The exemption reader has been reshaped —" >&2
  echo "                                            re-author this mutant." >&2
  exit 1
fi

A="${anchor}" B="${replacement}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- 'inmap' "${f}"; then
  echo "gcit-i-any-id-in-the-control-file-is-exempt: the map-block state machine survived — mutation did not" >&2
  echo "                                            apply" >&2
  exit 1
fi
if ! grep -qF -- '        if (match(line, IDRE)) {' "${f}"; then
  echo "gcit-i-any-id-in-the-control-file-is-exempt: the widened parse was not inserted" >&2
  exit 1
fi
if ! grep -qF -- '            if (id in known) {' "${f}"; then
  echo "gcit-i-any-id-in-the-control-file-is-exempt: the exemption is no longer APPLIED. This mutant widens" >&2
  echo "                                            what is exempt; it does not remove the hatch, or a RED" >&2
  echo "                                            cannot attribute to the parse." >&2
  exit 1
fi
if ! grep -qF -- 'print "KNOWN " id " " knowncount[id]' "${f}"; then
  echo "gcit-i-any-id-in-the-control-file-is-exempt: the exemption announcement was removed too — that is a" >&2
  echo "                                            SIBLING mutant. Same reason." >&2
  exit 1
fi
if ! grep -qF -- 'if (maxknown >= 0 && nknown > maxknown) {' "${f}"; then
  echo "gcit-i-any-id-in-the-control-file-is-exempt: the ceiling was removed too — same reason." >&2
  exit 1
fi
echo "mutant applied: any id-shaped token anywhere in the exam control file is exempt from the census"
