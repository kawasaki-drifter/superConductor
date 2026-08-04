#!/usr/bin/env sh
# MUTANT for G-STG-d (the zeroize verdict and the bytes on the disk AGREE — 24STAGE-P1, end to end).
#
# THIS MUTANT TOUCHES TWO SITES, AND THAT IS THE FINDING, NOT A CONVENIENCE. Recorded here rather than in
# the review, because a two-site mutant is exactly the shape a reviewer should have to justify:
#
#   G-STG-d observes a PROPERTY — "the composition's verdict and the canary agree" — that TWO mechanisms
#   now serve. ReopenCorpus destroys its input on every exit (CONTRACT.md §3), and StagingHalf makes the
#   staging dir a half of the crypto-shred. Delete either one alone and the other still keeps the verdict
#   honest, so the gate stays green — correctly: the property still holds. §2 of the contract argues for
#   both on purpose ("Both, or the finding is only half closed"), and each has its OWN single-site mutant
#   here: g-stg-f for the reopen, g-stg-c/g-stg-a for the half.
#
#   What G-STG-d guards is the property itself, and the defect that deletes it is the one that SHIPPED at
#   24a39f6 and that prover pass 37 measured: cryptoshred.Shred = <nil>, Survived=[], the canary readable
#   at the staging path, in the same run that correctly destroyed the RAM scratch. Reproducing it needs
#   both sites because that is how many places it lived in.
#
# EFFECT: the reopen refuses and keeps its input; the fourth half names nothing under the staging dir and
# so reports it gone; Shred returns nil over a readable mission -> G-STG-d RED on the 24STAGE-P1 branch.
set -e
sh_f="services/knowledge/staging_shred.go"
so_f="services/knowledge/sealed_open.go"
for f in "$sh_f" "$so_f"; do
    [ -f "$f" ] || { echo "mutant g-stg-d: $f missing" >&2; exit 1; }
done

# --- site 1: no half names the staging dir (the MISSING half, as it shipped) ---------------------------
#
# RE-ANCHORED 2026-07-29 at the 24STAGE-P3 acceptance (reviewer; the builder found the rot and reported that
# only SITE 1 had rotted — site 2 was intact and the script exits on the first failure, so the intact half
# was never reached. REPORT-24STAGE-P3-24SWEEP-P2-builder.md §4(a)). The flat `found` slice became the
# classified `sc.plaintext`; the defect this reproduces — nothing under the staging dir is ever an artefact —
# is unchanged, and is still 24STAGE-P1 exactly as it shipped at 24a39f6.
# RE-ANCHORED 2026-08-04 (r61) — 24SPILL-P19's CENSUS moved the plaintext append out of the walk. It is
# now decided after it, in a loop over `regulars`: one tab shallower, over `e` not `entry`, and with no `p`
# in scope, so the old `_ = p` discard would not even compile. The MUTATION is unchanged in substance —
# the fourth half's traversal admits NOTHING, so no half names the promoted corpus, which is 24STAGE-P1 as
# it shipped.
if ! grep -qxF '		sc.plaintext = append(sc.plaintext, e)' "$sh_f"; then
    echo "mutant g-stg-d: the traversal's plaintext append not found in $sh_f — the mutant has ROTTED; re-author it" >&2
    exit 1
fi
perl -0pi -e 's#\Q		sc.plaintext = append(sc.plaintext, e)\E#\t\t_ = e // MUTANT g-stg-d site 1: nothing under the staging dir is ever an artefact — the fourth half names nothing, as 24STAGE-P1 shipped#' "$sh_f"

# --- site 2: the reopen leaves its input on every fail-closed exit -------------------------------------
if ! grep -qF '		serr := ShredCorpusFile(plaintextCorpusPath)' "$so_f"; then
    echo "mutant g-stg-d: the reopen's deferred shred not found in $so_f — the mutant has ROTTED; re-author it" >&2
    exit 1
fi
perl -0pi -e 's#\Q		serr := ShredCorpusFile(plaintextCorpusPath)\E#\t\tvar serr error // MUTANT g-stg-d site 2: the reopen destroys its input on NO exit — the fail-closed path leaks the thing the seal exists for#' "$so_f"

# Verify against CODE, both directions and both sites.
grep -qF 'MUTANT g-stg-d site 1' "$sh_f" || { echo "mutant g-stg-d: site 1 marker missing" >&2; exit 1; }
grep -qF 'MUTANT g-stg-d site 2' "$so_f" || { echo "mutant g-stg-d: site 2 marker missing" >&2; exit 1; }
if grep -qF 'sc.plaintext = append(sc.plaintext, e)' "$sh_f"; then
    echo "mutant g-stg-d: site 1 did not land — the traversal still collects artefacts" >&2
    exit 1
fi
# No OTHER live route may destroy the promoted corpus, or the mutant is theatre. ShredCorpusFile must not
# be called anywhere on the reopen path any more (a comment quoting it is fine and is skipped — that is
# the g-reopen-d rot, verbatim).
leftover="$(grep -F 'ShredCorpusFile(plaintextCorpusPath)' "$so_f" | grep -v '^[[:space:]]*//' || true)"
if [ -n "${leftover}" ]; then
    echo "mutant g-stg-d: a live ShredCorpusFile(plaintextCorpusPath) call remains — the mutation is not complete:" >&2
    echo "${leftover}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-stg-d: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-d applied: 24STAGE-P1 as it shipped — no half names the promoted corpus, and the reopen keeps it"
