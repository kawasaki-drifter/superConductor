#!/usr/bin/env sh
# MUTANT for G-POT-a (the appliance OWNS its ingestion INTERPRETER — 24PROV-P7, MED, REVIEWER, gate-first;
# gates/provision-owns-its-interpreter/CONTRACT.md "Owed at acceptance", mutant #1).
#
# THE OWED CERTIFYING MUTANT, named by the finding. At authoring the defect was live, so G-POT-a was RED at
# HEAD with NO mutant (r97's law: a missing check has no branch to mutate). The builder's fix (24PROV-P7 P2,
# refined by 24PROV-P8 remedy 2) PREFLIGHTS the interpreter before spawning the ingestor: it resolves
# ${SCD_PYTHON:-python3} from the CHILD env (cmd.Env), RUNS it (`-c pass`), and on failure REFUSES with a
# message that NAMES the remedy (SCD_PYTHON) instead of letting the child die on a bare `exec: python3: not
# found` (exit 127). That turns the spawn site into a POSITIVE GUARD, and a positive guard is owed a mutant at
# acceptance. This is that mutant: DELETE the preflight, reverting to the pre-fix behaviour where provision
# spawns ingest.sh with no interpreter validation.
#
# THE DEFECT REPRODUCED: on a box whose launchd-domain PATH has no working python3 and where SCD_PYTHON is not
# injected (a Homebrew-only box, python under /opt/homebrew/bin off the launchd default PATH; or a no-CLT
# box), the child resolves ${SCD_PYTHON:-python3} against that PATH, gets `exit 127`, and provision returns a
# bare 422 whose only content is the raw shell error `python3: not found`. The box docs/00 §1 says provisions
# itself cannot ingest, and the terminal-less operator (docs/00 §5) is handed a 127 with no named remedy —
# even though SCD_PYTHON is the documented escape hatch (ingest.sh:14). It is a REAL SHIPPABLE regress: it is
# exactly what stood here before the 24PROV-P7 fix, and it greens on any box that happens to have python3 on
# the daemon's PATH — the trap the whole unit exists to catch.
#
# EFFECT, AND WHICH ARM CATCHES IT — a CONFIGURATION DIFFERENTIAL, so the RED is a property of the PATH, not
# of the source alone. G-POT-a boots the daemon with a python-stripped PATH (SCD_PYTHON unset), as launchd
# hands a Homebrew-only / no-CLT box: with the preflight gone, the child dies at ${SCD_PYTHON:-python3} → 422
# carrying only "python3: not found" and NO "SCD_PYTHON" → G-POT-a RED (it wants a 200+chunks ingest OR a
# refusal that names SCD_PYTHON, and gets neither). G-POT-b boots the SAME binary with the real
# python-bearing PATH: the child resolves python3 and ingests → G-POT-b STAYS GREEN. The RED is caused by the
# missing interpreter on the daemon's PATH, nothing else.
#
# ⚠️ VERDICT DEFERRED under --apply-all. gates/provision-owns-its-interpreter is `//go:build gate && livegate`:
# G-POT-b ingests through the resident embedder (nomic-embed via Ollama). This mutant is certified to APPLY,
# to COMPILE and to be anchored on live code by --apply-all; its RED is produced on the box by --apply-live
# (Ollama + a provisionable corpus present). See REVIEW-r109.
set -eu

f="cmd/scd/provision_ingest.go"
[ -f "${f}" ] || { echo "mutant g-pot-a-drop-preflight: ${f} missing" >&2; exit 1; }

# --- ANCHORS, on SITES: the enclosing handler and the three lines unique to the preflight block ------------
if [ "$(grep -cF 'func (s *server) handleProvisionIngest(' "${f}")" != "1" ]; then
    echo "mutant g-pot-a-drop-preflight: handleProvisionIngest is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	python := envValue(cmd.Env, "SCD_PYTHON")' "${f}")" != "1" ]; then
    echo "mutant g-pot-a-drop-preflight: the preflight's interpreter resolution is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	pythonPath, rerr := lookPathIn(python, envValue(cmd.Env, "PATH"))' "${f}")" != "1" ]; then
    echo "mutant g-pot-a-drop-preflight: the child-env interpreter resolution (24PROV-P8) is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	probe := exec.Command(pythonPath, "-c", "pass")' "${f}")" != "1" ]; then
    echo "mutant g-pot-a-drop-preflight: the interpreter probe is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	out, err := cmd.CombinedOutput()' "${f}")" != "1" ]; then
    echo "mutant g-pot-a-drop-preflight: the ingestor spawn (post-preflight) is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# --- THE MUTATION: delete the whole preflight block, from the interpreter resolution through the probe's
# refusal branch, so provision spawns the ingestor with NO interpreter validation (the pre-fix defect). The
# ${SCD_PYTHON:-python3} lookup then happens only inside the child, and a no-python box dies on a bare 127.
# The exec.Command(...ingest.sh...) spawn (line 99) and the cmd.Env handoff are untouched — the finding's
# axis is the PREFLIGHT, not the spawn. envValue/lookPathIn (interp.go) become unused package funcs, which Go
# permits, so the tree still compiles.
perl -0777 -pi -e 's{\n\tpython := envValue\(cmd\.Env, "SCD_PYTHON"\).*?\n\t\}\n(\n\tout, err := cmd\.CombinedOutput\(\))}{\n\t// MUTANT g-pot-a-drop-preflight: the 24PROV-P7/P8 interpreter preflight is removed — provision spawns the ingestor without validating the interpreter (the pre-fix defect; a no-python box dies on a bare 127)$1}s' "${f}"

# --- Verify against CODE, never against a comment ---------------------------------------------------------
if [ "$(grep -cF 'MUTANT g-pot-a-drop-preflight' "${f}")" != "1" ]; then
    echo "mutant g-pot-a-drop-preflight: the mutation did not land" >&2
    exit 1
fi
#  - the preflight's three signature lines must ALL be gone (the block was removed, not just relabelled)
if grep -qF '	python := envValue(cmd.Env, "SCD_PYTHON")' "${f}"; then
    echo "mutant g-pot-a-drop-preflight: the interpreter resolution SURVIVES — the preflight was not removed" >&2
    exit 1
fi
if grep -qF 'pythonPath, rerr := lookPathIn(' "${f}"; then
    echo "mutant g-pot-a-drop-preflight: the child-env resolution SURVIVES — the preflight was not removed" >&2
    exit 1
fi
if grep -qF 'probe := exec.Command(pythonPath' "${f}"; then
    echo "mutant g-pot-a-drop-preflight: the interpreter probe SURVIVES — the preflight was not removed" >&2
    exit 1
fi
#  - the remedy string must be gone too: its survival is the whole point of the preflight
if grep -qF 'set SCD_PYTHON to the path of your box' "${f}"; then
    echo "mutant g-pot-a-drop-preflight: the remedy-naming refusal SURVIVES — the preflight was not removed" >&2
    exit 1
fi

# --- Over-application, in every direction that matters ----------------------------------------------------
#  - THE ingest.sh SPAWN MUST SURVIVE VERBATIM: it is gates/provision's g-prov-a anchor and G-POI's too, and
#    the RED must be "the interpreter was not validated / not found", never "the script is no longer SPAWNED".
if ! grep -qF '	cmd := exec.Command("/bin/bash", ingestSh, req.CorpusDir, tmpPath)' "${f}"; then
    echo "mutant g-pot-a-drop-preflight: over-applied — the ingest.sh spawn was disturbed" >&2
    exit 1
fi
#  - THE CombinedOutput SPAWN MUST SURVIVE: the child is still what runs, so a no-python box still dies IN it.
if ! grep -qF '	out, err := cmd.CombinedOutput()' "${f}"; then
    echo "mutant g-pot-a-drop-preflight: over-applied — the ingestor CombinedOutput spawn was disturbed" >&2
    exit 1
fi
#  - THE ENV HANDOFF MUST SURVIVE (24SPILL-P14): it is gates/knowledge-spill's subject.
if ! grep -qF 'cmd.Env = append(childEnv, "SC_OLLAMA_ENDPOINT="+applianceEndpoint())' "${f}"; then
    echo "mutant g-pot-a-drop-preflight: over-applied — the endpoint handoff (24SPILL-P14) was disturbed" >&2
    exit 1
fi
#  - THE THREE SHREDS MUST SURVIVE (24STAGE-P2): they are gates/zeroize-staging's subject.
if [ "$(grep -cF 'knowledge.ShredCorpusFile(tmpPath)' "${f}")" != "3" ]; then
    echo "mutant g-pot-a-drop-preflight: over-applied — one of 24STAGE-P2's three shreds was disturbed" >&2
    exit 1
fi
#  - THE EMBED EXTRACTION MUST SURVIVE (24PROV-P6 / G-POI): it is the seam one axis over.
if ! grep -qF '	ingestorRoot, cleanupIngestor, err := extractBundledIngestor()' "${f}"; then
    echo "mutant g-pot-a-drop-preflight: over-applied — the embedded-ingestor extraction (24PROV-P6) was disturbed" >&2
    exit 1
fi

# --- GUARD THE DIFF: only provision_ingest.go changed, and only by REMOVING lines (+1 marker, many removed)
if ! git diff --quiet HEAD -- ':!'"${f}"; then
    echo "mutant g-pot-a-drop-preflight: over-applied — a file other than ${f} was modified" >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${added}" != "1" ]; then
    echo "mutant g-pot-a-drop-preflight: expected exactly 1 added line (the marker), got +${added}:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ "${removed}" -lt 15 ]; then
    echo "mutant g-pot-a-drop-preflight: expected the whole preflight block removed (>=15 lines), got -${removed} — under-applied:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-pot-a-drop-preflight: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pot-a-drop-preflight applied: the interpreter preflight is removed, so provision spawns the ingestor with no interpreter validation — a box with no python3 on its daemon PATH dies on a bare 127 with no named remedy (G-POT-a RED; G-POT-b, python present, stays GREEN)"
