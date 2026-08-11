#!/usr/bin/env sh
# MUTANT (G-RTR-b) — THE REMEDY IS DELETED FROM BOTH CHANNELS. SILENCE IS THE FAILURE.
#
# ⭐⭐ THIS IS THE MUTANT THAT MAKES `CONTRACT.md` §4'S DESIGN DECISION A MEASUREMENT RATHER THAN AN ARGUMENT.
# §4 chose a list of acts to LOOK FOR over a list of words to FORBID, and the stated reason is `114`'s law:
# *"does not contain X"* is satisfied by DELETING the sentence. That is not hypothetical in this tree — it is
# measured. `gates/record-fault-readers` §8.5 is the instance: its property went `ok 2.376s` at `r90` with
# the constant it grades DELETED OUTRIGHT. So the question asked of THIS unit is whether it inherits that
# hole one clause over, and this mutant is the answer: here, saying nothing REDS.
#
# WHAT IS DELETED. Both remedy clauses, in full, at both composing sites. What remains is a refusal that
# states the finding correctly and tells the operator nothing they can do — on a box with no terminal
# (`docs/00` §5), which is the whole reason the sentence is the deliverable.
#
# WHY A REAL PERSON SHIPS IT. The 503 body is now enormous: `24REC-P11`'s member contributes a paragraph, the
# detector contributes another, and the remedy contributes a third. Trimming the tail of a message nobody has
# ever complained about is a normal Tuesday, and no compiler, linter or neighbouring gate says a word.
# `24SPILL-P46`'s law generalises it: a property phrased as an absence passes vacuously the day the text goes.
#
# ⚠️ IT ALSO PROVES THE PHRASE SETS ARE NOT SATISFIED BY THE REST OF THE CHANNEL. The log channel is the WHOLE
# of `.run/scd.log`, so if any other line the daemon prints at boot happened to carry `restart` or `restore`,
# the vocabulary would be satisfied by something that is not a remedy at all. Under this mutation the log
# channel must read as naming NO act — which is that assumption, measured. (Its converse is not gated; see
# REVIEW §4.)
#
# ⭐⭐ RE-ANCHORED AT `r93`, AND THE RE-ANCHORING IS THE POINT (`REVIEW-r93` §3). This mutant and its four
# siblings ROTTED at `c5dc61ba`, because every one of them was anchored on A FRAGMENT OF THE PROSE IT
# MUTATES — `r89`'s law, met by the reviewer's own file. The sentence is the deliverable of this whole arc,
# it has been rewritten four times in eleven rounds, and `24REC-P16` requires it to be rewritten again. So
# the anchor is now THE CALL AND NOT THE WORDS: the one `http.Error` in this file whose status is
# `ServiceUnavailable`, and the one `log.Printf` whose arguments are `(detected, err)`. Both are unique,
# both are code, and neither is anything an editor of the prose would touch. The mutation REPLACES THE WHOLE
# COMPOSED STRING at each site, so it cannot half-apply.
#
# EXPECTED RED: G-RTR-b — both channels, "NAMES NO ACT AT ALL — an operator with no terminal is refused and
# told nothing they can do about it".
set -eu
f=cmd/scd/main.go

# THE ANCHORS ARE STRUCTURAL AND MUST BE UNIQUE. If either stops being so, the substitution below could land
# somewhere else entirely, and a mutant that mutated the wrong site measures the wrong thing.
for probe in 'http.StatusServiceUnavailable)' ', detected, err)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-the-remedy-clause-is-dropped: the structural anchor '${probe}' occurs ${n} time(s) in" >&2
        echo "    ${f}, expected exactly 1. Re-author this mutant against the current shape." >&2
        exit 1
    fi
done

# THE 503, WHOLE. The tempered pattern takes the CLOSEST preceding `http.Error(`, so the replacement cannot
# swallow an earlier call. `*fault` is kept: the detector's own sentence is 24REC-P11's member distinction
# and deleting it would be a different mutant (and would red gates/record-fault-readers, not this arm).
perl -0pi -e 's{http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\)}{http.Error(w, "this surface is refused because the appliance\x27s append-only record has not come "+\n\t\t\t\t"back attested — the detector\x27s own sentence follows, and IT is what says WHICH: that the "+\n\t\t\t\t"record was read and did not hold, or that it could not be read at all, in which case "+\n\t\t\t\t"nothing was established about the trail either way (24REC-P11): "+\n\t\t\t\t*fault+" — what the system has done cannot be served as fact while the trail is unattested "+\n\t\t\t\t"(docs/01: the record is the memory and the audit trail at once).", http.StatusServiceUnavailable)}s' "${f}"

# THE LOG LINE, WHOLE.
perl -0pi -e 's{log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\)}{log.Printf("scd: RECORD DOES NOT ATTEST — %s. What the appliance has done can no longer be read as fact; "+\n\t\t"/v1/transparency, /v1/worthalook and the three verbs are REFUSED: %v", detected, err)}s' "${f}"

# VERIFY AGAINST CODE. Not "the clause is gone" alone — that is satisfiable by a mutation that deleted the
# whole call — but that BOTH sentences still EXIST and still say what they found, and that NO act word
# survives at either site. A refusal that stopped being emitted would red this arm for the wrong reason (the
# box would not refuse at all, and the arm would report INCONCLUSIVE rather than the failure this is about).
for probe in 'http.StatusServiceUnavailable)' ', detected, err)' 'this surface is refused because' 'RECORD DOES NOT ATTEST'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-the-remedy-clause-is-dropped: after the mutation '${probe}' occurs ${n} time(s), expected" >&2
        echo "    1. The two channels must still be emitted, minus their remedy." >&2
        exit 1
    fi
done

# ⚠️ THE ACT WORDS ARE CHECKED IN THE STRINGS THE APPLIANCE PRINTS, NOT IN THE FILE. `cmd/scd/main.go`'s
# COMMENTS quote every remedy sentence this arc has ever had, several times over — a bare `grep restore` on
# this file is satisfied by a comment and would pass over a mutation that landed nowhere. That is the shape
# that defeated two of the first ten mutants in this tree (`docs/04` #5). So the check reads the two
# REPLACED CALLS ONLY.
sites="$(perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' "${f}"; perl -0ne 'print $1 if /(log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\))/s' "${f}")"
for word in restore restart reboot 'power-cycle' 're-provision' reprovision 'provision the mission'
do
    if printf '%s' "${sites}" | grep -qiF -- "${word}"; then
        echo "g-rtr-b-the-remedy-clause-is-dropped: the act word '${word}' SURVIVES in one of the two composed" >&2
        echo "    channels. This mutant deletes the remedy; a channel that still names an act is not the" >&2
        echo "    silence it grades." >&2
        exit 1
    fi
done

if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-b-the-remedy-clause-is-dropped: ${f} does not parse after the mutation." >&2
    exit 1
fi
