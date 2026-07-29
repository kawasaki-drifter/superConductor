#!/usr/bin/env sh
# MUTANT for G-REOPEN-d (a SEALED mission reopens SEALED — no corpus plaintext at rest).
# Deletes every destroyer of the plaintext staging corpus on the sealed reopen's SUCCESS path. The served
# store is still sealed, but the ingestion program's plaintext corpus.db is left behind in the staging dir
# at rest — a real seal breach (docs/00 §3: no mission corpus plaintext survives at rest, run-dir OR
# staging-dir).
# EFFECT: after a sealed ingest+reopen+shutdown, a corpus canary is readable in the clear -> G-REOPEN-d RED.
# (livegate: sealed boot needs hdiutil + ingest shells to the embedder.)
#
# ============================================================================================
# RE-ANCHORED 2026-07-29 (REVIEW-24STAGE-accept.md; the builder's H-stg-3, and it is the reviewer's).
#
# THIS MUTANT ROTTED, AND THE BUILDER MEASURED THE ROT IN BOTH DIRECTIONS — the second rot of this same
# script in two rounds, which is the part worth recording:
#
#   clone at 66741d8, mutant applied  -> --- FAIL: TestGReopenD_...  (CAUGHT)
#   clone at dd4edaf, mutant applied  -> --- PASS: TestGReopenD_...  (UNCAUGHT)
#   the script exits 0 in BOTH. Its marker grep, its leftover guard and its `go build ./cmd/scd/` all
#   still passed. THE ROT WAS SILENT.
#
# WHY: gates/zeroize-staging/CONTRACT.md §3 moved the destruction. ReopenCorpus now shreds its input on
# EVERY exit via a defer in services/knowledge/sealed_open.go, so by the time main.go's closure resumes
# the file is already gone and main.go's call — this mutant's only target — is INERT. Deleting an inert
# call deletes nothing. The gate's PROPERTY is better served than before (the destruction moved onto a
# path that runs on all seven exits instead of one); what was lost is this mutant's ability to certify it.
#
# So the anchor is now BOTH live destroyers on the success path, and that is not belt-and-braces padding:
# either one alone keeps the canary off the disk, so a single-site mutation stays GREEN and would certify
# nothing. Each site is asserted present BEFORE mutation and absent after — a rot in either one fails this
# script loudly instead of quietly downgrading it to theatre.
#
# THE STANDING GAP THIS SITS IN (builder H-stg-3): nothing re-runs a unit's mutant pass when the PRODUCT
# moves underneath it. This script's rot was found by a builder who chose to re-run a mutant that was not
# his, in a directory he is forbidden to edit. That is not a mechanism.
# ============================================================================================
set -e
mf="cmd/scd/main.go"
sf="services/knowledge/sealed_open.go"
for f in "$mf" "$sf"; do
    [ -f "$f" ] || { echo "mutant d: $f missing" >&2; exit 1; }
done

# --- site 1: the reopen's own deferred shred (where the behaviour LIVES since 24STAGE-P1) --------------
if ! grep -qF '		serr := ShredCorpusFile(plaintextCorpusPath)' "$sf"; then
    echo "mutant d: the reopen's deferred shred not found in $sf — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
perl -0pi -e 's#\Q		serr := ShredCorpusFile(plaintextCorpusPath)\E#\t\tvar serr error // MUTANT g-reopen-d site 1: ReopenCorpus destroys its plaintext input on NO exit#' "$sf"

# --- site 2: main.go's call on the committed path (the ORIGINAL anchor, now a second belt) ------------
if ! grep -qF 'if serr := knowledge.ShredCorpusFile(stagingCorpusPath); serr != nil {' "$mf"; then
    echo "mutant d: the main.go shred call site not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
perl -0pi -e 's#\Qif serr := knowledge.ShredCorpusFile(stagingCorpusPath); serr != nil {\E\n\s*\Qrerr = errors.Join(rerr, fmt.Errorf("the served store WAS reopened, but the plaintext staging "+\E\n\s*\Q"corpus survived its shred — the mission\E.\Qs content is readable at rest: %w", serr))\E\n\s*\Q}\E#_ = stagingCorpusPath // MUTANT g-reopen-d site 2: plaintext staging corpus NOT shredded (seal breach at rest)\n\t\t\t_ = errors.Join // MUTANT g-reopen-d: scaffolding, NOT part of the defect — this was the only errors.Join in main.go and Go refuses an unused import#' "$mf"

# ---- Verify against CODE, both sites and both directions. -------------------------------------------
grep -qF 'MUTANT g-reopen-d site 1' "$sf" || { echo "mutant d: site 1 marker not present after mutation" >&2; exit 1; }
grep -qF 'MUTANT g-reopen-d site 2' "$mf" || { echo "mutant d: site 2 marker not present after mutation" >&2; exit 1; }
if grep -qF 'if serr := knowledge.ShredCorpusFile(stagingCorpusPath); serr != nil {' "$mf"; then
    echo "mutant d: site 2 shred still present after mutation" >&2
    exit 1
fi

# There must be no OTHER live destroyer of the staging plaintext left on this path — a second call site
# would keep the canary off the disk and the mutant would be theatre. Comments quoting the old call sites
# are honest documentation and are skipped here; they are NOT a defence, and the anchors above are whole
# statements precisely so a reworded comment cannot re-arm the silent shape that rotted this script once.
for pair in "$mf:knowledge.ShredCorpusFile(stagingCorpusPath)" "$sf:ShredCorpusFile(plaintextCorpusPath)"; do
    file="${pair%%:*}"; needle="${pair#*:}"
    leftover="$(grep -F "${needle}" "${file}" | grep -v '^[[:space:]]*//' || true)"
    if [ -n "${leftover}" ]; then
        echo "mutant d: a live ${needle} call remains in ${file} — the mutation is not complete:" >&2
        echo "${leftover}" >&2
        exit 1
    fi
done

# THE PRODUCT MUST STILL COMPILE. This is the check whose absence made the FIRST rot loud only by accident,
# and it is not a formality for a livegate mutant: --apply-all DEFERS the RED/GREEN verdict to the box, so
# between this script and the box there is nothing else that would notice (H-runner-1: `ran -eq 0` catches
# a gate-PACKAGE compile fail; a subprocess-BUILT product's is invisible to it).
#
# It does NOT catch the SECOND rot, and saying so is the point: an inert call compiles perfectly. The only
# thing that catches that is RUNNING the gate — which is why this script's certification is the
# `--apply-live` transcript quoted in REVIEW-24STAGE-accept.md, not this script's exit code.
if ! buildout=$(go build ./... 2>&1); then
    echo "mutant d: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant d applied: plaintext staging corpus no longer shredded (reopen defer + main.go call site)"
