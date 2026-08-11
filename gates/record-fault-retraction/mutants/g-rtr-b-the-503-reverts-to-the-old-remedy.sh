#!/usr/bin/env sh
# MUTANT (G-RTR-b) — THE 503 REVERTS TO THE PRE-`24REC-P13` REMEDY, AND THE LOG LINE IS LEFT CORRECT.
#
# ⭐⭐ THIS IS THE MUTANT FOR THE QUANTIFIER, AND THE QUANTIFIER IS THE WHOLE PROPERTY. This arc has now
# fixed a sentence at the site in front of it FOUR times — `24REC-P10`, `H-b88-1`, `24REC-P12`, `24REC-P13` —
# and each time the other channel was found later saying the old thing. So the arm is quantified over THE
# PLACES THE APPLIANCE SPEAKS, not over the sentence someone happened to be editing, and this mutant is what
# makes that a measurement: it corrupts ONE channel and leaves the other exactly right. An arm that graded
# "the appliance names a working remedy" would be GREEN here, because one channel does.
#
# WHAT IS INSTALLED IS NOT AN INVENTION. It is the sentence this file actually shipped before `1837becb`,
# verbatim: *"Restore the record or re-provision the mission."* A DISJUNCTION, offering as an alternative the
# act that costs the mission, and naming no restart — so an operator who does exactly what it says has
# restored the record underneath a running process that will not look at it again until the next start.
#
# WHY A REAL PERSON SHIPS IT. Reverts are ordinary. The fixed sentence is long and the old one is short, and
# a merge that resolves in favour of the shorter side, or a cherry-pick that misses one of the two sites,
# produces exactly this file. Nothing about it looks like a regression at the diff.
#
# ⭐⭐ RE-ANCHORED AT `r93` (`REVIEW-r93` §3). Rotted at `c5dc61ba` because it was anchored on a fragment of
# the prose it replaces — `r89`'s law, met by the reviewer's own file. The anchor is now the CALL: the one
# `http.Error` in this file whose status is `ServiceUnavailable`, replaced WHOLE.
#
# EXPECTED RED: G-RTR-b — the 503 channel only, "DOING EVERYTHING IT NAMES — restore the record — LEAVES THE
# STATE EXACTLY WHERE IT WAS", "with the cause of the fault removed". The log channel stays green, and that
# asymmetry is the mutant's whole point.
set -eu
f=cmd/scd/main.go

for probe in 'http.StatusServiceUnavailable)' ', detected, err)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-the-503-reverts-to-the-old-remedy: the structural anchor '${probe}' occurs ${n} time(s)" >&2
        echo "    in ${f}, expected exactly 1. Re-author this mutant against the current shape." >&2
        exit 1
    fi
done

# THE 503 ONLY. The log line is NOT touched — that is the mutation.
perl -0pi -e 's{http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\)}{http.Error(w, "this surface is refused because the appliance\x27s append-only record has not come "+\n\t\t\t\t"back attested — the detector\x27s own sentence follows, and IT is what says WHICH: that the "+\n\t\t\t\t"record was read and did not hold, or that it could not be read at all, in which case "+\n\t\t\t\t"nothing was established about the trail either way (24REC-P11): "+\n\t\t\t\t*fault+" — what the system has done cannot be served as fact while the trail is unattested "+\n\t\t\t\t"(docs/01: the record is the memory and the audit trail at once). Restore the record or "+\n\t\t\t\t"re-provision the mission.", http.StatusServiceUnavailable)}s' "${f}"

# VERIFY AGAINST CODE, AND AGAINST THE STRINGS THE APPLIANCE PRINTS — never the file, whose COMMENTS quote
# every remedy sentence this arc has ever had (`docs/04` #5). The two sites are read SEPARATELY here,
# because the mutation is precisely that they now disagree.
site503="$(perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' "${f}")"
sitelog="$(perl -0ne 'print $1 if /(log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\))/s' "${f}")"

# THE MUTATED CHANNEL: names the restore and the destructive act, and NO restart.
for word in restore 're-provision'
do
    if ! printf '%s' "${site503}" | grep -qiF -- "${word}"; then
        echo "g-rtr-b-the-503-reverts-to-the-old-remedy: the reverted 503 does not name '${word}'." >&2
        exit 1
    fi
done
for word in restart reboot 'power-cycle'
do
    if printf '%s' "${site503}" | grep -qiF -- "${word}"; then
        echo "g-rtr-b-the-503-reverts-to-the-old-remedy: the reverted 503 still names '${word}', so it is not" >&2
        echo "    the pre-24REC-P13 sentence and the sequence the arm runs would be the fixed one." >&2
        exit 1
    fi
done

# ⭐ THE UNMUTATED CHANNEL MUST STILL BE RIGHT. Without this the mutant could pass for the wrong reason —
# a red at BOTH channels is a different (and weaker) measurement than a red at exactly the one that moved.
for word in restore restart
do
    if ! printf '%s' "${sitelog}" | grep -qiF -- "${word}"; then
        echo "g-rtr-b-the-503-reverts-to-the-old-remedy: the LOG channel no longer names '${word}'. This" >&2
        echo "    mutant corrupts ONE channel and leaves the other correct; if the log line has moved, the" >&2
        echo "    asymmetry this measures is gone and the mutant must be re-authored." >&2
        exit 1
    fi
done

if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-b-the-503-reverts-to-the-old-remedy: ${f} does not parse after the mutation." >&2
    exit 1
fi
