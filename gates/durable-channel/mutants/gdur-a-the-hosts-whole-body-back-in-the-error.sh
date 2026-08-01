#!/usr/bin/env sh
# MUTANT (G-DUR-a) — 24SPILL-P6 ARM 2 AS IT SHIPPED: A NON-200 FROM THE GUARD HOST PUTS THE HOST'S WHOLE
# RESPONSE BODY INTO THE ERROR.
#
# WHAT IT RESTORES. The status branch of `Classify` reports the upstream failure the way everybody reports
# an upstream failure — status line plus body — instead of handing the bytes to `hostFailure`. There was
# never a length cap on this arm at all, which the shipped code's own comment records.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT, AND THE PROOF IS IN THIS REPOSITORY. `services/inference/ollama.go`
# composes the reasoning engine's WHOLE non-200 body into an error in exactly this shape, today, and prover
# pass 82 cleared it CONDITIONALLY — that error reaches `http.Error` only and never a logger. So this is not
# an invented mutation: it is the idiom this codebase already uses, applied in the one package where the
# error goes to a logger whose descriptor is a file on the volume that carries the sealed store.
#
# WHY THE BODY IS MISSION-DERIVED, WHICH IS THE PART THAT LOOKS WRONG UNTIL IT IS TRACED. The appliance
# POSTs the assembled answer to the guard host for classification. A host that fails after reading the
# request — a 500 from a model that OOMed mid-generation, a proxy that echoes the request in its error page,
# a model that is resident but not a guard and answers a 5xx with a partial completion — returns bytes that
# are a function of the corpus. `core/opaque` defines the class as including "the output of any program
# whose input is the corpus", which is round b50's own stated reason for withholding the ingest pipeline's
# output WHOLE rather than scrubbing it.
#
# AND ITS REACH IS THE ORDINARY ONE. A non-200 needs only a guard host that is restarting, OOM, or missing
# the model — no adversary, no misconfiguration, and the appliance is expected to survive it (that is what
# the degrade path is for).
#
# G-DUR-a must go RED on the arm "guard host returns 500 with the content in its body", naming a verbatim
# disclosure. The out-of-vocabulary arm stays CLEAN — which is the discrimination that matters: a gate green
# on a disjunction cannot say which arm it took (b50), so the two arms of this class are mutated separately
# and each must red on its own.
set -eu

perl -0777 -i -pe 's/\tif resp\.StatusCode != http\.StatusOK \{\n(?:\t\t\/\/[^\n]*\n)+\t\treturn GuardVerdict\{\}, hostFailure\(fmt\.Sprintf\("the guard host returned HTTP %d", resp\.StatusCode\), raw\)\n\t\}/\tif resp.StatusCode != http.StatusOK {\n\t\t\/\/ MUTANT gdur-a-body: the upstream body is reported the way every upstream body is reported\n\t\treturn GuardVerdict{}, fmt.Errorf("guard: the guard host returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))\n\t}/' services/guard/content_ollama.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
# ⚠️ ASKED OF AN EXECUTABLE LINE. `guardHostError`'s doc comment describes this exact defect in prose ("the
# guard host's WHOLE response body on the other"), so a grep for the description matches the fix's own
# explanation of what it replaced.
if ! perl -0777 -ne 'exit(/^\t+return GuardVerdict\{\}, fmt\.Errorf\("guard: the guard host returned HTTP %d: %s", resp\.StatusCode, strings\.TrimSpace\(string\(raw\)\)\)/m ? 0 : 1)' services/guard/content_ollama.go; then
    echo "gdur-a-the-hosts-whole-body-back-in-the-error: mutation did not apply — the non-200 branch does not" >&2
    echo "                                              compose the body" >&2
    exit 1
fi
if ! grep -qF '// MUTANT gdur-a-body:' services/guard/content_ollama.go; then
    echo "gdur-a-the-hosts-whole-body-back-in-the-error: PARTIAL — the marker is absent, so the status branch" >&2
    echo "                                              was not the thing edited" >&2
    exit 1
fi
# THE OTHER ARM'S WITHHOLDING MUST SURVIVE. This mutant's claim is that ONE arm of the class regressed while
# the mechanism is in place and working on the other; if the whole mechanism had gone, a RED would be
# evidence for a different proposition and the two-arm discrimination above would be lost.
if ! grep -qF 'func hostFailure(op string, reply []byte) error' services/guard/content_ollama.go; then
    echo "gdur-a-the-hosts-whole-body-back-in-the-error: precondition broken — the withholding constructor is" >&2
    echo "                                              gone" >&2
    exit 1
fi
if ! perl -0777 -ne 'exit(/^\t+return GuardVerdict\{\}, hostFailure\(fmt\.Sprintf\("guard %s replied outside its declared vocabulary/m ? 0 : 1)' services/guard/content_ollama.go; then
    echo "gdur-a-the-hosts-whole-body-back-in-the-error: precondition broken — the out-of-vocabulary arm no" >&2
    echo "                                              longer withholds, so this mutant is no longer measuring" >&2
    echo "                                              ONE arm of the class" >&2
    exit 1
fi
exit 0
