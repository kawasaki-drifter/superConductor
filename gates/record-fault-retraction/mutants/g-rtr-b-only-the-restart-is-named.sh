#!/usr/bin/env sh
# MUTANT (G-RTR-b) — BOTH CHANNELS NAME THE ACT THAT WAS MEASURED WORKING, AND ONLY THAT ACT.
#
# ⭐ THIS IS THE PLAUSIBLE WRONG FIX, AND IT IS THE ONE THE FINDING ITSELF INVITES. Prover 120's measurement
# reads, in one line: *restore ⇒ still 503; a plain reboot ⇒ 200*. The obvious reading is "the restart is
# the remedy, so name the restart" — and that sentence is FALSE for the same reason the old one was, in the
# opposite direction: a restart over a record still in the third state re-runs `attestRecord`, gets the same
# unreadable cell, and publishes the same fault. Neither half alone gets the operator served.
#
# ⭐⭐ IT IS ALSO THE MUTANT THAT PROVES THE ARM'S OWN DESIGN DECISION IS LOAD-BEARING. `CONTRACT.md` §7 says
# the unit of measurement is THE WHOLE INSTRUCTION and not one act at a time — a correction the reviewer made
# to its own first draft, because a per-act rule reds the honest fix. The cost of that decision is that the
# arm no longer grades any single act, and the question it raises is: does anything still stop a channel from
# naming a set that does not work? This is the answer. The sequence is the measurement, so a set whose
# members are individually named and jointly insufficient reds.
#
# WHY A REAL PERSON SHIPS IT. Somebody shortening a very long refusal, keeping "the act that was measured
# working" and dropping the one the box already told the operator about elsewhere. It reads as tightening.
#
# ANCHOR: `WHAT ENDS THIS: restore` at both sites — the corrected clauses, in string literals, and the
# post-check asserts the emitted text no longer carries the `restore` phrase set AT ALL, which is what the
# arm's vocabulary keys on.
#
# EXPECTED RED: G-RTR-b — both channels, "DOING EVERYTHING IT NAMES — restart the appliance — LEAVES THE
# STATE EXACTLY WHERE IT WAS".
set -eu
f=cmd/scd/main.go

for probe in \
    'the audit trail at once). WHAT ENDS THIS: restore "+' \
    'are REFUSED. WHAT ENDS THIS: restore the record, "+'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-only-the-restart-is-named: expected exactly one occurrence of '${probe}' in ${f};" >&2
        echo "    found ${n}. One of the two remedy clauses moved — re-author this mutant." >&2
        exit 1
    fi
done
n="$(grep -cF -- 'no record left to restore' "${f}" || true)"
if [ "${n}" -ne 2 ]; then
    echo "g-rtr-b-only-the-restart-is-named: expected the two remedy tails in ${f}; found ${n}." >&2
    exit 1
fi

# ⚠️ ONE LINE EACH, AND NOT /x — the patterns carry literal spaces that /x would discard.
perl -0pi -e 's{WHAT ENDS THIS: restore "\+\n.*?is no record left to restore\."}{WHAT ENDS THIS: RESTART the appliance."}s; s{WHAT ENDS THIS: restore the record, "\+\n.*?no record left to restore: %v"}{WHAT ENDS THIS: RESTART the appliance: %v"}s;' "${f}"

# VERIFY AGAINST CODE, AND VERIFY THE THING THE ARM ACTUALLY READS. The arm does not read source: it reads
# what the appliance SAID. So the check that matters is that no `restore` phrase survives in either emitted
# sentence — hence the assertion that the corrected clauses are gone in both places, not merely that a new
# one was inserted.
n="$(grep -cF -- 'WHAT ENDS THIS: RESTART the appliance' "${f}" || true)"
if [ "${n}" -ne 2 ]; then
    echo "g-rtr-b-only-the-restart-is-named: expected BOTH channels to name only the restart; found ${n}" >&2
    echo "    of 2 rewritten. A mutation that landed at one site measures the site, not the act set." >&2
    exit 1
fi
if grep -qF -- 'WHAT ENDS THIS: restore' "${f}"; then
    echo "g-rtr-b-only-the-restart-is-named: a remedy clause still names the restore, so the act set under" >&2
    echo "    measurement is not the one this mutant is about." >&2
    exit 1
fi
n="$(grep -cF -- 'no record left to restore' "${f}" || true)"
if [ "${n}" -ne 0 ]; then
    echo "g-rtr-b-only-the-restart-is-named: ${n} remedy tail(s) survive and they carry the phrase" >&2
    echo "    'restore', which is what rtrActs matches on. The mutation did not land as written." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-b-only-the-restart-is-named: ${f} does not parse after the mutation." >&2
    exit 1
fi
