#!/usr/bin/env sh
# MUTANT for G-POI-a (the appliance OWNS its ingestion program — 24PROV-P6, HIGH, REVIEWER, gate-first;
# gates/provision-owns-its-ingestor/CONTRACT.md "Owed at acceptance").
#
# THE OWED CERTIFYING MUTANT, named by the finding. At authoring the defect was live, so G-POI-a was RED at
# HEAD with NO mutant (r97's law: a missing check has no branch to mutate). The builder's fix resolves the
# ingestor from the appliance's OWN install location — the seam travels EMBEDDED inside scd
# (embedded_ingestor.go) and is materialised, per ingest, into a private dir this process owns
# (extractBundledIngestor). That turns the resolution point into a POSITIVE GUARD, and a positive guard is
# owed a mutant at acceptance. This is that mutant: revert the resolution to the SHIPPED relative path
# `filepath.Join("scripts", "ingest.sh")` — the exact line 24PROV-P6 measured.
#
# THE DEFECT REPRODUCED: a relative path resolves against the process CWD. A launchd-spawned field box has
# CWD=/ (measured, prover pass 125), so `/bin/bash scripts/ingest.sh …` cannot find the script (exit 127) and
# the box docs/00 §1 says provisions itself cannot ingest its own corpus — nor perform the re-provision
# remedy it names to an operator with no terminal (docs/00 §5). It is a REAL SHIPPABLE regress: it is exactly
# what stood here before 5b1f5a4e, and it greens under `just run` (CWD=repo root) — the trap the whole unit
# exists to catch.
#
# EFFECT, AND WHICH ARM CATCHES IT — a CONFIGURATION DIFFERENTIAL, so the RED is a property of the CWD, not of
# the source alone. G-POI-a boots the daemon from a NEUTRAL temp CWD (as the field box stands): the relative
# path is unresolvable there, /v1/provision/ingest fails at program resolution before any embedding → 422, 0
# staging chunks → G-POI-a RED. G-POI-b boots the SAME binary from the repo root (as every existing arm
# supplies): the relative path resolves, the corpus ingests → G-POI-b STAYS GREEN. The RED is caused by the
# working directory, nothing else.
#
# ⚠️ VERDICT DEFERRED under --apply-all. gates/provision-owns-its-ingestor is `//go:build gate && livegate`:
# G-POI-b ingests through the resident embedder (nomic-embed via Ollama). This mutant is certified to APPLY,
# to COMPILE and to be anchored on live code by --apply-all; its RED is produced on the box by --apply-live
# (Ollama + a provisionable corpus present). See REVIEW-r107.
set -eu

f="cmd/scd/provision_ingest.go"
[ -f "${f}" ] || { echo "mutant g-poi-a-relative-path: ${f} missing" >&2; exit 1; }

# --- ANCHORS, on SITES: the enclosing handler, the extract seam, and the one line unique to the resolution -
if [ "$(grep -cF 'func (s *server) handleProvisionIngest(' "${f}")" != "1" ]; then
    echo "mutant g-poi-a-relative-path: handleProvisionIngest is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	ingestorRoot, cleanupIngestor, err := extractBundledIngestor()' "${f}")" != "1" ]; then
    echo "mutant g-poi-a-relative-path: the embedded-ingestor extraction is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	ingestSh := filepath.Join(ingestorRoot, "scripts", "ingest.sh")' "${f}")" != "1" ]; then
    echo "mutant g-poi-a-relative-path: the appliance-owned resolution is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# --- THE MUTATION: resolve the ingestor by the CWD-relative path again (the shipped 24PROV-P6 defect) ------
# `_ = ingestorRoot` keeps the extract's result used so the tree still compiles (a compile-fail RED certifies
# nothing). The extract CALL and its cleanup are left intact — the finding's axis is the RESOLUTION POINT
# (line 98), not whether bytes were extracted; reverting only that line is the minimal, exact regress.
perl -0pi -e 's|\Q	ingestSh := filepath.Join(ingestorRoot, "scripts", "ingest.sh")\E|\tingestSh := filepath.Join("scripts", "ingest.sh"); _ = ingestorRoot // MUTANT g-poi-a-relative-path: resolve the ingestor by the CWD-relative path (the shipped 24PROV-P6 defect)|' "${f}"

# --- Verify against CODE, never against a comment ---------------------------------------------------------
if [ "$(grep -cF 'MUTANT g-poi-a-relative-path' "${f}")" != "1" ]; then
    echo "mutant g-poi-a-relative-path: the mutation did not land" >&2
    exit 1
fi
if grep -qF 'filepath.Join(ingestorRoot, "scripts", "ingest.sh")' "${f}"; then
    echo "mutant g-poi-a-relative-path: the appliance-owned resolution SURVIVES — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'ingestSh := filepath.Join("scripts", "ingest.sh")' "${f}")" != "1" ]; then
    echo "mutant g-poi-a-relative-path: the CWD-relative resolution is not present — the mutation did not land" >&2
    exit 1
fi

# --- Over-application, in every direction that matters ----------------------------------------------------
#  - THE exec.Command LINE MUST SURVIVE VERBATIM: it is gates/provision's g-prov-a anchor and it also names
#    ingestSh, so the RED must be "the script was not FOUND", never "the script is no longer NAMED/SPAWNED".
if ! grep -qF '	cmd := exec.Command("/bin/bash", ingestSh, req.CorpusDir, tmpPath)' "${f}"; then
    echo "mutant g-poi-a-relative-path: over-applied — the ingest.sh spawn was disturbed" >&2
    exit 1
fi
#  - THE ENV HANDOFF MUST SURVIVE (24SPILL-P14): it is gates/knowledge-spill's subject.
if ! grep -qF 'cmd.Env = append(childEnv, "SC_OLLAMA_ENDPOINT="+applianceEndpoint())' "${f}"; then
    echo "mutant g-poi-a-relative-path: over-applied — the endpoint handoff (24SPILL-P14) was disturbed" >&2
    exit 1
fi
#  - THE THREE SHREDS MUST SURVIVE (24STAGE-P2): they are gates/zeroize-staging's subject.
if [ "$(grep -cF 'knowledge.ShredCorpusFile(tmpPath)' "${f}")" != "3" ]; then
    echo "mutant g-poi-a-relative-path: over-applied — one of 24STAGE-P2's three shreds was disturbed" >&2
    exit 1
fi

# --- GUARD THE DIFF: one line out, one line in, one file --------------------------------------------------
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-poi-a-relative-path: the diff against HEAD in ${f} is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- ':!'"${f}"; then
    echo "mutant g-poi-a-relative-path: over-applied — a file other than ${f} was modified" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-poi-a-relative-path: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-poi-a-relative-path applied: the ingestor is resolved by a CWD-relative path again — a box spawned from a neutral CWD cannot find its own provisioner (G-POI-a RED; G-POI-b, from the repo root, stays GREEN)"
