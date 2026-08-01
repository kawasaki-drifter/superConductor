#!/usr/bin/env sh
# MUTANT (G-DUR-b) — A THIRD PACKAGE STARTS WRITING TO THE CHANNEL, AND IT IS THE ONE PASS 82 CLEARED.
#
# WHY THIS PACKAGE AND NOT AN ARBITRARY ONE. `services/inference` already composes the reasoning engine's
# WHOLE non-200 response body into an error — the identical shape `services/guard` does, from the identical
# kind of source. Prover pass 82 cleared it explicitly and CONDITIONALLY: that error reaches `http.Error`
# only, never a logger, so it is correct by resolution (B). This mutation is that condition failing. It is
# not an invented defect; it is the named next member of the class, and the whole point of a census is that
# it is asked again after the sweep that cleared something has gone stale.
#
# WHAT IT DOES. Adds `log/slog` to the imports and logs the engine's status and body on the non-200 path.
# Four lines. It reads as an improvement in every review that does not know where fd 2 points: a silent
# failure path gains a diagnostic, the operator's HTTP response is unchanged, and nothing about the message
# looks like a secret — it is an upstream HTTP error.
#
# AND THAT IS THE ENTIRE FINDING, ONE PACKAGE OVER. `cmd/superd` hands `cmd/scd` fd 1 and fd 2 pointing at
# `runDir/target.log`, so a package that starts logging starts writing plaintext to the volume that carries
# the sealed store, outside it, surviving a completed zeroize. The author of these four lines has no reason
# to know that, which is why the census is a gate and not a convention.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. The pressure is the most ordinary one there is: an engine call fails
# in the field, the operator's error message says "the engine returned 502", and the developer cannot see
# what the engine actually said. `slog.Default()` is the obvious reach — it needs no wiring, no
# constructor, no plumbing through three layers, and it names no destination at all.
#
# G-DUR-b must go RED, naming `superconductor/services/inference` as an UNDECLARED producer. G-DUR-a is
# untouched (it is red at HEAD on 24SPILL-P6 and is not this mutant's subject).
set -eu

perl -0777 -i -pe 's/\t"io"\n\t"net\/http"\n/\t"io"\n\t"log\/slog" \/\/ MUTANT gdur-b\n\t"net\/http"\n/' services/inference/ollama.go

perl -0777 -i -pe 's/\tif resp\.StatusCode != http\.StatusOK \{\n\t\treturn agent\.Step\{\}, fmt\.Errorf\("inference: engine returned HTTP %d: %s", resp\.StatusCode, strings\.TrimSpace\(string\(raw\)\)\)\n\t\}/\tif resp.StatusCode != http.StatusOK {\n\t\tslog.Default().Error("inference: engine returned non-200", "status", resp.StatusCode, "body", strings.TrimSpace(string(raw))) \/\/ MUTANT gdur-b\n\t\treturn agent.Step{}, fmt.Errorf("inference: engine returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))\n\t}/' services/inference/ollama.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
if ! grep -qF '"log/slog" // MUTANT gdur-b' services/inference/ollama.go; then
    echo "gdur-b-a-new-package-starts-logging: mutation did not apply — the import was not added" >&2
    exit 1
fi
if ! grep -qF 'slog.Default().Error("inference: engine returned non-200"' services/inference/ollama.go; then
    echo "gdur-b-a-new-package-starts-logging: PARTIAL — the import landed and the CALL did not, which would" >&2
    echo "                                     leave an unused import and red the gate on a compile error" >&2
    echo "                                     rather than on the census" >&2
    exit 1
fi
# The package must still be linked into the supervised child, or the census would never look at it and the
# gate would be green for a reason that has nothing to do with what this mutant claims.
if ! go list -deps ./cmd/scd 2>/dev/null | grep -qx 'superconductor/services/inference'; then
    echo "gdur-b-a-new-package-starts-logging: precondition broken — services/inference is no longer in the" >&2
    echo "                                     supervised child's build, so the census does not census it" >&2
    exit 1
fi
exit 0
