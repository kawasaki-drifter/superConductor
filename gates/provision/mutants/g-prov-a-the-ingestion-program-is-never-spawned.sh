#!/usr/bin/env sh
# MUTANT for G-PROV-a (POST /v1/provision/ingest really spawns the SEPARATE ingestion program —
# gates/provision/g_provision_test.go:131, docs/02 L2.4 + G2.2b).
#
# AUTHORED r67 (2026-08-09), replacing gates/provision/mutants/g-prov-a-hollow-200.md. THAT FILE WAS PROSE.
# It ended "Certified RED 2026-07-27" and the runner never executed it: `--verify-applies gates/provision`
# and `--apply-all gates/provision` BOTH printed "no runnable mutants" and EXITED 0. A `.md` in mutants/ is
# a NAME POINTING AT NOTHING (docs/04 #3) sitting inside the mechanism built to catch names pointing at
# nothing. The history the prose carried is kept in these headers; the certification it claimed is not.
#
# THE DEFECT: the handler reports on the ingestion without the ingestion having happened. `out, err :=
# cmd.CombinedOutput()` is the ONE line that makes /v1/provision/ingest a wiring to a separate program
# rather than a claim about one; stub it out and the endpoint answers about a corpus nobody ingested. This
# is the shape a developer ships when the pipeline is slow and the stub is meant to come back out.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is not a deletion. Every line around it survives — the env
# scrubbing (24SPILL-P14), the pre-spawn shred (24STAGE-P2), the fail-closed refusal branch, the promote,
# the served-store reopen. The endpoint keeps its whole shape and loses the only thing it is for.
#
# EFFECT, AND WHICH ASSERTION CATCHES IT — stated precisely because the prose file's claim was looser than
# the arm. Nothing writes tmpPath, so the promote `os.Rename(tmpPath, stagePath)` fails and the handler
# answers 500. G-PROV-a step (2) asserts `code != 200` FIRST, so the RED is:
#
#	G-PROV FAILED: authenticated ingest of a valid corpus returned 500, want 200
#
# and NOT the "0 chunks" message the .md predicted. Worth keeping: once the promote is atomic, the hollow
# 200 the defect intends is UNREACHABLE — the wiring's own fail-closed promote converts it into a legible
# 500. The chunk-count assertion is still the half that would catch a stub clever enough to leave a
# schema-valid empty file at tmpPath, which is why the arm has both.
#
# ⚠️ VERDICT DEFERRED. gates/provision is `//go:build gate && livegate` — its arms boot a provisionable
# daemon and shell to the resident embedder. This mutant is certified to APPLY, to COMPILE and to be
# anchored on live code; its RED is deferred to the box (`--apply-live`). See REVIEW-r67 §4: gates/provision
# is NOT accepted by this pass.
set -eu

f="cmd/scd/provision_ingest.go"
[ -f "${f}" ] || { echo "mutant g-prov-a-not-spawned: ${f} missing" >&2; exit 1; }

# --- ANCHORS, on SITES: the enclosing handler and the one line unique to the spawn -----------------------
if [ "$(grep -cF 'func (s *server) handleProvisionIngest(' "${f}")" != "1" ]; then
    echo "mutant g-prov-a-not-spawned: handleProvisionIngest is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	out, err := cmd.CombinedOutput()' "${f}")" != "1" ]; then
    echo "mutant g-prov-a-not-spawned: the spawn is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	cmd := exec.Command("/bin/bash", ingestSh, req.CorpusDir, tmpPath)' "${f}")" != "1" ]; then
    echo "mutant g-prov-a-not-spawned: the ingest.sh command is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# --- THE MUTATION: the separate program is never run, and success is reported anyway ---------------------
perl -0pi -e 's|\Q	out, err := cmd.CombinedOutput()\E|\tout, err := []byte(""), error(nil) // MUTANT g-prov-a-not-spawned: the SEPARATE ingestion program is never spawned|' "${f}"

# --- Verify against CODE, never against a comment --------------------------------------------------------
# THE FILE KEEPS ITS PROSE. The comment above the spawn still explains that this is the sanctioned Go-free
# seam over a tree that no longer crosses it — docs/04 #5, so nothing below reads a comment.
if [ "$(grep -cF 'MUTANT g-prov-a-not-spawned' "${f}")" != "1" ]; then
    echo "mutant g-prov-a-not-spawned: the mutation did not land" >&2
    exit 1
fi
if grep -qF 'cmd.CombinedOutput()' "${f}"; then
    echo "mutant g-prov-a-not-spawned: the spawn SURVIVES — the mutation did not land" >&2
    exit 1
fi

# --- Over-application, in every direction that matters ---------------------------------------------------
#  - THE COMMAND ITSELF MUST SURVIVE, so the RED cannot be read as "the endpoint no longer knows about
#    ingest.sh". The finding is that the program is not RUN, never that it is not NAMED.
if ! grep -qF 'cmd := exec.Command("/bin/bash", ingestSh, req.CorpusDir, tmpPath)' "${f}"; then
    echo "mutant g-prov-a-not-spawned: over-applied — the command construction was disturbed" >&2
    exit 1
fi
#  - THE ENV SCRUBBING MUST SURVIVE (24SPILL-P14 (2)): it is gates/knowledge-spill's subject and disturbing
#    it would make this RED ambiguous between two findings.
if ! grep -qF 'cmd.Env = append(childEnv, "SC_OLLAMA_ENDPOINT="+applianceEndpoint())' "${f}"; then
    echo "mutant g-prov-a-not-spawned: over-applied — the endpoint handoff (24SPILL-P14) was disturbed" >&2
    exit 1
fi
#  - THE THREE SHREDS MUST SURVIVE (24STAGE-P2): they are gates/zeroize-staging's subject.
if [ "$(grep -cF 'knowledge.ShredCorpusFile(tmpPath)' "${f}")" != "3" ]; then
    echo "mutant g-prov-a-not-spawned: over-applied — one of 24STAGE-P2's three shreds was disturbed" >&2
    exit 1
fi

# --- GUARD THE DIFF: one line out, one line in, one file -------------------------------------------------
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-prov-a-not-spawned: the diff against HEAD in ${f} is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- ':!'"${f}"; then
    echo "mutant g-prov-a-not-spawned: over-applied — a file other than ${f} was modified" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-prov-a-not-spawned: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-prov-a-not-spawned applied: the separate ingestion program is never spawned and the handler proceeds as though it had been"
