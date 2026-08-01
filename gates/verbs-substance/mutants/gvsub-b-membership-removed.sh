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

# RE-AUTHORED 2026-08-01 at the 24GROUND-P2 review: `beae5378` replaced `grounding.Citable(cite, known)`
# with `grounding.ResolveCitation(cite, known)`, so the anchor moved and this mutant ROTTED. Substance
# unchanged — the citation-keep predicate is neutered so nothing survives.
if [ "$(grep -cF 'if id, ok := grounding.ResolveCitation(cite, known); ok {' "${f}")" != "1" ]; then
    echo "gvsub-b-membership-removed: the citation predicate is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'kept = append(kept, id)' "${f}")" != "1" ]; then
    echo "gvsub-b-membership-removed: the resolved-id append is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

perl -pi -e 's#if id, ok := grounding\.ResolveCitation\(cite, known\); ok \{#if false { // MUTANT gvsub-b: no citation is ever kept#' "${f}"
# `cite` stays referenced inside the dead block so the range variable is still used and services/agent
# STILL BUILDS — the gate catches the blanking by the missing surviving citation, not by a compile error.
perl -pi -e 's#kept = append\(kept, id\)#kept = append(kept, cite)#' "${f}"

# Verify against CODE: the keep predicate must now be dead, and the real one gone.
grep -qF 'MUTANT gvsub-b' "${f}" || { echo "gvsub-b-membership-removed: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'if false { // MUTANT gvsub-b' "${f}")" != "1" ]; then
    echo "gvsub-b-membership-removed: the dead predicate was not written exactly once" >&2
    exit 1
fi
if grep -qF 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "gvsub-b-membership-removed: the citable predicate is still consulted" >&2
    exit 1
fi
# ADDED 2026-08-01 with the re-authoring: a compile-fail RED certifies nothing.
if ! buildout=$(go build ./services/agent/ 2>&1); then
    echo "gvsub-b-membership-removed: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
