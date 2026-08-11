#!/usr/bin/env sh
# MUTANT (G-RTR-b) — THE 503 GOES BACK TO NAMING A REMEDY THAT RETRACTS NOTHING.
#
# THIS IS THE SHIPPED DEFECT, PUT BACK. `24REC-P13`: both channels closed *"Restore the record or
# re-provision the mission"*, and prover 120 measured, end to end, that an operator who performs the first
# act against a running appliance watches nothing happen — `recordFault` is cleared only by `attestRecord`,
# which runs only where a store BECOMES the served store, so the state is LATCHED for the life of the
# process. The other named act destroys the mission. This restores that sentence at the surface the
# operator's own client reads, and leaves the log line correct.
#
# WHY A REAL PERSON SHIPS IT. It is not a typo — it is nine rounds of this arc's own habit. The refusal is
# already very long (`24REC-P11`'s member adds a whole paragraph of its own), and the shortest sentence that
# still *sounds* actionable is the one that was there before. Every reviewer who reads it will read a
# remedy; nobody reading source can tell that the first act reaches no clearing seam and the second is
# destructive. That is exactly why the verdict must be EXECUTED and never read (`CONTRACT.md` §1's VERDICT
# axis).
#
# WHAT THE ARM MUST DO. `restore` is named, `restart` is not, `re-provision` is destructive — so the
# performable set is [restore the record], the arm performs it against a running box whose cause is thereby
# removed, and the surface must still refuse.
#
# ANCHOR: the code string only. ⚠️ `Restore the record or` occurs TWICE in this file IN COMMENTS (both of
# the builder's paragraphs quote the sentence they replaced) and ZERO times in code, so a post-check on it
# would be a check on prose — `docs/04` #5, and `REVIEW-r90`'s own gotcha. Every probe below is anchored on
# text that only a Go string literal can carry (`"+` continuations, `http.StatusServiceUnavailable)`).
#
# EXPECTED RED: G-RTR-b — "the operator's own client (the /v1/transparency 503 body) / DOING EVERYTHING IT
# NAMES — restore the record — LEAVES THE STATE EXACTLY WHERE IT WAS".
set -eu
f=cmd/scd/main.go

for probe in \
    'the audit trail at once). WHAT ENDS THIS: restore "+' \
    'is no record left to restore.", http.StatusServiceUnavailable)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rtr-b-the-503-reverts-to-the-old-remedy: expected exactly one occurrence of '${probe}'" >&2
        echo "    in ${f}; found ${n}. The 503's remedy clause moved — re-author this mutant against it." >&2
        exit 1
    fi
done
n="$(grep -cF -- 'WHAT ENDS THIS' "${f}" || true)"
if [ "${n}" -ne 2 ]; then
    echo "g-rtr-b-the-503-reverts-to-the-old-remedy: expected TWO remedy clauses in ${f} (the 503's and" >&2
    echo "    publishRecordFault's); found ${n}. This mutant reverts ONE of two on purpose." >&2
    exit 1
fi

# ⚠️ ONE LINE, AND NOT /x. The pattern contains literal spaces; under /x perl would DISCARD them and the
# substitution would silently match nothing — which the post-check below would catch, but as a rot report
# rather than as what it is.
perl -0pi -e 's{WHAT ENDS THIS: restore "\+\n.*?is no record left to restore\.", http\.StatusServiceUnavailable\)}{Restore the record or "+\n\t\t\t\t"re-provision the mission.", http.StatusServiceUnavailable)}s;' "${f}"

# VERIFY AGAINST CODE. Both directions: the old sentence is BACK IN A STRING LITERAL, and exactly one of the
# two remedy clauses survives. A mutant that reverted both would be a different mutant and would not
# distinguish the site from the quantifier.
if ! grep -qF -- '"re-provision the mission.", http.StatusServiceUnavailable)' "${f}"; then
    echo "g-rtr-b-the-503-reverts-to-the-old-remedy: the old remedy was NOT put back into the 503 body." >&2
    exit 1
fi
n="$(grep -cF -- 'WHAT ENDS THIS' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-b-the-503-reverts-to-the-old-remedy: expected exactly ONE remedy clause left after the" >&2
    echo "    mutation (publishRecordFault's); found ${n}. The mutation did not land as written." >&2
    exit 1
fi
if grep -qF -- 'the audit trail at once). WHAT ENDS THIS' "${f}"; then
    echo "g-rtr-b-the-503-reverts-to-the-old-remedy: the 503 still carries the corrected remedy." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-b-the-503-reverts-to-the-old-remedy: ${f} does not parse after the mutation." >&2
    exit 1
fi
