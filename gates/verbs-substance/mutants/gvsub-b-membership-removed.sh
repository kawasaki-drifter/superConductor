#!/usr/bin/env sh
# MUTANT (G-VSUB-b) — the corpus-known-set membership check is GONE. In AssembleAnswer's citation loop
# (services/agent/answer.go) `if known[cite] {` becomes `if false {`, so NO citation is ever kept — a
# claim citing a corpus-KNOWN id has its valid citation blanked exactly like a dangling one. The
# known-cited MEASURED claim then has zero surviving citations and is (correctly, by the still-live
# downgrade) dropped to `ungrounded`. The pipeline grounds to NOTHING while pretending to have grounded:
# nothing survives as `measured` with a citation.
#
# G-VSUB-b observes the EFFECT (∃ claim class:"measured" WITH a non-empty citation) and goes RED — the
# accept half that makes G-VSUB-a mean "the downgrade fired", not "everything is ungrounded anyway".
# `known` is a param (unused params are legal) and `cite` stays referenced inside the dead block, so
# services/agent STILL BUILDS — the gate catches the blanking by the missing surviving citation.
set -eu

perl -pi -e 's#if known\[cite\] \{#if false {#' services/agent/answer.go

# Verify against CODE: the membership gate must now be dead, and the real one gone.
if ! grep -qF 'if false {' services/agent/answer.go; then
    echo "gvsub-b-membership-removed: mutation did not apply — membership check not neutered" >&2
    exit 1
fi
if grep -qF 'if known[cite] {' services/agent/answer.go; then
    echo "gvsub-b-membership-removed: original 'if known[cite] {' still present" >&2
    exit 1
fi
exit 0
