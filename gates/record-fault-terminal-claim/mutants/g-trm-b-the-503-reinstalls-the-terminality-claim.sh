#!/usr/bin/env sh
# MUTANT (G-TRM-b) — THE 503 TELLS THE OPERATOR THE STATE IS TERMINAL AGAIN, AND THE LOG LINE IS LEFT
# CORRECT.
#
# ⭐⭐ THIS IS THE MUTANT `REPORT-24REC-P16` §4.2 ASKED FOR, AND IT IS ASKED FOR BECAUSE THE FIX MADE THIS
# ARM'S GREEN A GREEN ABOUT AN EMPTY SET. `24REC-P16` discharged by CEASING TO ASSERT, so no member
# publishes a claim, so the arm's act-driving branch is not reached on any of them and NOTHING measures the
# vocabulary any more (the builder's HOLE 1, in their own words). This mutant buys that back: it re-installs
# a claim in words `CONTRACT.md` §4 holds, which forces the whole path — match, drive the act, count the
# cost, contradict the claim — to run for its verdict.
#
# WHAT IS INSTALLED IS NOT AN INVENTION AND NOT A PARAPHRASE. It is the sentence this file actually shipped
# between `c5dc61ba` and `654f3c4a`, SPLICED OUT OF THAT COMMIT rather than retyped, so the mutation cannot
# be a strawman of the reviewer's own composition: *"AND IF THE RECORD CANNOT BE PUT BACK, THIS APPLIANCE
# HAS NOTHING ELSE TO OFFER … and there is no other act here that puts an unattested record right."*
#
# WHY A REAL PERSON SHIPS IT. It is a REVERT of one hunk of a two-hunk commit. Reverts are ordinary; a
# cherry-pick that takes the log line and misses the handler, or a merge that resolves this hunk in favour
# of the older side, produces exactly this file. Nothing about it looks like a regression at the diff — it
# reads as the more helpful sentence, and it is the one that is false.
#
# ⭐ ANCHORED ON THE CALL, NEVER ON THE PROSE (`REVIEW-r93` §3). The sentence under this arm has moved four
# times in eleven rounds and will move again; five mutants anchored on a fragment of it rotted in one
# commit. The anchor here is the one `http.Error` in `cmd/scd/main.go` whose status is
# `ServiceUnavailable` — verified unique before mutating, and replaced WHOLE so a mutation cannot
# half-apply and leave a site standing where an act set was meant to move.
#
# EXPECTED RED: G-TRM-b — the 503 channel ONLY, matching `nothing else to offer` and `no other act`, then
# discarding what the mission has stored and finding /v1/transparency back at 200 with the history gone.
# The log channel stays SILENT, and that asymmetry is this mutant's whole point (`REVIEW-r88`'s law): a red
# at both channels would be a weaker measurement wearing the same colour.
set -eu
f=cmd/scd/main.go
src=c5dc61ba # the commit at which this exact sentence was the shipped one

for probe in 'http.StatusServiceUnavailable)' ', detected, err)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-trm-b-the-503-reinstalls-the-terminality-claim: the structural anchor '${probe}' occurs" >&2
        echo "    ${n} time(s) in ${f}, expected exactly 1. Re-author this mutant against the current shape." >&2
        exit 1
    fi
done

# THE SENTENCE AS IT SHIPPED, taken from history rather than retyped.
repl="$(mktemp)"
git show "${src}:${f}" \
  | perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' > "${repl}"
if ! grep -qiF -- 'nothing else to offer' "${repl}"; then
    echo "g-trm-b-the-503-reinstalls-the-terminality-claim: the 503 call extracted from ${src} does not" >&2
    echo "    carry the terminality claim, so there is nothing to re-install. Re-author this mutant." >&2
    rm -f "${repl}"
    exit 1
fi

# THE 503 ONLY. The log line is NOT touched — that is the mutation.
REPL="${repl}" perl -0pi -e 'BEGIN { local $/; open(my $fh, "<", $ENV{REPL}) or die $!; our $r = <$fh>; }
    s{http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\)}{$r}s' "${f}"
rm -f "${repl}"

# VERIFY AGAINST CODE, AND AGAINST THE STRINGS THE APPLIANCE PRINTS — never the file, whose COMMENTS quote
# every sentence this arc has ever had, several times over (`docs/04` #5: a grep cannot tell code from
# prose, and that is how one of the first ten mutants in this tree was defeated). The two composed calls are
# extracted with the same tempered patterns they were mutated with, and read SEPARATELY, because the
# mutation is precisely that they now disagree.
site503="$(perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' "${f}")"
sitelog="$(perl -0ne 'print $1 if /(log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\))/s' "${f}")"

# THE MUTATED CHANNEL CLAIMS TERMINALITY, in words CONTRACT.md §4 holds.
for phrase in 'nothing else to offer' 'no other act'
do
    if ! printf '%s' "${site503}" | grep -qiF -- "${phrase}"; then
        echo "g-trm-b-the-503-reinstalls-the-terminality-claim: the mutated 503 does not say '${phrase}'," >&2
        echo "    so the claim this mutant exists to install is not there." >&2
        exit 1
    fi
done

# ⭐ AND THE UNMUTATED CHANNEL MUST STILL BE RIGHT. Without this the mutant could pass for the wrong reason:
# a red at BOTH channels is a different and weaker measurement than a red at exactly the one that moved.
for phrase in 'nothing else to offer' 'no other act' 'nothing further' 'no way back'
do
    if printf '%s' "${sitelog}" | grep -qiF -- "${phrase}"; then
        echo "g-trm-b-the-503-reinstalls-the-terminality-claim: the LOG channel already claims terminality" >&2
        echo "    ('${phrase}'). This mutant corrupts ONE channel and leaves the other correct; if the log" >&2
        echo "    line has moved, the asymmetry it measures is gone and it must be re-authored." >&2
        exit 1
    fi
done

if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-trm-b-the-503-reinstalls-the-terminality-claim: ${f} does not parse after the mutation." >&2
    exit 1
fi
