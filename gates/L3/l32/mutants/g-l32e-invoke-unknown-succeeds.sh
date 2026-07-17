#!/bin/sh
# MUTANT (G-L3.2e) — Invoke of an UNREGISTERED name silently succeeds.
#
# A registry that lets an unknown name no-op to success is exactly how a phantom passes for real:
# the operator asks for a tool that was never built and gets no signal it is missing. This mutant
# turns the not-registered error into a silent `return nil, nil`. G-L3.2e must go RED.
#
# Verified against CODE: the not-registered error must be GONE. Run from the repo root.
set -eu
f=services/agent/registry.go

perl -pi -e 's/return nil, fmt\.Errorf\("agent: tool %q not registered", name\)/return nil, nil/' "$f"

if grep -q 'not registered' "$f"; then
    echo "g-l32e: the unregistered-name error is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
