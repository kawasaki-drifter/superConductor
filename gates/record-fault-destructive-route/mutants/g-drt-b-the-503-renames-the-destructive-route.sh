#!/usr/bin/env sh
# MUTANT (G-DRT-b) — THE 503 NAMES THE DESTRUCTIVE ROUTE AGAIN, AND THE LOG LINE IS LEFT CORRECT.
#
# ⭐⭐ THIS IS THE MUTANT THAT MEASURES AN EMPTY-SET GREEN, AND WITHOUT IT THIS UNIT IS CERTIFIED BY NOTHING.
# `24REC-P14` discharged this unit's finding by CEASING TO NAME — admissibly; `CONTRACT.md` §5.2 offers that
# discharge in advance. From that moment the arm's universal quantifier ranges over the EMPTY SET: it walks
# every member, finds no act named at any channel, logs *"this unit is SILENT for this member"*, and passes
# WITHOUT DRIVING ANYTHING. A green like that is compatible with the vocabulary having rotted to nothing,
# with `drtReProvision` having stopped working, and with the whole arm having been deleted below the loop.
# `REPORT-24REC-P14` HOLE 2 said so, `REVIEW-r93` §9 agreed and left the unit UNCERTIFIED for a round. This
# re-installs a named destructive act so the whole path — match, drive the route ALONE, read the surface
# again — has to run for its verdict.
#
# WHAT IS INSTALLED IS NOT AN INVENTION. It is the sentence this file actually shipped until `c5dc61ba`,
# SPLICED OUT OF THE COMMIT BEFORE IT rather than retyped: *"If the record cannot be put back, re-provision
# the mission — that discards what this mission has stored, so it is the way back only when there is no
# record left to restore."* That is `24REC-P14` itself, restored to the 503.
#
# WHY A REAL PERSON SHIPS IT. A revert of one hunk of a two-site commit; a cherry-pick that takes the log
# line and misses the handler; a merge resolved in favour of the older side. And it reads as the MORE
# helpful sentence — it is the one that gives an operator with no terminal something to do — which is
# exactly why it survived a round in the first place.
#
# ⭐ ANCHORED ON THE CALL, NEVER ON THE PROSE (`REVIEW-r93` §3, which re-anchored five rotted mutants next
# door for this reason): the one `http.Error` in `cmd/scd/main.go` whose status is `ServiceUnavailable`,
# verified unique before mutating and replaced WHOLE.
#
# EXPECTED RED: G-DRT-b — the 503 channel ONLY, "named at: the operator's own client … → re-provision the
# mission", then on the read-and-rejected members "IT RAN AND IT DID NOT ARRIVE" (ingest 200, /v1/library
# serves a different corpus, /v1/transparency still 503) and on the third state "IT DID NOT ARRIVE, AND
# NOTHING THE OPERATOR CAN SEE MOVED". The log channel stays SILENT, and that asymmetry is the measurement
# (`REVIEW-r88`'s law): a red at both channels would be weaker wearing the same colour.
set -eu
f=cmd/scd/main.go
src=c5dc61ba~1 # the commit at which this exact sentence was the shipped one

for probe in 'http.StatusServiceUnavailable)' ', detected, err)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-drt-b-the-503-renames-the-destructive-route: the structural anchor '${probe}' occurs" >&2
        echo "    ${n} time(s) in ${f}, expected exactly 1. Re-author this mutant against the current shape." >&2
        exit 1
    fi
done

# THE SENTENCE AS IT SHIPPED, taken from history rather than retyped.
repl="$(mktemp)"
git show "${src}:${f}" \
  | perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' > "${repl}"
if ! grep -qiF -- 're-provision the ' "${repl}"; then
    echo "g-drt-b-the-503-renames-the-destructive-route: the 503 call extracted from ${src} does not name" >&2
    echo "    the destructive route, so there is nothing to re-install. Re-author this mutant." >&2
    rm -f "${repl}"
    exit 1
fi

# THE 503 ONLY. The log line is NOT touched — that is the mutation.
REPL="${repl}" perl -0pi -e 'BEGIN { local $/; open(my $fh, "<", $ENV{REPL}) or die $!; our $r = <$fh>; $r =~ s!\s+\z!!; }
    s{http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\)}{$r}s' "${f}"
rm -f "${repl}"

# VERIFY AGAINST CODE, AND AGAINST THE STRINGS THE APPLIANCE PRINTS — never the file, whose COMMENTS quote
# every sentence this arc has ever had, several times over (`docs/04` #5: a grep cannot tell code from
# prose). The two composed calls are read SEPARATELY, because the mutation is precisely that they disagree.
site503="$(perl -0ne 'print $1 if /(http\.Error\((?:(?!http\.Error\().)*?http\.StatusServiceUnavailable\))/s' "${f}")"
sitelog="$(perl -0ne 'print $1 if /(log\.Printf\((?:(?!log\.Printf\().)*?, detected, err\))/s' "${f}")"

# THE MUTATED CHANNEL NAMES THE ACT, in words CONTRACT.md §4 holds.
for phrase in 're-provision' 'discards what this mission has stored'
do
    if ! printf '%s' "${site503}" | grep -qiF -- "${phrase}"; then
        echo "g-drt-b-the-503-renames-the-destructive-route: the mutated 503 does not name '${phrase}'," >&2
        echo "    so the act this mutant exists to install is not there." >&2
        exit 1
    fi
done

# ⭐ AND THE UNMUTATED CHANNEL MUST STILL NAME NOTHING. Without this the mutant could pass for the wrong
# reason: a red at BOTH channels is a different and weaker measurement than a red at exactly the one moved.
for phrase in 're-provision' 'reprovision' 'start the mission over' 'start over' 'erase the mission' 'discards what this mission has stored'
do
    if printf '%s' "${sitelog}" | grep -qiF -- "${phrase}"; then
        echo "g-drt-b-the-503-renames-the-destructive-route: the LOG channel already names '${phrase}'." >&2
        echo "    This mutant corrupts ONE channel and leaves the other correct; if the log line has moved," >&2
        echo "    the asymmetry it measures is gone and it must be re-authored." >&2
        exit 1
    fi
done

if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-drt-b-the-503-renames-the-destructive-route: ${f} does not parse after the mutation." >&2
    exit 1
fi
