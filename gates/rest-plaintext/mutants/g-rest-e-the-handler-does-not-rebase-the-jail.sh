#!/usr/bin/env sh
# MUTANT for G-REST-e. CONTRACT.md §9 (AMENDMENT 3). This is `24SPILL-P21`'s M2, verbatim.
#
# THE DEFECT: `cmd/scd`'s compute handler stops rebasing the jail onto the run root it destroys —
# `sandbox.WithWorkBase(e.runner, runRoot)` becomes `runner := e.runner`. The model-generated code is then
# written to the PROCESS TEMP DIR, which is on the durable volume, outside the per-run shred, outside the
# boot sweep and outside the fifth zeroize half — and it is UNLINKED there rather than overwritten.
#
# IT RESTORES TWO CLOSED FINDINGS AT ONCE: `CENSUS-TRACKB-SEAL-S1 §4` (the location) and `24SPILL-P18` (the
# destruction). MEASURED by the prover over the full serial sweep BEFORE this gate existed: 65 packages,
# **64 ok** — `gates/rest-plaintext ok`, `gates/compute ok`, `gates/zeroize-plaintext ok` — and the only
# movement anywhere in the exam was the `A03` ledger going from 14 entries to 15, inside a permanently-RED
# failure body.
#
#	⭐ AN ARM THAT OBSERVES A COMPOSITION MUST NOT COMPOSE IT.
#
# `G-REST-d` — whose own comment claims it is "the gate holding a descriptor across this call" and therefore
# the one that can tell — calls `sandbox.NewRunner()` and `sandbox.WithWorkBase(...)` ITSELF, so it composes
# the rebase and is structurally blind to whether the PRODUCT does. That is why this mutation needed a new
# arm rather than a new assertion.
#
# EFFECT: G-REST-e RED at LINK 1 ("NOTHING IN cmd/scd/compute.go CALLS sandbox.WithWorkBase"). Every other
# arm of this unit stays GREEN — that asymmetry is the finding, reproduced as a mutation rather than argued.
set -e
f="cmd/scd/compute.go"
[ -f "$f" ] || { echo "mutant g-rest-e: $f missing" >&2; exit 1; }

# --- ⚠️ THE SELF-CHECK HAZARD, NAMED BEFORE IT IS AVOIDED. -------------------------------------------
# `WithWorkBase` appears TWICE in this file: once as live code (:167) and once inside `runDirs`'s cleanup
# comment (:319, "the handler rebases the runner onto this same runRoot (sandbox.WithWorkBase)"). A bare
# `grep -qF 'sandbox.WithWorkBase'` therefore CANNOT tell an applied mutation from an unapplied one. Every
# check below is anchored at func-body indentation, where a comment line cannot satisfy it.
#
#	⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION — MEASURE THE PROPERTY.

if ! perl -0ne 'exit(index($_, "\trunner, err := sandbox.WithWorkBase(e.runner, runRoot)\n\tif err != nil {\n\t\tsw.event(\"error\", map[string]string{\"error\": \"compute: refusing to run — \" + err.Error()})\n\t\treturn\n\t}\n") >= 0 ? 0 : 1)' "$f"; then
    echo "mutant g-rest-e: the handler's rebase-and-refuse block is not at the expected site — the mutant has ROTTED; re-author it against the compute handler's current runner composition" >&2
    exit 1
fi
before_live="$(grep -c '^	runner, err := sandbox\.WithWorkBase(' "$f" || true)"
if [ "${before_live}" != "1" ]; then
    echo "mutant g-rest-e: expected exactly ONE live rebase before the mutation, found ${before_live}" >&2
    exit 1
fi

# The `_ = runRoot` is NOT cosmetic and NOT a weakening: without it Go refuses the file for "declared and
# not used", and a mutation that cannot compile certifies nothing (`docs/03` §3). It is also exactly what
# makes this defect shippable — the run root is still created, still destroyed, and simply no longer has
# anything to do with where the generated code goes. THAT is the finding: the two ends came apart silently.
perl -0pi -e 's#\trunner, err := sandbox\.WithWorkBase\(e\.runner, runRoot\)\n\tif err != nil \{\n\t\tsw\.event\("error", map\[string\]string\{"error": "compute: refusing to run — " \+ err\.Error\(\)\}\)\n\t\treturn\n\t\}\n#\t// MUTANT g-rest-e: the handler runs the jail WITHOUT rebasing it onto the tree it destroys\n\trunner := e.runner\n\t_ = runRoot\n#' "$f"

# --- THE SELF-CHECK, AGAINST CODE AT ITS OWN INDENTATION. --------------------------------------------
grep -qF 'MUTANT g-rest-e' "$f" || { echo "mutant g-rest-e: marker not present after mutation" >&2; exit 1; }

after_live="$(grep -c '^	runner, err := sandbox\.WithWorkBase(' "$f" || true)"
if [ "${after_live}" != "0" ]; then
    echo "mutant g-rest-e: the live rebase survives (${after_live}) — the mutation did not land" >&2
    exit 1
fi
after_plain="$(grep -c '^	runner := e\.runner$' "$f" || true)"
if [ "${after_plain}" != "1" ]; then
    echo "mutant g-rest-e: expected exactly ONE unrebased \`runner := e.runner\` after the mutation, found ${after_plain}" >&2
    exit 1
fi

# OVER-APPLY: the destruction the handler defers must be UNTOUCHED. If the mutation reached it, the RED
# would be about a missing cleanup rather than about a missing rebase, and this mutant would prove something
# wider than it claims.
if ! grep -qF 'defer cleanup()' "$f"; then
    echo "mutant g-rest-e: the handler's \`defer cleanup()\` was disturbed — over-applied" >&2; exit 1
fi
if ! grep -qF 'runner.Run(ctx, code, corpusDir, scratchDir, e.limits)' "$f"; then
    echo "mutant g-rest-e: the handler no longer runs the code through \`runner\` — over-applied, or the mutant has ROTTED" >&2; exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-rest-e: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-rest-e applied: the compute handler runs the jail without rebasing it onto the tree it destroys"
