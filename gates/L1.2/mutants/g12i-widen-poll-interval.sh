#!/usr/bin/env sh
# MUTANT (G1.2i) — the RSS sampling interval must stay tight enough to bound kill latency.
#
# Widen the watchdog's poll interval from 100 ms to 6 s. The RSS watchdog STILL fires — a sustained
# over-budget process is still killed with Outcome==oom — but only on the next poll, ~6 s later, which
# is past G1.2i's killLatencyBound (3 s). This is the load-bearing distinction from g12e: g12e disables
# the kill entirely (outcome ≠ oom); THIS mutant leaves the kill working but SLOW, and G1.2i must still
# go red, because the honest bound (docs/01 §8) claims the sustained allocator is killed PROMPTLY, not
# merely eventually. 6 s sits above the 3 s bound and below the probe's 10 s hold, so the kill is a real
# RSS oom (not a wall timeout, not a completed run) — it just arrives too late.
#
# NOTE the mutant is agnostic to how the interval is spelled: it targets the `pollInterval` const the
# gate does NOT scan for (G1.2i observes latency, never the constant). If the builder renames or
# restructures this, the finalization rule (PLAN.md) applies: relocate the mutation, keep the effect.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/L1.2  (livegate)
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g12i: ${target} missing — L1.2 unbuilt." >&2
    exit 1
fi

perl -i -pe 's/const pollInterval = 100 \* time\.Millisecond/const pollInterval = 6 * time.Second \/\/ MUTANT-me poll interval widened past killLatencyBound/' "${target}"

# Verify against CODE, not a comment (docs/04 #5).
if ! grep -q 'MUTANT-me poll interval widened' "${target}"; then
    echo "g12i: the widen-poll-interval mutation did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
if grep -q 'pollInterval = 100 \* time.Millisecond' "${target}"; then
    echo "g12i: the 100ms pollInterval is still present — the interval was not widened" >&2
    exit 1
fi
exit 0
