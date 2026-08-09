#!/usr/bin/env sh
# MUTANT for G-PROV-a (a corpus the pipeline REFUSES surfaces as a legible 4xx, and the previously-staged
# corpus is not disturbed — gates/provision/g_provision_test.go:155-170, docs/07 §3).
#
# AUTHORED r67 (2026-08-09), replacing gates/provision/mutants/g-prov-a-promote-on-failure.md, which was
# prose the runner never executed. THE HISTORY THAT FILE CARRIED IS WORTH KEEPING AND IS KEPT HERE:
#
#   "NOTE: the FIRST fail-closed assertion (before/after chunk count) was too weak — the empty-dir ingest
#    fails before any temp write, so there was nothing to promote and the count was unchanged. The mutant
#    SURVIVED; fixed to assert the refusal STATUS is a clean 4xx."
#
# That is this project's own law — AN EXISTENCE/UNCHANGED ASSERTION IN A DESTRUCTION TEST IS SATISFIED BY
# THE DEFECT — earned on this very unit, and it is the reason the arm asserts the STATUS and not only the
# count. It is recorded in a runnable file now instead of an inert one.
#
# THE DEFECT: the ingestion program's non-zero exit is observed and then not surfaced. Execution falls
# through the fail-closed branch into the promote, which renames a temp corpus the refused pipeline never
# wrote. The endpoint answers 500 — a server error — for what is an operator's rejected corpus.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: the refusal branch KEEPS its logging, its opaque handle (24SPILL-P1)
# and its shred (24STAGE-P2). Everything an author looks for when checking "is this fail-closed?" is
# present and correct; the only thing missing is the exit from the function, which is the one line that
# makes the rest of it mean anything. That is docs/04's shape exactly.
#
# EFFECT: G-PROV-a step (3) posts an empty corpus dir; ingest.sh exits non-zero having written nothing; the
# promote's os.Rename fails on an absent tmpPath -> 500. The arm requires 400 <= code < 500 ->
#
#	G-PROV FAILED: a REFUSED ingest (empty corpus, ingest.sh exits non-zero) returned 500, want a legible
#	4xx ... either way the refusal was not handled as fail-closed.
#
# ⚠️ VERDICT DEFERRED to the box (`--apply-live`): gates/provision is `gate && livegate`. Certified here to
# APPLY, to COMPILE and to be anchored on live code. See REVIEW-r67 §4 — the unit is NOT accepted.
set -eu

f="cmd/scd/provision_ingest.go"
[ -f "${f}" ] || { echo "mutant g-prov-a-refusal-not-surfaced: ${f} missing" >&2; exit 1; }

# --- ANCHORS, on SITES -----------------------------------------------------------------------------------
if [ "$(grep -cF 'func (s *server) handleProvisionIngest(' "${f}")" != "1" ]; then
    echo "mutant g-prov-a-refusal-not-surfaced: handleProvisionIngest is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
# The one line unique to the CLEAN fail-closed refusal — NOT a count of `http.Error(`, which occurs many
# times in this handler. A count of a product idiom asserts the idiom will never be used again, and this
# handler's whole history is adding refusal branches (H-r10-1, the COUNT COLLISION class).
if [ "$(grep -cF '			http.StatusUnprocessableEntity)' "${f}")" != "1" ]; then
    echo "mutant g-prov-a-refusal-not-surfaced: the 422 refusal is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# --- THE MUTATION: the refusal is computed, logged, and then not surfaced --------------------------------
# The three lines removed are the http.Error carrying the 422 and the return that exits the handler.
perl -0pi -e 's|\t\thttp\.Error\(w, "ingest refused \(fail-closed\) \["\+pipeline\.Handle\(\)\+"\]: "\+lastLine\(pipeline\.Reveal\(\)\),\n\t\t\thttp\.StatusUnprocessableEntity\)\n\t\treturn\n|\t\t_ = pipeline // MUTANT g-prov-a-refusal-not-surfaced: the refusal is never written and execution falls through to the promote\n|s' "${f}"

# --- Verify against CODE ---------------------------------------------------------------------------------
if [ "$(grep -cF 'MUTANT g-prov-a-refusal-not-surfaced' "${f}")" != "1" ]; then
    echo "mutant g-prov-a-refusal-not-surfaced: the mutation did not land" >&2
    exit 1
fi
if grep -qF 'http.StatusUnprocessableEntity' "${f}"; then
    echo "mutant g-prov-a-refusal-not-surfaced: the 422 refusal SURVIVES — the mutation did not land" >&2
    exit 1
fi

# --- Over-application ------------------------------------------------------------------------------------
#  - THE SPAWN AND ITS ERROR CHECK MUST SURVIVE. This mutant is about the EXIT, never about the detection;
#    removing the check would make it g-prov-a-the-ingestion-program-is-never-spawned's finding instead.
if ! grep -qF '	out, err := cmd.CombinedOutput()' "${f}"; then
    echo "mutant g-prov-a-refusal-not-surfaced: over-applied — the spawn was disturbed" >&2
    exit 1
fi
#  - THE OPAQUE WRAP MUST SURVIVE (24SPILL-P1, HIGH): it is gates/opaque's subject, and the pipeline's
#    diagnostics staying off this process's log is a different finding from the status code.
if ! grep -qF 'pipeline := opaque.Wrap(string(out))' "${f}"; then
    echo "mutant g-prov-a-refusal-not-surfaced: over-applied — 24SPILL-P1's opaque wrap was disturbed" >&2
    exit 1
fi
#  - THE THREE SHREDS MUST SURVIVE (24STAGE-P2), including the one on THIS refusal path.
if [ "$(grep -cF 'knowledge.ShredCorpusFile(tmpPath)' "${f}")" != "3" ]; then
    echo "mutant g-prov-a-refusal-not-surfaced: over-applied — one of 24STAGE-P2's three shreds was disturbed" >&2
    exit 1
fi
#  - THE SURVIVED-PLAINTEXT 500 MUST SURVIVE: it is the OTHER branch of this refusal and it is
#    gates/zeroize-staging's, not this mutant's.
if ! grep -qF 'AND the partially-written plaintext corpus survived its destruction' "${f}"; then
    echo "mutant g-prov-a-refusal-not-surfaced: over-applied — the survived-plaintext branch was disturbed" >&2
    exit 1
fi

# --- GUARD THE DIFF: three lines out, one in, one file ---------------------------------------------------
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "3" ] || [ "${added}" != "1" ]; then
    echo "mutant g-prov-a-refusal-not-surfaced: the diff against HEAD in ${f} is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- ':!'"${f}"; then
    echo "mutant g-prov-a-refusal-not-surfaced: over-applied — a file other than ${f} was modified" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-prov-a-refusal-not-surfaced: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-prov-a-refusal-not-surfaced applied: the pipeline's refusal is logged and never surfaced; the handler falls through to the promote"
