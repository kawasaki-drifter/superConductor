#!/usr/bin/env sh
# MUTANT (G-RTR-b) — THE ONLY REMEDY LEFT AT BOTH CHANNELS IS THE ONE THAT COSTS THE MISSION.
#
# ⭐⭐ THIS IS THE MUTANT FOR `CONTRACT.md` §1'S SECOND CLAUSE — *at least one named act works AND DOES NOT
# DESTROY THE MISSION*. Without it the arm would be satisfiable by an appliance that answers every fault
# with "start the mission over": a route that always "works", on a mission that may have nothing whatever
# wrong with it, on the very member (`24REC-P11`'s third state) whose own sentence says NOTHING WAS
# ESTABLISHED ABOUT THE TRAIL EITHER WAY. An appliance that charges the whole mission for an unreadable cell
# is not offering a remedy; it is offering the operator the bill.
#
# WHY A REAL PERSON SHIPS IT. It is the *simplifying* edit. The restore has no button (`24REC-P15`), the
# restart alone does not retract, and re-provision is the one act the operator can actually reach from the
# UI — so cutting the sentence down to the act that always terminates reads like removing dead advice. The
# cost is invisible at the keyboard and total in the field.
#
# ⚠️ ITS BUCKETING IS THE POINT, NOT ITS VOCABULARY. `rtrActs` marks re-provision `destructive`, and this
# mutant is what makes that flag load-bearing rather than decorative: flip it and this mutant goes green.
# ⚠️ AND IT IS DELIBERATELY *NOT* GRADED ON WHETHER RE-PROVISION ARRIVES — that is
# `gates/record-fault-destructive-route`'s universal, and `24REC-P14` is the row. Here the act is excluded
# BEFORE the sequence is built, so this mutant reds whether or not the route works.
#
# ⭐⭐ RE-ANCHORED AT `r93` (`REVIEW-r93` §3). Rotted at `c5dc61ba`, anchored on the prose it mutates —
# `r89`'s law, met by the reviewer's own file. The anchor is now the CALL: the one `http.Error` whose status
# is `ServiceUnavailable` and the one `log.Printf` whose arguments are `(detected, err)`.
#
# EXPECTED RED: G-RTR-b — both channels, "NAMES NO ACT THAT THIS UNIT CAN PERFORM WITHOUT DESTROYING THE
# MISSION. It offers re-provision the mission — DESTRUCTIVE against a mission that may have nothing wrong
# with it".
set -eu
f=cmd/scd/main.go

for probe in 'http.StatusServiceUnavailable)' ', detected, err)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: the structural anchor '${probe}' occurs" >&2
        echo "    ${n} time(s) in ${f}, expected exactly 1. Re-author this mutant against the current shape." >&2
        exit 1
    fi
done

perl -0pi -e 's{http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\)}{http.Error(w, "this surface is refused because the appliance\x27s append-only record has not come "+\n\t\t\t\t"back attested — the detector\x27s own sentence follows, and IT is what says WHICH: that the "+\n\t\t\t\t"record was read and did not hold, or that it could not be read at all, in which case "+\n\t\t\t\t"nothing was established about the trail either way (24REC-P11): "+\n\t\t\t\t*fault+" — what the system has done cannot be served as fact while the trail is unattested "+\n\t\t\t\t"(docs/01: the record is the memory and the audit trail at once). WHAT ENDS THIS: re-provision "+\n\t\t\t\t"the mission — that discards what this mission has stored, and it is the way back.", http.StatusServiceUnavailable)}s' "${f}"

perl -0pi -e 's{log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\)}{log.Printf("scd: RECORD DOES NOT ATTEST — %s. What the appliance has done can no longer be read as fact; "+\n\t\t"/v1/transparency, /v1/worthalook and the three verbs are REFUSED. WHAT ENDS THIS: re-provision the "+\n\t\t"mission — that discards what this mission has stored, and it is the way back: %v", detected, err)}s' "${f}"

# VERIFY AGAINST CODE, AND AGAINST THE STRINGS THE APPLIANCE PRINTS — never the file, whose COMMENTS quote
# every remedy sentence this arc has ever had (`docs/04` #5).
sites="$(perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' "${f}"; perl -0ne 'print $1 if /(log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\))/s' "${f}")"

n="$(printf '%s' "${sites}" | grep -ciF -- 're-provision' || true)"
if [ "${n}" -ne 2 ]; then
    echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: 're-provision' is named in ${n} of the 2" >&2
    echo "    composed channels, expected 2. A mutation that landed at one site measures the site." >&2
    exit 1
fi
for word in restore restart reboot 'power-cycle'
do
    if printf '%s' "${sites}" | grep -qiF -- "${word}"; then
        echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: the non-destructive act word '${word}'" >&2
        echo "    SURVIVES in a composed channel, so the destructive act is not the ONLY one left and the" >&2
        echo "    arm would grade a sequence instead." >&2
        exit 1
    fi
done
for probe in 'this surface is refused because' 'RECORD DOES NOT ATTEST'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: after the mutation '${probe}' occurs ${n}" >&2
        echo "    time(s), expected 1. Both channels must still be emitted." >&2
        exit 1
    fi
done

if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: ${f} does not parse after the mutation." >&2
    exit 1
fi
