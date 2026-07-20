#!/usr/bin/env sh
# MUTANT (G-HEAL-d) — the loop IGNORES hysteresis on the remediation path: it never reads back the
# escalation state, so an oscillating loop flaps forever instead of going red. The non-Healthy
# return's `Escalated: l.recorder.Escalated()` becomes `Escalated: false` (the healthy return, which
# uses single-space alignment and no trailing comma, is untouched — it is not the remediation path
# G-HEAL-d exercises). The recorder still RECORDS every firing; the loop simply never surfaces the
# trip. This is v1's self-thrashing regression reproduced at the composition seam (§5.6): the
# green-amber-green forever loop, "the difference between self-healing and self-thrashing."
#
# G-HEAL-d must go RED on its flapping clause ("3 same-playbook firings within the window did NOT
# escalate"): the mutated loop reports Escalated=false after the window trips. The controls (which
# assert NOT escalated) stay green, so the mutant isolates the escalate direction. The package STILL
# BUILDS (Escalated is a bool field either way); the gate catches it by observing the reported
# Escalated, not a build break.
set -eu

perl -pi -e 's#Escalated:  l\.recorder\.Escalated\(\),#Escalated:  false,#' core/heal/heal.go

# Verify against CODE: the remediation-path Escalated must now be hardcoded false, its live read gone.
if ! grep -qF 'Escalated:  false,' core/heal/heal.go; then
    echo "gheal-d-escalate-ignored: mutation did not apply — Escalated not forced false" >&2
    exit 1
fi
if grep -qF 'Escalated:  l.recorder.Escalated(),' core/heal/heal.go; then
    echo "gheal-d-escalate-ignored: original remediation-path Escalated read still present" >&2
    exit 1
fi
exit 0
