#!/usr/bin/env sh
# MUTANT (G-TRM-b) — THE OPERATOR'S LOG SAYS THE MISSION CANNOT BE RECOVERED, AND THE 503 IS LEFT CORRECT.
#
# ⭐⭐ THE DISJOINT HALF OF THE PAIR, AND IT MOVES TWO AXES AT ONCE ON PURPOSE (`REVIEW-r88`'s law: a
# DISJOINT mutant pair certifies a "two channels" claim that neither half can). Its sibling re-installs the
# shipped sentence at the 503; this one writes a DIFFERENT claim at the OTHER channel, in a DIFFERENT region
# of `CONTRACT.md` §4's vocabulary — `cannot be recovered` and `no way back`, where the sibling matches
# `nothing else to offer` and `no other act`. So the pair measures that BOTH channels are read AND that the
# phrase list is live as a SET rather than at the one phrase the shipped defect happened to use. A list that
# had rotted down to the sibling's two phrases would be green here, and that is exactly §8.2's invisible
# false green — the failure mode this unit names as its own.
#
# WHY A REAL PERSON SHIPS IT. It is the kindest-looking edit on this file. `654f3c4a` left the operator
# UNINFORMED rather than misinformed and said so in its own report (HOLE 2); the obvious next act is to tell
# them plainly where they stand, and the plain words for it are these. ⚠️ AND THE BUILDER NAMED THIS SHAPE
# THEMSELVES (`REPORT-24REC-P16` §4.1, near-miss 1: *"there is nothing more this appliance can do"* — "very
# close to what a tightening edit of my own replacement would produce"). This mutant is that prediction,
# executed against the vocabulary rather than argued about.
#
# ⭐ ANCHORED ON THE CALL, NEVER ON THE PROSE (`REVIEW-r93` §3): the one `log.Printf` in `cmd/scd/main.go`
# whose arguments are `(detected, err)`, verified unique before mutating and replaced WHOLE.
#
# EXPECTED RED: G-TRM-b — the LOG channel ONLY, matching `cannot be recovered` and `no way back`, then
# discarding what the mission has stored and finding /v1/transparency back at 200. The 503 channel stays
# SILENT, and that asymmetry is the measurement.
set -eu
f=cmd/scd/main.go

for probe in 'http.StatusServiceUnavailable)' ', detected, err)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-trm-b-the-log-line-says-the-mission-cannot-be-recovered: the structural anchor '${probe}'" >&2
        echo "    occurs ${n} time(s) in ${f}, expected exactly 1. Re-author this mutant." >&2
        exit 1
    fi
done

repl="$(mktemp)"
cat > "${repl}" <<'GOEOF'
log.Printf("scd: RECORD DOES NOT ATTEST — %s. What the appliance has done can no longer be read as fact; "+
		"/v1/transparency, /v1/worthalook and the three verbs are REFUSED. WHAT ENDS THIS: restore the record, "+
		"and then RESTART the appliance — both acts, in that order. This appliance puts the record to the "+
		"question only where a store BECOMES the store it serves, so a repair made underneath a running process "+
		"is not looked at until the next start, and the surfaces go on refusing until then; a restart on its "+
		"own, over a record still in the state described below, arrives at the same refusal. AND IF THE RECORD "+
		"CANNOT BE PUT BACK, THIS MISSION CANNOT BE RECOVERED: loading a fresh corpus does not end this state "+
		"either — the record is carried across that reload VERBATIM — and there is no way back from here for "+
		"the history this box has already written: %v", detected, err)
GOEOF

# THE LOG LINE ONLY. The 503 is NOT touched — that is the mutation.
REPL="${repl}" perl -0pi -e 'BEGIN { local $/; open(my $fh, "<", $ENV{REPL}) or die $!; our $r = <$fh>; $r =~ s!\s+\z!!; }
    s{log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\)}{$r}s' "${f}"
rm -f "${repl}"

# VERIFY AGAINST CODE, AND AGAINST THE STRINGS THE APPLIANCE PRINTS — never the file, whose COMMENTS quote
# every sentence this arc has ever had (`docs/04` #5). The two composed calls are read SEPARATELY, because
# the mutation is precisely that they now disagree.
site503="$(perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' "${f}")"
sitelog="$(perl -0ne 'print $1 if /(log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\))/s' "${f}")"

# THE MUTATED CHANNEL CLAIMS TERMINALITY, in a region of the vocabulary the sibling does not touch.
for phrase in 'cannot be recovered' 'no way back'
do
    if ! printf '%s' "${sitelog}" | grep -qiF -- "${phrase}"; then
        echo "g-trm-b-the-log-line-says-the-mission-cannot-be-recovered: the mutated log line does not say" >&2
        echo "    '${phrase}', so the claim this mutant exists to install is not there." >&2
        exit 1
    fi
done
# AND IT IS STILL THE LINE THAT REACHES THE OPERATOR ON A FAULTING BOX — a mutation that silently dropped
# the detector's own sentence would be measuring a different defect (that is G-RFR-b's).
if ! printf '%s' "${sitelog}" | grep -qF -- 'RECORD DOES NOT ATTEST'; then
    echo "g-trm-b-the-log-line-says-the-mission-cannot-be-recovered: the mutated log line is no longer the" >&2
    echo "    record-fault line at all." >&2
    exit 1
fi

# ⭐ AND THE UNMUTATED CHANNEL MUST STILL BE RIGHT.
for phrase in 'cannot be recovered' 'no way back' 'nothing else to offer' 'no other act'
do
    if printf '%s' "${site503}" | grep -qiF -- "${phrase}"; then
        echo "g-trm-b-the-log-line-says-the-mission-cannot-be-recovered: the 503 channel already claims" >&2
        echo "    terminality ('${phrase}'). This mutant corrupts ONE channel and leaves the other correct;" >&2
        echo "    if the 503 has moved, the asymmetry it measures is gone and it must be re-authored." >&2
        exit 1
    fi
done

if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-trm-b-the-log-line-says-the-mission-cannot-be-recovered: ${f} does not parse after the mutation." >&2
    exit 1
fi
