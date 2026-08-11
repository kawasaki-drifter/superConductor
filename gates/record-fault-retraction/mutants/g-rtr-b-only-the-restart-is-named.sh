#!/usr/bin/env sh
# MUTANT (G-RTR-b) — THE RESTORE IS DROPPED FROM BOTH CHANNELS AND ONLY THE RESTART IS NAMED.
#
# ⭐⭐ THIS IS THE DEFECT `24REC-P13` WAS FILED FOR, IN ITS PUREST FORM: an act that is REAL, that the
# operator can perform, that the appliance genuinely runs — AND THAT DOES NOT RETRACT THE STATE. A restart
# over a record still in the state described arrives at the same refusal, because the boot verifier asks the
# same question of the same bytes and gets the same answer. The channel is not lying about what the act IS.
# It is wrong about what the act ACHIEVES, which is the only thing an operator with no terminal cares about.
#
# WHY A REAL PERSON SHIPS IT. "Restore the record" is the awkward half of the sentence — it is the act with
# no button (`24REC-P15`), and an editor tightening a very long refusal down to the one step a field
# operator can actually take would delete it and feel they had improved the message. Nothing in the compiler,
# the linter or any neighbouring gate disagrees. What makes it a defect is not the wording: it is that the
# remaining sequence, performed IN FULL, leaves the surface exactly where it was.
#
# ⚠️ AND IT IS THE MUTANT THAT PROVES THE ARM GRADES THE *SEQUENCE* AND NOT THE *WORD*. A check that merely
# looked for a named act would be green here — an act IS named, and it is drivable, and the appliance really
# does what it says. Only an arm that PERFORMS what the channel names and re-reads the surface can see it.
#
# ⭐⭐ RE-ANCHORED AT `r93` (`REVIEW-r93` §3). This mutant rotted at `c5dc61ba` because it was anchored on a
# fragment of the prose it mutates — `r89`'s law, met by the reviewer's own file, on the one sentence in this
# tree that is guaranteed to keep being rewritten (`24REC-P16` requires it again). The anchor is now THE CALL
# AND NOT THE WORDS: the one `http.Error` whose status is `ServiceUnavailable` and the one `log.Printf` whose
# arguments are `(detected, err)`, each unique in the file, each replaced WHOLE so it cannot half-apply.
#
# EXPECTED RED: G-RTR-b — both channels, "DOING EVERYTHING IT NAMES — restart the appliance — LEAVES THE
# STATE EXACTLY WHERE IT WAS", closing with "THE CAUSE OF THE FAULT WAS NEVER REMOVED".
set -eu
f=cmd/scd/main.go

for probe in 'http.StatusServiceUnavailable)' ', detected, err)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-only-the-restart-is-named: the structural anchor '${probe}' occurs ${n} time(s) in ${f}," >&2
        echo "    expected exactly 1. Re-author this mutant against the current shape." >&2
        exit 1
    fi
done

perl -0pi -e 's{http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\)}{http.Error(w, "this surface is refused because the appliance\x27s append-only record has not come "+\n\t\t\t\t"back attested — the detector\x27s own sentence follows, and IT is what says WHICH: that the "+\n\t\t\t\t"record was read and did not hold, or that it could not be read at all, in which case "+\n\t\t\t\t"nothing was established about the trail either way (24REC-P11): "+\n\t\t\t\t*fault+" — what the system has done cannot be served as fact while the trail is unattested "+\n\t\t\t\t"(docs/01: the record is the memory and the audit trail at once). WHAT ENDS THIS: RESTART the "+\n\t\t\t\t"appliance. This appliance puts the record to the question only where a store BECOMES the store "+\n\t\t\t\t"it serves, so nothing is looked at again until the next start.", http.StatusServiceUnavailable)}s' "${f}"

perl -0pi -e 's{log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\)}{log.Printf("scd: RECORD DOES NOT ATTEST — %s. What the appliance has done can no longer be read as fact; "+\n\t\t"/v1/transparency, /v1/worthalook and the three verbs are REFUSED. WHAT ENDS THIS: RESTART the "+\n\t\t"appliance — this appliance puts the record to the question only where a store BECOMES the store it "+\n\t\t"serves, so nothing is looked at again until the next start: %v", detected, err)}s' "${f}"

# VERIFY AGAINST CODE — and specifically against THE STRINGS THE APPLIANCE PRINTS, never against the file.
# `cmd/scd/main.go`'s COMMENTS quote every remedy sentence this arc has ever had, several times over, so a
# bare `grep restore` on this file is satisfied by a comment and would pass over a mutation that landed
# nowhere. That is the shape that defeated two of the first ten mutants in this tree (`docs/04` #5).
sites="$(perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' "${f}"; perl -0ne 'print $1 if /(log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\))/s' "${f}")"

# BOTH channels must still be emitted, and BOTH must now name the restart. A mutation that landed at one
# site measures the site, not the act set — which is the property this unit is quantified over.
n="$(printf '%s' "${sites}" | grep -ciF -- 'restart' || true)"
if [ "${n}" -ne 2 ]; then
    echo "g-rtr-b-only-the-restart-is-named: 'restart' is named in ${n} of the 2 composed channels, expected 2." >&2
    exit 1
fi
for word in restore 're-provision' reprovision 'provision the mission'
do
    if printf '%s' "${sites}" | grep -qiF -- "${word}"; then
        echo "g-rtr-b-only-the-restart-is-named: the act word '${word}' SURVIVES in a composed channel. This" >&2
        echo "    mutant leaves ONLY the restart; another named act would change which sequence the arm runs." >&2
        exit 1
    fi
done
for probe in 'this surface is refused because' 'RECORD DOES NOT ATTEST'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-only-the-restart-is-named: after the mutation '${probe}' occurs ${n} time(s), expected 1." >&2
        echo "    Both channels must still be emitted; a box that stopped refusing is a different finding." >&2
        exit 1
    fi
done

if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-b-only-the-restart-is-named: ${f} does not parse after the mutation." >&2
    exit 1
fi
