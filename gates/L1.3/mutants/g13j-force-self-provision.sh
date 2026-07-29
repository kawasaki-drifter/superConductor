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

# RE-AUTHORED 2026-07-29 (OPEN-FINDINGS 24RUN-P2). The first version anchored on the bare CONDITION
# `if [ -n "${SC_LOADOUT:-}" ]; then` and required it UNIQUE. That was true when written and stopped
# being true at 2b6293a, which legitimately added a SECOND occurrence — the step-7b serve probe, itself
# the 24LOADOUT-P2 fix — so the mutant died with "anchor not unique (count=2)" and G1.3j, the standing
# observer of this seam, had no working mutant for 39 commits. Nobody saw it because `--apply-all` runs
# in ci mode and DEFERRED every livegate mutant before ever trying to apply it (fixed alongside this).
#
# The anchor is now the honour BRANCH, named by the assignment only it contains (run.sh:121
# `loadout="${SC_LOADOUT}"`), not a condition the script is free to reuse elsewhere. Same correction
# shape as the gates/verbs re-author: name the target literally, assert it present and unique BEFORE
# substituting, and fail loudly on the next reshape rather than silently matching something adjacent.
# Only step 3 is mutated — step-7b's probe is a different seam and the 867a6ea defect did not touch it.
python3 - <<'PY'
import io, sys

path = "scripts/run.sh"
# The step-3 honour BRANCH: the condition PLUS the assignment that identifies it. The condition alone
# is not unique (step-7b's serve probe reuses it, since 2b6293a); the two lines together are.
anchor = 'if [ -n "${SC_LOADOUT:-}" ]; then\n  loadout="${SC_LOADOUT}"'
mutant = 'if [ -n "" ]; then\n  loadout="${SC_LOADOUT}"'  # always false -> always self-provision (867a6ea)

with io.open(path, encoding="utf-8") as f:
    src = f.read()
n = src.count(anchor)
if n != 1:
    sys.exit("g13j mutant: the step-3 honour branch (condition + loadout assignment) is not unique in "
             "%s (count=%d) — run.sh has been reshaped; re-author this mutant against it." % (path, n))
with io.open(path, "w", encoding="utf-8") as f:
    f.write(src.replace(anchor, mutant, 1))
PY

# Verify against CODE (never a comment), and against the BRANCH — not the condition. A bare
# `grep -q 'if [ -n "${SC_LOADOUT:-}" ]'` would now find step-7b's serve probe and declare the mutation
# failed even when it landed perfectly; that is the same shape of mistake as the anchor above.
python3 - <<'PY'
import io, sys

with io.open("scripts/run.sh", encoding="utf-8") as f:
    src = f.read()
if 'if [ -n "${SC_LOADOUT:-}" ]; then\n  loadout="${SC_LOADOUT}"' in src:
    sys.exit("g13j: the step-3 honour branch is still live — mutation did not apply")
if 'if [ -n "" ]; then\n  loadout="${SC_LOADOUT}"' not in src:
    sys.exit("g13j: the always-false honour branch was not injected — mutation did not apply")
PY
exit 0
