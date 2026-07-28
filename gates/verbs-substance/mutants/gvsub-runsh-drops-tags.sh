#!/usr/bin/env sh
# MUTANT (G-VSUB, boot wiring) — reproduce the 867a6ea regression VERBATIM: run.sh stops threading
# ${SCD_BUILD_TAGS} into `go build`, so `just run` under SCD_BUILD_TAGS=gate builds the PRODUCTION binary
# instead of the //go:build gate fixture engine. On an Ollama-live box the gate then boots a real
# olmo3-instruct loadout over an EMPTY corpus and serves claims:[] — the fixture-grounded answer the
# substance gate expects never exists.
#
# This is the coverage hole the acceptance exposed: verbs-substance depends on run.sh threading the tag,
# but every OTHER vsub mutant attacks Go product code compiled UNDER the tag — none of them observes the
# run.sh→fixture-engine wiring itself, which is exactly how the regression sat silently RED for ~6 commits
# (REPORT-24REDACT-P2 side-finding). G-VSUB-b (a grounded `measured` claim survives) can only be produced
# by the fixture engine; with the tag threading dropped it is gone → the gate must go RED. verbs-substance
# clones committed HEAD via `just run`, so the runner temp-commits this mutation for the clone to see it.
set -eu

before="$(grep -cF 'go build -o' scripts/run.sh)"

# Drop the -tags "${SCD_BUILD_TAGS}" from the tagged build branch: it now builds the prod binary, exactly
# like the else branch. (The `if [ -n "${SCD_BUILD_TAGS:-}" ]` guard stays, so the branch is still taken —
# it just no longer honors the tag, the precise 867a6ea defect.)
perl -pi -e 's/go build -tags "\$\{SCD_BUILD_TAGS\}" -o/go build -o/' scripts/run.sh

after="$(grep -cF 'go build -o' scripts/run.sh)"

# Verify against CODE: the tagged build form is gone, and an untagged `go build -o` replaced it (1 -> 2).
if grep -qF -- '-tags "${SCD_BUILD_TAGS}"' scripts/run.sh; then
    echo "gvsub-runsh-drops-tags: mutation did not apply — tagged build still present" >&2
    exit 1
fi
if [ "${after}" -ne $((before + 1)) ]; then
    echo "gvsub-runsh-drops-tags: expected one extra untagged 'go build -o' (${before} -> ${after})" >&2
    exit 1
fi
exit 0
