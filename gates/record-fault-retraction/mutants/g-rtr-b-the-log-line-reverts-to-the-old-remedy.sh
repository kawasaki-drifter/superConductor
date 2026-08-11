#!/usr/bin/env sh
# MUTANT (G-RTR-b) — THE LOG LINE REVERTS TO THE PRE-`24REC-P13` REMEDY, AND THE 503 IS LEFT CORRECT.
#
# ⭐⭐ THE MIRROR OF `g-rtr-b-the-503-reverts-to-the-old-remedy`, AND THE PAIR IS THE MEASUREMENT. A single
# mutant that corrupts one channel proves the arm reads THAT channel; only a DISJOINT PAIR proves it reads
# BOTH INDEPENDENTLY (`REVIEW-r88`'s law: a disjoint mutant pair certifies a "two channels" claim neither
# half can). Take either one alone and an arm that read the 503 twice, or the log twice, would still pass.
#
# ⚠️ AND THIS IS THE HALF THAT MATTERS MOST ON THE APPLIANCE AS BUILT. `docs/00` §5: there is no terminal,
# ever. The 503 reaches a client; the log line is the channel an operator has when nothing will answer. An
# arc that fixed the HTTP body and left the log saying the old thing would be wrong in exactly the place it
# is hardest to notice, and `24REC-P10`/`24REC-P13` are both instances of the same site-shaped mistake.
#
# WHAT IS INSTALLED IS NOT AN INVENTION. It is what this file actually printed before `1837becb`, verbatim:
# *"REFUSED until the record is restored or the mission re-provisioned"* — a DISJUNCTION whose alternative
# costs the mission, naming no restart, so an operator who does everything it says has repaired the store
# underneath a process that will not look at it again until the next start.
#
# ⭐⭐ RE-ANCHORED AT `r93` (`REVIEW-r93` §3). Rotted at `c5dc61ba`, anchored on the prose it replaces —
# `r89`'s law, met by the reviewer's own file. The anchor is now the CALL: the one `log.Printf` in this file
# whose arguments are `(detected, err)`, replaced WHOLE.
#
# EXPECTED RED: G-RTR-b — the log channel only, "DOING EVERYTHING IT NAMES — restore the record — LEAVES THE
# STATE EXACTLY WHERE IT WAS", "with the cause of the fault removed". The 503 channel stays green.
set -eu
f=cmd/scd/main.go

for probe in 'http.StatusServiceUnavailable)' ', detected, err)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: the structural anchor '${probe}' occurs ${n}" >&2
        echo "    time(s) in ${f}, expected exactly 1. Re-author this mutant against the current shape." >&2
        exit 1
    fi
done

# THE LOG LINE ONLY. The 503 is NOT touched — that is the mutation.
perl -0pi -e 's{log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\)}{log.Printf("scd: RECORD DOES NOT ATTEST — %s. What the appliance has done can no longer be read as fact; "+\n\t\t"/v1/transparency, /v1/worthalook and the three verbs are REFUSED until the record is restored or the "+\n\t\t"mission re-provisioned: %v", detected, err)}s' "${f}"

# VERIFY AGAINST CODE, AND AGAINST THE STRINGS THE APPLIANCE PRINTS — never the file, whose COMMENTS quote
# every remedy sentence this arc has ever had (`docs/04` #5). The two sites are read SEPARATELY, because the
# mutation is precisely that they now disagree.
site503="$(perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' "${f}")"
sitelog="$(perl -0ne 'print $1 if /(log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\))/s' "${f}")"

# THE MUTATED CHANNEL: names the restore and the destructive act, and NO restart.
for word in restore 're-provision'
do
    if ! printf '%s' "${sitelog}" | grep -qiF -- "${word}"; then
        echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: the reverted log line does not name '${word}'." >&2
        exit 1
    fi
done
for word in restart reboot 'power-cycle'
do
    if printf '%s' "${sitelog}" | grep -qiF -- "${word}"; then
        echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: the reverted log line still names '${word}', so" >&2
        echo "    it is not the pre-24REC-P13 sentence and the sequence the arm runs would be the fixed one." >&2
        exit 1
    fi
done

# ⭐ THE UNMUTATED CHANNEL MUST STILL BE RIGHT — a red at BOTH channels is a different and weaker
# measurement than a red at exactly the one that moved.
for word in restore restart
do
    if ! printf '%s' "${site503}" | grep -qiF -- "${word}"; then
        echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: the 503 channel no longer names '${word}'. This" >&2
        echo "    mutant corrupts ONE channel and leaves the other correct; if the 503 has moved, the" >&2
        echo "    asymmetry this measures is gone and the mutant must be re-authored." >&2
        exit 1
    fi
done

if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: ${f} does not parse after the mutation." >&2
    exit 1
fi
