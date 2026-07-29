#!/usr/bin/env sh
# MUTANT for G-REOPEN-d (a SEALED mission reopens SEALED — no corpus plaintext at rest).
# Deletes the shred of the plaintext staging corpus on the sealed reopen path. The served store is still
# sealed, but the ingestion program's plaintext corpus.db is left behind in the staging dir at rest — a
# real seal breach (docs/00 §3: no mission corpus plaintext survives at rest, run-dir OR staging-dir).
# EFFECT: after a sealed ingest+reopen+shutdown, a corpus canary is readable in the clear -> G-REOPEN-d RED.
# (livegate: sealed boot needs hdiutil + ingest shells to the embedder.)
#
# RE-AUTHORED 2026-07-29, and the rot is worth recording because the SILENT shape of it is the one that
# matters (found by the builder, REPORT-24ZERO-P3 §4; the reviewer's, in the reviewer's own directory).
#
# The old payload substituted the EXPRESSION `knowledge.ShredCorpusFile(stagingCorpusPath)` with the
# STATEMENT `_ = stagingCorpusPath`. That was well-formed while the call returned VOID. 24ZERO-P3 made it
# return an error the caller must consume, so every form of the fixed call site turns that substitution
# into a syntax error. As the tree stood it failed LOUDLY — but only by accident: `perl -0pi -e 's/…/…/'`
# replaces the FIRST occurrence, and the first occurrence of the old text in main.go had become a COMMENT
# quoting the previous call site, so the mutation landed somewhere harmless and the did-it-apply grep
# caught it. Delete that quotation and the same script reports `mutant d applied` and exit 0 over a tree
# where `go build ./...` fails — `g-l23j`'s class verbatim, in a livegate mutant, which `--apply-all`
# defers and `just mutants` only checks the existence of.
#
# So this version anchors on the whole STATEMENT (a comment cannot match it), and it BUILDS the product
# before reporting success. A mutant that reports a clean application over a tree that does not compile
# certifies nothing, and its gate's eventual RED is indistinguishable from a real catch.
set -e
f="cmd/scd/main.go"
[ -f "$f" ] || { echo "mutant d: $f missing" >&2; exit 1; }
grep -qF 'if serr := knowledge.ShredCorpusFile(stagingCorpusPath); serr != nil {' "$f" || {
    echo "mutant d: the shred call site not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
}

perl -0pi -e 's#\Qif serr := knowledge.ShredCorpusFile(stagingCorpusPath); serr != nil {\E\n\s*\Qrerr = errors.Join(rerr, fmt.Errorf("the served store WAS reopened, but the plaintext staging "+\E\n\s*\Q"corpus survived its shred — the mission\E.\Qs content is readable at rest: %w", serr))\E\n\s*\Q}\E#_ = stagingCorpusPath // MUTANT g-reopen-d: plaintext staging corpus NOT shredded (seal breach at rest)\n\t\t\t_ = errors.Join // MUTANT g-reopen-d: scaffolding, NOT part of the defect — this was the only errors.Join in main.go and Go refuses an unused import#' "$f"

# Verify against CODE, both directions.
if grep -qF 'if serr := knowledge.ShredCorpusFile(stagingCorpusPath); serr != nil {' "$f"; then
    echo "mutant d: shred still present after mutation" >&2
    exit 1
fi
grep -qF 'MUTANT g-reopen-d' "$f" || { echo "mutant d: marker not present after mutation" >&2; exit 1; }
# There must be no OTHER call to it left on this path either — a second call site would keep the staging
# plaintext destroyed and the mutant would be theatre.
# (The one occurrence that legitimately survives is a COMMENT quoting the old call site. It is honest
# documentation, it is NOT a defence, and the next reword of that paragraph must not re-arm the silent
# shape — which is why the anchor above is a statement and the build check below is unconditional.)
leftover="$(grep -F 'knowledge.ShredCorpusFile(stagingCorpusPath)' "$f" | grep -v '^[[:space:]]*//' || true)"
if [ -n "${leftover}" ]; then
    echo "mutant d: a live ShredCorpusFile(stagingCorpusPath) call remains — the mutation is not complete:" >&2
    echo "${leftover}" >&2
    exit 1
fi

# THE PRODUCT MUST STILL COMPILE. This is the check whose absence made the rot silent, and it is not a
# formality for a livegate mutant: --apply-all DEFERS the RED/GREEN verdict to the box, so between this
# script and the box there is nothing else that would notice (H-runner-1: `ran -eq 0` catches a
# gate-PACKAGE compile fail; a subprocess-BUILT product's is invisible to it).
if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant d: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant d applied: plaintext staging corpus no longer shredded"
