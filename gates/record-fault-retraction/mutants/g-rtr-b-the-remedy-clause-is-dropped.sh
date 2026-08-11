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
# EXPECTED RED: G-RTR-b — both channels, "NAMES NO ACT AT ALL — an operator with no terminal is refused and
# told nothing they can do about it".
set -eu
f=cmd/scd/main.go

for probe in \
    'the audit trail at once). WHAT ENDS THIS: restore "+' \
    'are REFUSED. WHAT ENDS THIS: restore the record, "+' \
    'is no record left to restore.", http.StatusServiceUnavailable)' \
    'no record left to restore: %v", detected, err)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-the-remedy-clause-is-dropped: expected exactly one occurrence of '${probe}' in ${f};" >&2
        echo "    found ${n}. A remedy clause moved — re-author this mutant against the current shape." >&2
        exit 1
    fi
done

# ⚠️ ONE LINE EACH, AND NOT /x — the patterns carry literal spaces that /x would discard. The leading space
# is consumed so the sentence before the deletion ends cleanly at its full stop.
perl -0pi -e 's{ WHAT ENDS THIS: restore "\+\n.*?is no record left to restore\."}{"}s; s{\. WHAT ENDS THIS: restore the record, "\+\n.*?no record left to restore: %v"}{: %v"}s;' "${f}"

# VERIFY AGAINST CODE. Not "the clause is gone" alone — that is satisfiable by a mutation that deleted the
# whole call — but that BOTH sentences still exist, still say what they found, and end where this mutant
# says they end. A refusal that stopped being emitted would red this arm for the wrong reason (the box would
# not refuse at all, and the arm would report INCONCLUSIVE rather than the failure this mutant is about).
if grep -qF -- 'WHAT ENDS THIS' "${f}"; then
    echo "g-rtr-b-the-remedy-clause-is-dropped: a remedy clause survives in ${f}; the deletion did not land" >&2
    echo "    at both sites." >&2
    exit 1
fi
if ! grep -qF -- 'the audit trail at once).", http.StatusServiceUnavailable)' "${f}"; then
    echo "g-rtr-b-the-remedy-clause-is-dropped: the 503 body is not intact-minus-the-remedy. If the whole" >&2
    echo "    refusal went, this arm reds because the box stopped refusing — a different finding." >&2
    exit 1
fi
if ! grep -qF -- 'are REFUSED: %v", detected, err)' "${f}"; then
    echo "g-rtr-b-the-remedy-clause-is-dropped: the log line is not intact-minus-the-remedy." >&2
    exit 1
fi
n="$(grep -cF -- 'no record left to restore' "${f}" || true)"
if [ "${n}" -ne 0 ]; then
    echo "g-rtr-b-the-remedy-clause-is-dropped: ${n} remedy tail(s) survive, and they carry the phrase" >&2
    echo "    'restore' that the arm's vocabulary matches on." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-b-the-remedy-clause-is-dropped: ${f} does not parse after the mutation." >&2
    exit 1
fi
