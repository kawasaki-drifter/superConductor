#!/usr/bin/env sh
# MUTANT for G-POI-b (the repo-root control ACTUALLY ingests — it is not a control-that-cannot-fail;
# gates/provision-owns-its-ingestor/g_poi_..._test.go TestGPOIb_RepoRootBoxIngests_control).
#
# WHY THIS MUTANT EXISTS. G-POI-b is the second half of the configuration differential: same binary, same
# corpus, cmd.Dir = repo root, and it must ingest (200 + staging chunks > 0). Its whole job is to prove
# G-POI-a's RED is caused by the WORKING DIRECTORY and not by a broken corpus/pipeline/embedder. A control
# that can never fail proves nothing (scripts/mutants.sh's own recorded failure mode — "a control that
# cannot fail"), so acceptance owes a mutant that reds it: a defect that breaks ingestion when the CWD is
# already correct, which G-POI-b must catch.
#
# THE DEFECT: the embedded ingestion seam fails to materialise. extractBundledIngestor is the mechanism the
# 24PROV-P6 fix introduced — it extracts scripts/ingest.sh + ingestion/*.py out of the binary into a private
# dir. If that extraction returns an error, provision fails CLOSED with a legible 500 ("could not materialise
# its embedded ingestion program") and nothing ingests — from ANY working directory, repo root included. This
# is a real shippable regress (a broken embed, a bad TMPDIR, a truncated ExtractIngestor) and it is exactly
# the class G-POI-b certifies against: it makes the repo-root box unable to ingest its own corpus.
#
# EFFECT, AND WHICH ARM CATCHES IT. extractBundledIngestor returns a non-nil err ⇒ handleProvisionIngest
# takes its fail-closed branch ⇒ 500. G-POI-b asserts `code == 200` (then chunks > 0), so it goes RED:
#   G-POI-b CONTROL FAILED: from the repo root the valid corpus returned 500, want 200
# (G-POI-a reds too — a 500 is not the 200+chunks it wants — but this mutant's .gate is TestGPOIb: the point
# is that the CONTROL is a live assertion, not a rubber stamp.)
#
# ⚠️ VERDICT DEFERRED under --apply-all. This unit is `//go:build gate && livegate` (G-POI-b ingests through
# nomic-embed via Ollama). Certified to APPLY + COMPILE by --apply-all; its RED is produced on the box by
# --apply-live. See REVIEW-r107.
set -eu

f="cmd/scd/ingestor_bundle.go"
[ -f "${f}" ] || { echo "mutant g-poi-b-extract-fails: ${f} missing" >&2; exit 1; }

# --- ANCHORS, on SITES: the function and its one success return ------------------------------------------
if [ "$(grep -cF 'func extractBundledIngestor() (root string, cleanup func(), err error) {' "${f}")" != "1" ]; then
    echo "mutant g-poi-b-extract-fails: extractBundledIngestor is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	return dir, func() { _ = os.RemoveAll(dir) }, nil' "${f}")" != "1" ]; then
    echo "mutant g-poi-b-extract-fails: the success return is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# --- THE MUTATION: extraction reports failure, so provision fails closed and NOTHING ingests -------------
# The real cleanup is preserved (no temp-dir leak) and dir is still returned; the caller checks err FIRST and
# refuses 500, so root is never used. fmt is already imported, so the tree compiles.
perl -0pi -e 's|\Q	return dir, func() { _ = os.RemoveAll(dir) }, nil\E|\treturn dir, func() { _ = os.RemoveAll(dir) }, fmt.Errorf("MUTANT g-poi-b-extract-fails: embedded ingestor materialisation forced to fail — provision must fail-closed 500, so the repo-root control cannot ingest")|' "${f}"

# --- Verify against CODE, never against a comment -------------------------------------------------------
if [ "$(grep -cF 'MUTANT g-poi-b-extract-fails' "${f}")" != "1" ]; then
    echo "mutant g-poi-b-extract-fails: the mutation did not land" >&2
    exit 1
fi
if grep -qF '	return dir, func() { _ = os.RemoveAll(dir) }, nil' "${f}"; then
    echo "mutant g-poi-b-extract-fails: the success return SURVIVES — the mutation did not land" >&2
    exit 1
fi
#  - THE ExtractIngestor CALL MUST SURVIVE, so the RED is "extraction reported failure", not "extraction was
#    removed" — the embed mechanism is still invoked; only its result is forced to an error.
if ! grep -qF 'superconductor.ExtractIngestor(dir)' "${f}"; then
    echo "mutant g-poi-b-extract-fails: over-applied — the ExtractIngestor call was disturbed" >&2
    exit 1
fi

# --- GUARD THE DIFF: one line out, one line in, one file ------------------------------------------------
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-poi-b-extract-fails: the diff against HEAD in ${f} is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- ':!'"${f}"; then
    echo "mutant g-poi-b-extract-fails: over-applied — a file other than ${f} was modified" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-poi-b-extract-fails: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-poi-b-extract-fails applied: the embedded ingestion program cannot be materialised, so provision fails closed (500) and even the repo-root control cannot ingest — G-POI-b RED (it is a live assertion, not a control that cannot fail)"
