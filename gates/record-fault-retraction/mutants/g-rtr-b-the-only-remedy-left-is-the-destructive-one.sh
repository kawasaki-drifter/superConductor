#!/usr/bin/env sh
# MUTANT (G-RTR-b) — THE ONLY ACT EITHER CHANNEL NAMES IS THE ONE THAT DESTROYS THE MISSION.
#
# ⭐ THIS IS §1'S SECOND CONJUNCT, AND NOTHING ELSE IN THIS UNIT GRADES IT. The property is not *"name an act
# that retracts"* — it is *"name at least one that retracts AND DOES NOT DESTROY THE MISSION"*. Every other
# mutant here fails a channel on the first half. This one satisfies it and fails on the second: `re-provision`
# is the one named act that genuinely reaches a clearing seam (`G-RTR-a`'s census: `provision_ingest.go:201`),
# so a unit that graded retraction alone would call this appliance CORRECT.
#
# WHY A REAL PERSON SHIPS IT, AND WHY IT IS NOT A STRAW MAN. `REPORT-24REC-P13` HOLE 2 is the builder arguing,
# in its own report, that *"restore the record"* may be an act with NO MEANS on a real box: there is no
# backup, export or record-repair facility anywhere in the product, and for `24REC-P11`'s member the cell is
# unreadable, so there is nothing to read back. The honest-looking conclusion from that argument is to stop
# naming an act the operator cannot perform — which leaves exactly this sentence. The appliance would then be
# telling an operator that the way out of *"nothing was established about the trail either way"* is to discard
# the mission. ⚠️ It is also `24SPILL-P29`'s defect returning: a refusal naming two acts, neither of which
# returns the mission, fixed there by giving the box a third act it can actually perform.
#
# ANCHOR: the two corrected clauses. The post-check asserts the emitted text carries NEITHER the `restore` nor
# the `restart` phrase set, because those are what the arm's vocabulary matches on — a mutation that left
# either would be measuring a different act set.
#
# EXPECTED RED: G-RTR-b — both channels, "NAMES NO ACT THAT THIS UNIT CAN PERFORM WITHOUT DESTROYING THE
# MISSION. It offers re-provision the mission — DESTRUCTIVE against a mission that may have nothing wrong
# with it".
set -eu
f=cmd/scd/main.go

for probe in \
    'the audit trail at once). WHAT ENDS THIS: restore "+' \
    'are REFUSED. WHAT ENDS THIS: restore the record, "+'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: expected exactly one occurrence of" >&2
        echo "    '${probe}' in ${f}; found ${n}. Re-author this mutant." >&2
        exit 1
    fi
done

# ⚠️ ONE LINE EACH, AND NOT /x — the patterns carry literal spaces that /x would discard.
perl -0pi -e 's{WHAT ENDS THIS: restore "\+\n.*?is no record left to restore\."}{WHAT ENDS THIS: re-provision the mission."}s; s{WHAT ENDS THIS: restore the record, "\+\n.*?no record left to restore: %v"}{WHAT ENDS THIS: re-provision the mission: %v"}s;' "${f}"

# VERIFY AGAINST CODE, AND AGAINST WHAT THE ARM READS. The destructive act must be the ONLY one named at
# either site, so both surviving phrase sets are checked for absence rather than the insertion being checked
# for presence alone.
n="$(grep -cF -- 'WHAT ENDS THIS: re-provision the mission' "${f}" || true)"
if [ "${n}" -ne 2 ]; then
    echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: expected BOTH channels rewritten; found" >&2
    echo "    ${n} of 2. A mutation that landed at one site measures the site, not the act set." >&2
    exit 1
fi
if grep -qF -- 'WHAT ENDS THIS: restore' "${f}"; then
    echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: a remedy clause still names the restore." >&2
    exit 1
fi
n="$(grep -cF -- 'no record left to restore' "${f}" || true)"
if [ "${n}" -ne 0 ]; then
    echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: ${n} remedy tail(s) survive carrying the" >&2
    echo "    phrase 'restore', which the arm's vocabulary matches on." >&2
    exit 1
fi
if grep -qF -- 'RESTART the appliance' "${f}"; then
    echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: a remedy clause still names the restart, so" >&2
    echo "    the channel would offer a non-destructive act and this mutant would grade nothing." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-b-the-only-remedy-left-is-the-destructive-one: ${f} does not parse after the mutation." >&2
    exit 1
fi
