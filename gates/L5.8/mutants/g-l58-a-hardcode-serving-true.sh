#!/usr/bin/env sh
# MUTANT (G-L58-a) — GET /v1/code's `serving`/`model` are HARDCODED true/non-empty regardless of
# whether e.bind(ctx) actually verifies the artefact. This is the first defect CONTRACT.md's own
# "Mutants — deferred to acceptance" section names: "hardcode serving: true regardless of the lever
# (must red)" — S1's entire rail-entry decision made against a status read that lies about the one
# field it is gated on (docs/04 "asserted, not measured," one level up).
#
# Injected as a straight line-replacement in cmd/scd/code.go's status() — the binary still builds,
# boots and serves (the if-block below the two mutated lines is untouched, so a successful bind still
# overwrites `model` with the real name; only the FAILURE path now lies). G-L58-a must go RED on call
# 2 (lever armed, the gate expects serving=false, model="" — the mutant still reports serving=true,
# model="fixture-code").
set -eu

perl -0777 -pi -e 's/\tserving := false\n\tmodel := ""\n/\tserving := true\n\tmodel := "fixture-code"\n/' cmd/scd/code.go

# Verify against CODE (comments are not evidence): the hardcoded assignment must now be present.
if ! grep -qF 'serving := true' cmd/scd/code.go; then
    echo "g-l58-a-hardcode-serving-true: mutation did not apply (serving)" >&2
    exit 1
fi
if ! grep -qF 'model := "fixture-code"' cmd/scd/code.go; then
    echo "g-l58-a-hardcode-serving-true: mutation did not apply (model)" >&2
    exit 1
fi
exit 0
