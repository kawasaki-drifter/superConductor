#!/usr/bin/env sh
# MUTANT (G-DRT-a) — THE INGEST ANSWERS 200 AND THE MISSION'S OWN CORPUS GOES ON BEING SERVED.
#
# ⭐⭐ THIS DELETES THE HALF OF THE INSTRUMENT THE WHOLE UNIT RESTS ON. `G-DRT-a` makes two claims and the
# second is load-bearing: the route ANSWERS, and the route DESTROYS. `CONTRACT.md` §4's entire basis for
# treating this act as A ROUTE OF ITS OWN rather than a step in a sequence — and `G-DRT-b`'s right to say
# "THE OPERATOR PAID THE WHOLE PRICE FOR NOTHING" — is that the price is real and this package can SEE it.
# Take the destruction away and the arm must not go on calling the act destructive.
#
# THE MUTATION: the reopen still runs and the staging corpus is still opened, but the served-store pointer
# is not moved, so `/v1/library` keeps answering out of the store the mission's own corpus lives in. The
# route reports `{"ingested":true}` and the appliance serves exactly what it served before. ⚠️ On the
# UNSEALED path this box boots (`knowledge.ReopenUnsealed`) the old store is NOT closed by the reopen, so
# the box stays perfectly healthy under this mutation — which is what makes it a measurement of the
# DESTRUCTION rather than of a crash.
#
# WHY A REAL PERSON SHIPS IT. It is this project's own `24PROV-P1` Q2 defect, verbatim: *"ingested is true
# only next boot"*, the `docs/04` timestamp-lie. It shipped once. Everything that asks "did the ingest
# answer 200?" still passes, and the operator is told their corpus arrived while the box goes on citing the
# old one.
#
# ⚠️ THE SAME EDIT IS `gates/provision-reopen`'s `g-reopen-c`, AND THAT IS DELIBERATE, NOT AN OVERSIGHT.
# That mutant certifies that unit's claim — the reopen TAKES EFFECT without a restart — and it is
# `//go:build livegate`, so it is DEFERRED in every CI pass. This one certifies a different property under
# `-tags gate`: that when this unit calls the act destructive, it has watched something be destroyed. One
# edit can be the deletion of two different guarantees, and each has to be measured where it is claimed.
#
# ⭐ ANCHORED ON THE CALL: the one `s.store.Store(newStore)` in `cmd/scd/provision_ingest.go`, verified
# unique before mutating.
#
# EXPECTED RED: G-DRT-a — "the route answered 200 and /v1/library serves BYTE-IDENTICALLY what it served
# before. So this act costs the mission nothing that this package can see, and CONTRACT.md §4's whole basis
# for treating it as a route of its own rather than a step in a sequence is unmeasured." ⚠️ `G-DRT-b` is NOT
# expected to move: after `24REC-P14` no channel names an act, so its act-driving branch is not reached at
# all. That asymmetry is the builder's HOLE 2 and it is why this unit needs BOTH kinds of mutant.
set -eu
f=cmd/scd/provision_ingest.go

probe='s.store.Store(newStore)'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-drt-a-the-served-store-is-never-swapped: the anchor '${probe}' occurs ${n} time(s) in ${f}," >&2
    echo "    expected exactly 1. Re-author this mutant against the current shape." >&2
    exit 1
fi

perl -0pi -e 's{\Qs.store.Store(newStore)\E}{_ = newStore}' "${f}"

# VERIFY AGAINST CODE. The region read here is handleProvisionIngest's own BODY, from its signature to the
# first line-start `}` — never the whole file (`docs/04` #5: a grep cannot tell code from prose).
body="$(perl -0ne 'print $1 if /(func \(s \*server\) handleProvisionIngest\(.*?\n\})/s' "${f}")"
if [ -z "${body}" ]; then
    echo "g-drt-a-the-served-store-is-never-swapped: handleProvisionIngest could not be located after the" >&2
    echo "    mutation. Re-author this mutant." >&2
    exit 1
fi
if printf '%s' "${body}" | grep -qF -- 's.store.Store('; then
    echo "g-drt-a-the-served-store-is-never-swapped: the served-store swap is STILL in the handler, so the" >&2
    echo "    freshly-ingested corpus still becomes the served one and this mutant changes nothing." >&2
    exit 1
fi
# ⭐ AND THE REOPEN ITSELF MUST STILL RUN. A mutation that removed the reopen would be measuring a route
# that never opened anything — a different (and weaker) defect, and one that would take the box's staging
# path out of the picture entirely.
for want in 's.reopenStore(stagePath)' 's.attestRecord(r.Context(), newStore)'
do
    if ! printf '%s' "${body}" | grep -qF -- "${want}"; then
        echo "g-drt-a-the-served-store-is-never-swapped: the handler no longer contains '${want}', so this" >&2
        echo "    mutation is removing more than the swap. Re-author it." >&2
        exit 1
    fi
done

# ⭐ AND IT MUST BE A BEHAVIOURAL MUTATION, NOT A BROKEN BUILD. A gate that reds because the product does
# not compile has caught a typo, not a defect.
if ! go build -o /dev/null ./cmd/scd >/dev/null 2>&1; then
    echo "g-drt-a-the-served-store-is-never-swapped: ./cmd/scd does not BUILD after the mutation, so any" >&2
    echo "    red would be a compile failure rather than the destruction being gone." >&2
    go build -o /dev/null ./cmd/scd >&2 || true
    exit 1
fi
