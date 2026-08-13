#!/usr/bin/env sh
# MUTANT for G-POT-b (the python-present control ACTUALLY ingests — it is not a control-that-cannot-fail;
# gates/provision-owns-its-interpreter/CONTRACT.md "Owed at acceptance", mutant #2; the r107 --verify-coverage
# lesson: a control that cannot fail is a flagged failure mode, so every top-level Test fn needs a covering
# mutant).
#
# WHY THIS MUTANT EXISTS. G-POT-b is the second half of the configuration differential: same binary, same
# corpus, the tester's real python-bearing PATH, and it must ingest (200 + staging chunks > 0). Its whole job
# is to prove G-POT-a's RED is caused by the MISSING INTERPRETER and not by a broken corpus/pipeline/embedder
# — AND to prove the preflight the 24PROV-P7 fix added does NOT wrongly brick a box that HAS a working python.
# A control that can never fail proves neither (scripts/mutants.sh's own recorded failure mode — "a control
# that cannot fail"), so acceptance owes a mutant that reds it.
#
# THE DEFECT: the preflight's probe is broken so it rejects a WORKING interpreter. The 24PROV-P7 fix runs the
# resolved interpreter (`python -c pass`) and refuses if the run fails. This mutant changes the probe's script
# from `pass` (which any working python succeeds at) to one that exits non-zero — so on a box WITH a perfectly
# good python3, the probe "fails", provision refuses 500 with the SCD_PYTHON remedy, and NOTHING ingests. It
# is a real shippable regress (a preflight that is too strict / a bad probe invocation) and it is exactly the
# class G-POT-b certifies against: the preflight must let a python-bearing box through, not false-refuse it.
#
# EFFECT, AND WHICH ARM CATCHES IT. G-POT-b (python present): lookPathIn resolves python3, the probe now exits
# 1 ⇒ perr != nil ⇒ handleProvisionIngest refuses 500 ("no usable python3 interpreter … set SCD_PYTHON …")
# ⇒ G-POT-b asserts `code == 200` ⇒ RED. G-POT-a (no python on PATH) is UNAFFECTED: lookPathIn fails FIRST,
# so provision still refuses with the SCD_PYTHON remedy BEFORE the probe ever runs ⇒ G-POT-a still PASSES
# (legible refusal). So this mutant reds EXACTLY the control, isolating "the preflight false-refused a good
# box" — which is the live assertion G-POT-b makes.
#
# ⚠️ VERDICT DEFERRED under --apply-all. This unit is `//go:build gate && livegate` (G-POT-b ingests through
# nomic-embed via Ollama). Certified to APPLY + COMPILE by --apply-all; its RED is produced on the box by
# --apply-live. See REVIEW-r109.
set -eu

f="cmd/scd/provision_ingest.go"
[ -f "${f}" ] || { echo "mutant g-pot-b-false-refuse: ${f} missing" >&2; exit 1; }

# --- ANCHORS, on SITES: the enclosing handler and the probe line the mutation edits ----------------------
if [ "$(grep -cF 'func (s *server) handleProvisionIngest(' "${f}")" != "1" ]; then
    echo "mutant g-pot-b-false-refuse: handleProvisionIngest is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	probe := exec.Command(pythonPath, "-c", "pass") // #nosec G204 -- absolute interpreter path resolved from cmd.Env' "${f}")" != "1" ]; then
    echo "mutant g-pot-b-false-refuse: the interpreter probe is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	if perr := probe.Run(); perr != nil {' "${f}")" != "1" ]; then
    echo "mutant g-pot-b-false-refuse: the probe.Run refusal branch is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# --- THE MUTATION: the probe runs a script that always exits non-zero, so a WORKING python3 is rejected ---
# Only the probe's `-c` argument changes; the interpreter (pythonPath) resolved from cmd.Env, the refusal
# branch, and the remedy message are all left intact — the RED is "the preflight rejected a good interpreter",
# not "the probe was removed". python is guaranteed present in the control arm's PATH, so `sys.exit(1)` runs
# and returns non-zero.
perl -0pi -e 's|\Q	probe := exec.Command(pythonPath, "-c", "pass") // #nosec G204 -- absolute interpreter path resolved from cmd.Env\E|\tprobe := exec.Command(pythonPath, "-c", "import sys; sys.exit(1)") // #nosec G204 -- MUTANT g-pot-b-false-refuse: probe forced to fail, so the preflight rejects a WORKING interpreter and the control cannot ingest|' "${f}"

# --- Verify against CODE, never against a comment -------------------------------------------------------
if [ "$(grep -cF 'MUTANT g-pot-b-false-refuse' "${f}")" != "1" ]; then
    echo "mutant g-pot-b-false-refuse: the mutation did not land" >&2
    exit 1
fi
if grep -qF '	probe := exec.Command(pythonPath, "-c", "pass")' "${f}"; then
    echo "mutant g-pot-b-false-refuse: the original `pass` probe SURVIVES — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'sys.exit(1)' "${f}")" != "1" ]; then
    echo "mutant g-pot-b-false-refuse: the always-failing probe script is not present — the mutation did not land" >&2
    exit 1
fi
#  - the probe MUST still run pythonPath (the resolved interpreter), so the RED means "a good interpreter was
#    rejected", not "the probe stopped running the interpreter".
if ! grep -qF 'probe := exec.Command(pythonPath, "-c"' "${f}"; then
    echo "mutant g-pot-b-false-refuse: over-applied — the probe no longer runs the resolved interpreter" >&2
    exit 1
fi
#  - the refusal branch and its remedy message MUST survive, so the false-refuse is a legible 500, not a crash.
if ! grep -qF '	if perr := probe.Run(); perr != nil {' "${f}"; then
    echo "mutant g-pot-b-false-refuse: over-applied — the probe.Run refusal branch was disturbed" >&2
    exit 1
fi

# --- GUARD THE DIFF: one line out, one line in, one file ------------------------------------------------
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-pot-b-false-refuse: the diff against HEAD in ${f} is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- ':!'"${f}"; then
    echo "mutant g-pot-b-false-refuse: over-applied — a file other than ${f} was modified" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-pot-b-false-refuse: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pot-b-false-refuse applied: the preflight probe always exits non-zero, so provision refuses a WORKING python3 box (500) and even the python-present control cannot ingest — G-POT-b RED (it is a live assertion, not a control that cannot fail); G-POT-a unaffected (it refuses at resolution, before the probe)"
