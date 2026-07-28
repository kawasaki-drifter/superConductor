#!/usr/bin/env sh
# MUTANT (G1.3j) — reproduce the 867a6ea boot-seam regression: run.sh DISCARDS the caller's SC_LOADOUT
# and always self-provisions its own olmo3 default (OPEN-FINDINGS 24LOADOUT-P1 · docs/00 §3).
#
# The shippable defect this reproduces, verbatim from history: the 867a6ea rewrite dropped the
# caller-loadout pass-through, so `just run` unconditionally re-provisioned from ${model}
# (olmo3-instruct:7b) and launched scd with SC_LOADOUT set to THAT — the served tier bound to run.sh's
# weights, not the caller's. Consequence (the finding): every L1.3 swap/label livegate boots through
# `just run`, so their loadouts never reach the served producer.
#
# The fix (a) under test is run.sh's step-3 honour branch:
#     if [ -n "${SC_LOADOUT:-}" ]; then loadout="${SC_LOADOUT}" ... else <self-provision from ${model}> fi
# This mutant forces that condition permanently FALSE, so the else (self-provision) branch always runs —
# exactly the pre-fix behaviour. The served producer.model becomes olmo3-instruct:7b (the default), and
# G1.3j's main observer (which handed run.sh a SENTINEL loadout via SC_LOADOUT) reds at the equality
# check for the RIGHT reason: the boot seam threw the caller loadout away.
#
# The control (TestG13j_control_DirectBootServesSentinel) boots scd DIRECTLY, bypassing run.sh, so it is
# UNAFFECTED by this mutation and stays green — which is why the .gate targets ONLY the observer.
#
# Touches a TRACKED non-gate file (scripts/run.sh), so mutants.sh temp-commits then git-checkout-restores
# it. Verifies the edit landed against CODE (the condition), never a comment.
set -eu

python3 - <<'PY'
import io, sys

path = "scripts/run.sh"
# The step-3 honour-branch condition. `-n "${SC_LOADOUT:-}"` is unique to line ~116; preflight uses -z.
anchor = 'if [ -n "${SC_LOADOUT:-}" ]; then'
mutant = 'if [ -n "" ]; then'  # always false -> always self-provision (the 867a6ea drop)

with io.open(path, encoding="utf-8") as f:
    src = f.read()
if anchor not in src:
    sys.exit("g13j mutant: honour-branch anchor not found in %s" % path)
if src.count(anchor) != 1:
    sys.exit("g13j mutant: honour-branch anchor not unique in %s (count=%d)" % (path, src.count(anchor)))
with io.open(path, "w", encoding="utf-8") as f:
    f.write(src.replace(anchor, mutant, 1))
PY

# Verify against CODE: the honour condition is gone and the always-false form is present.
if grep -q 'if \[ -n "\${SC_LOADOUT:-}" \]; then' scripts/run.sh; then
    echo "g13j: honour-branch condition still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'if \[ -n "" \]; then' scripts/run.sh; then
    echo "g13j: always-false condition not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
