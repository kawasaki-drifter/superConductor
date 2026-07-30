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
# RE-AUTHORED 2026-07-30: 24GROUND-P1 replaced `if known[cite]` with `if grounding.Citable(cite, known)`.
# The mutation is unchanged in substance — the citation-keep predicate is neutered so nothing survives.
set -eu

f="services/agent/answer.go"
[ -f "${f}" ] || { echo "gvsub-b-membership-removed: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if grounding.Citable(cite, known) {' "${f}")" != "1" ]; then
    echo "gvsub-b-membership-removed: the citation predicate is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -pi -e 's#if grounding\.Citable\(cite, known\) \{#if false { // MUTANT gvsub-b: no citation is ever kept#' "${f}"

# Verify against CODE: the keep predicate must now be dead, and the real one gone.
grep -qF 'MUTANT gvsub-b' "${f}" || { echo "gvsub-b-membership-removed: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'if false { // MUTANT gvsub-b' "${f}")" != "1" ]; then
    echo "gvsub-b-membership-removed: the dead predicate was not written exactly once" >&2
    exit 1
fi
if grep -qF 'grounding.Citable(cite, known)' "${f}"; then
    echo "gvsub-b-membership-removed: the citable predicate is still consulted" >&2
    exit 1
fi
exit 0
