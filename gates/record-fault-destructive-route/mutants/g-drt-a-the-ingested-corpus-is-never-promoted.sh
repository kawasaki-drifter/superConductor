#!/usr/bin/env sh
# MUTANT (G-DRT-a) — THE INGEST REPORTS SUCCESS AND THE MISSION'S CORPUS NEVER MOVES.
#
# ⭐⭐ THIS DELETES THE HALF OF THE INSTRUMENT NOBODY WOULD MISS. `G-DRT-a` makes two claims and the second
# is the load-bearing one: the route ANSWERS, and the route DESTROYS. A mutant that broke the answer would
# be caught by the first line of the arm and by half the tree besides; this one leaves the route answering
# 200 with `{"ingested":true}` and takes away only the destruction. If the arm ever stopped reading
# /v1/library before and after, this is the defect that would walk straight past it — and `G-DRT-b`'s whole
# basis for treating the act as A ROUTE OF ITS OWN rather than a step in a sequence (`CONTRACT.md` §4) is
# the measurement this removes.
#
# THE MUTATION: the atomic promote writes BESIDE the live staging path instead of onto it. The temp corpus
# the ingestion program built lands at `<stage>.incoming`, the served store is reopened over the corpus that
# was already there, and every surface says the ingest succeeded.
#
# WHY A REAL PERSON SHIPS IT. It is the cautious edit: *do not clobber the corpus this mission is already
# serving — write the new one beside it and promote later.* Written by someone adding a rollback path, or a
# staged-then-verified promote, and shipped because every test that asks "did the ingest succeed?" still
# passes. It is `docs/04`'s timestamp-lie in the corpus dimension — the appliance reports a state it is not
# in — and it is the exact defect `24PROV-P1` (Q2, named four lines below the anchor) already cost this
# project once, in the form *"ingested is true only next boot"*.
#
# ⭐ ANCHORED ON THE CALL: the one `os.Rename(tmpPath, stagePath)` in `cmd/scd/provision_ingest.go`, verified
# unique before mutating. ⚠️ It is deliberately NOT anchored on `s.store.Store(newStore)` — that line is
# `gates/provision-reopen`'s `g-reopen-c` and mutating it here would certify a neighbour's property, not
# this unit's.
#
# EXPECTED RED: G-DRT-a — "the route answered 200 and /v1/library serves BYTE-IDENTICALLY what it served
# before. So this act costs the mission nothing that this package can see." ⚠️ `G-DRT-b` is NOT expected to
# move: after `24REC-P14` no channel names an act, so its act-driving branch is not reached at all. That
# asymmetry is the builder's HOLE 2 and it is why this unit needs BOTH kinds of mutant.
set -eu
f=cmd/scd/provision_ingest.go

probe='os.Rename(tmpPath, stagePath)'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-drt-a-the-ingested-corpus-is-never-promoted: the anchor '${probe}' occurs ${n} time(s) in" >&2
    echo "    ${f}, expected exactly 1. Re-author this mutant against the current shape." >&2
    exit 1
fi

perl -0pi -e 's{\Qos.Rename(tmpPath, stagePath)\E}{os.Rename(tmpPath, stagePath+".incoming")}' "${f}"

# VERIFY AGAINST CODE. The region read here is handleProvisionIngest's own BODY, from its signature to the
# first line-start `}` — never the whole file (`docs/04` #5: a grep cannot tell code from prose).
body="$(perl -0ne 'print $1 if /(func \(s \*server\) handleProvisionIngest\(.*?\n\})/s' "${f}")"
if [ -z "${body}" ]; then
    echo "g-drt-a-the-ingested-corpus-is-never-promoted: handleProvisionIngest could not be located after" >&2
    echo "    the mutation. Re-author this mutant." >&2
    exit 1
fi
if ! printf '%s' "${body}" | grep -qF -- 'os.Rename(tmpPath, stagePath+".incoming")'; then
    echo "g-drt-a-the-ingested-corpus-is-never-promoted: the promote was not diverted — the handler does" >&2
    echo "    not contain the mutated rename." >&2
    exit 1
fi
if printf '%s' "${body}" | grep -qF -- 'os.Rename(tmpPath, stagePath)'; then
    echo "g-drt-a-the-ingested-corpus-is-never-promoted: the ORIGINAL promote is still in the handler, so" >&2
    echo "    the ingested corpus still becomes the live one and this mutant changes nothing." >&2
    exit 1
fi
# ⭐ AND THE REOPEN MUST STILL BE THERE. Without it the box would serve a closed handle and the arm would
# red on a crash rather than on an act that cost the mission nothing.
if ! printf '%s' "${body}" | grep -qF -- 's.store.Store(newStore)'; then
    echo "g-drt-a-the-ingested-corpus-is-never-promoted: the served-store swap is GONE, so this mutation" >&2
    echo "    would red the arm by breaking the box rather than by removing the destruction." >&2
    exit 1
fi

# ⭐ AND IT MUST BE A BEHAVIOURAL MUTATION, NOT A BROKEN BUILD.
if ! go build -o /dev/null ./cmd/scd >/dev/null 2>&1; then
    echo "g-drt-a-the-ingested-corpus-is-never-promoted: ./cmd/scd does not BUILD after the mutation, so" >&2
    echo "    any red would be a compile failure rather than the destruction being gone." >&2
    go build -o /dev/null ./cmd/scd >&2 || true
    exit 1
fi
