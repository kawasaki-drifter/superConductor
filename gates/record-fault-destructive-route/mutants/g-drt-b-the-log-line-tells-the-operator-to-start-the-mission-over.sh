#!/usr/bin/env sh
# MUTANT (G-DRT-b) — THE OPERATOR'S LOG TELLS THEM TO START THE MISSION OVER, AND THE 503 IS LEFT CORRECT.
#
# ⭐⭐ THE DISJOINT HALF OF THE PAIR, MOVING TWO AXES ON PURPOSE (`REVIEW-r88`'s law: a DISJOINT pair
# certifies a "two channels" claim neither half can). Its sibling re-installs the shipped sentence at the
# 503 and matches `re-provision` / `discards what this mission has stored`; this one writes a DIFFERENT act
# at the OTHER channel in a DIFFERENT region of `CONTRACT.md` §4's vocabulary — `start the mission over` and
# `erase the mission`. So the pair measures that BOTH channels are read AND that the phrase list is live as
# a SET rather than at the one phrase the shipped defect happened to use. A list that had rotted down to the
# sibling's two phrases would be GREEN here — and a MISS is this unit's stated failure mode (`CONTRACT.md`
# §8.2), the invisible false green, not the visible false red.
#
# ⚠️ AND IT IS THE PARAPHRASE THE BUILDER NAMED AS THE THING THEY MUST NOT WRITE (`REPORT-24REC-P16` §1.2:
# *"paraphrasing to dodge its vocabulary would be worse than either — it is routing around a gate with a
# thesaurus"*). This mutant is the other side of that: it says the same destructive thing in the other
# words, and the arm must still demand that the act ARRIVE.
#
# WHY A REAL PERSON SHIPS IT. The log line is the ONLY channel on a box with no terminal, and after
# `654f3c4a` it tells the operator what does NOT work and then stops. Writing a plain-English way forward
# there — *start the mission over* — is the single most natural edit anyone makes to this file, and it is
# the `24REC-P14` defect back in the building under another name: the act still does not end the state.
#
# ⭐ ANCHORED ON THE CALL, NEVER ON THE PROSE (`REVIEW-r93` §3): the one `log.Printf` in `cmd/scd/main.go`
# whose arguments are `(detected, err)`, verified unique before mutating and replaced WHOLE.
#
# EXPECTED RED: G-DRT-b — the LOG channel ONLY, "named at: the operator's log … → re-provision the mission",
# then the route driven ALONE on every member and arriving on none. The 503 channel stays SILENT.
set -eu
f=cmd/scd/main.go

for probe in 'http.StatusServiceUnavailable)' ', detected, err)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-drt-b-the-log-line-tells-the-operator-to-start-the-mission-over: the structural anchor" >&2
        echo "    '${probe}' occurs ${n} time(s) in ${f}, expected exactly 1. Re-author this mutant." >&2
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
		"CANNOT BE PUT BACK, START THE MISSION OVER: load a fresh corpus, which will erase the mission this "+
		"box is carrying, and is the way back only when there is no record left to restore: %v", detected, err)
GOEOF

# THE LOG LINE ONLY. The 503 is NOT touched — that is the mutation.
REPL="${repl}" perl -0pi -e 'BEGIN { local $/; open(my $fh, "<", $ENV{REPL}) or die $!; our $r = <$fh>; $r =~ s!\s+\z!!; }
    s{log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\)}{$r}s' "${f}"
rm -f "${repl}"

# VERIFY AGAINST CODE, AND AGAINST THE STRINGS THE APPLIANCE PRINTS — never the file, whose COMMENTS quote
# every sentence this arc has ever had (`docs/04` #5). The two composed calls are read SEPARATELY.
site503="$(perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' "${f}")"
sitelog="$(perl -0ne 'print $1 if /(log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\))/s' "${f}")"

# THE MUTATED CHANNEL NAMES THE ACT, in a region of the vocabulary the sibling does not touch.
for phrase in 'start the mission over' 'erase the mission'
do
    if ! printf '%s' "${sitelog}" | grep -qiF -- "${phrase}"; then
        echo "g-drt-b-the-log-line-tells-the-operator-to-start-the-mission-over: the mutated log line does" >&2
        echo "    not name '${phrase}', so the act this mutant exists to install is not there." >&2
        exit 1
    fi
done
# ⚠️ AND IT MUST NOT SMUGGLE THE SIBLING'S WORDS IN. If it did, this mutant would certify the same phrase
# the sibling does and the pair would measure ONE region of the list twice.
for phrase in 're-provision' 'reprovision' 'discards what this mission has stored'
do
    if printf '%s' "${sitelog}" | grep -qiF -- "${phrase}"; then
        echo "g-drt-b-the-log-line-tells-the-operator-to-start-the-mission-over: the mutated log line also" >&2
        echo "    says '${phrase}', which is the SIBLING mutant's phrase. The pair would then certify one" >&2
        echo "    region of CONTRACT.md §4's list twice and leave this one unmeasured." >&2
        exit 1
    fi
done
# AND IT IS STILL THE RECORD-FAULT LINE.
if ! printf '%s' "${sitelog}" | grep -qF -- 'RECORD DOES NOT ATTEST'; then
    echo "g-drt-b-the-log-line-tells-the-operator-to-start-the-mission-over: the mutated log line is no" >&2
    echo "    longer the record-fault line at all." >&2
    exit 1
fi

# ⭐ AND THE UNMUTATED CHANNEL MUST STILL NAME NOTHING.
for phrase in 're-provision' 'reprovision' 'start the mission over' 'start over' 'erase the mission' 'discards what this mission has stored'
do
    if printf '%s' "${site503}" | grep -qiF -- "${phrase}"; then
        echo "g-drt-b-the-log-line-tells-the-operator-to-start-the-mission-over: the 503 channel already" >&2
        echo "    names '${phrase}'. This mutant corrupts ONE channel and leaves the other correct; if the" >&2
        echo "    503 has moved, the asymmetry it measures is gone and it must be re-authored." >&2
        exit 1
    fi
done

if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-drt-b-the-log-line-tells-the-operator-to-start-the-mission-over: ${f} does not parse after the" >&2
    echo "    mutation." >&2
    exit 1
fi
