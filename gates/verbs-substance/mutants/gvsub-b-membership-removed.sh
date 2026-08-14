#!/usr/bin/env sh
# MUTANT (G-VSUB-b) — the corpus-known-set membership answer stops deciding survival, so a claim citing a
# corpus-KNOWN id has its valid citation blanked exactly like a dangling one. The known-cited MEASURED
# claim then has zero surviving citations and is (correctly, by the still-live downgrade) dropped to
# `ungrounded`. The pipeline grounds to NOTHING while pretending to have grounded: nothing survives as
# `measured` with a citation.
#
# G-VSUB-b observes the EFFECT (∃ claim class:"measured" WITH a non-empty citation) and goes RED — the
# accept half that makes G-VSUB-a mean "the downgrade fired", not "everything is ungrounded anyway".
#
# ITS HISTORY IS A LEDGER OF ONE LINE MOVING FOUR TIMES, and every entry is a real fix landing under it:
#   2026-07-30  24GROUND-P1 replaced `if known[cite]` with `grounding.Citable(cite, known)`.
#   2026-08-01  24GROUND-P2 (`beae5378`) replaced that with `grounding.ResolveCitation(cite, known)`.
#   2026-08-14  24GROUND-P12 (`b3d81302`) MOVED THE WHOLE LOOP OUT OF THE FILE. The citation-survival rule
#               left services/agent/answer.go for `keptCitations` in services/agent/backing.go, so that
#               both assemblers ask both questions — does the citation point somewhere real, AND does what
#               it points at say the thing — in ONE place. This script's anchor, and its `[ -f ]` guard,
#               and every grep in it, still named answer.go; it ROTTED (r129 §6) and is re-authored here.
#
# **THE FILE WAS THE ANCHOR AND THE FILE WAS THE FIX.** The consolidation this mutant lost its grip on is
# the same consolidation that makes the property gateable at all, and there is no way to write this script
# so that a move like that leaves it alone: a mutant names a site, and a site is what a refactor moves.
# What CAN be arranged is that it says so — the `[ -f ]` guard now fails with the search that finds the
# loop again, rather than with "file missing".
#
# THE MUTATION ITSELF, AND IT CHANGED SHAPE, WHICH IS STATED RATHER THAN SLID IN. What stood here forced
# the predicate dead (`if false`) and rewrote the append to keep the range variable referenced — two edits
# in service of one effect, and `if false {` is not something anybody ships. The re-authored form is ONE
# DROPPED `!`: `if !ok { continue }` becomes `if ok { continue }`, so the resolver is still called, still
# answers correctly, and its answer selects exactly the wrong set — valid citations dropped, dangling ones
# carried into the rules below (where the backing veto then refuses them anyway, so nothing survives).
# That is a defect somebody ships, it is the smallest edit that produces the finding's own effect, and it
# leaves the membership call in place so the RED cannot be read as "the predicate was deleted".
set -eu

f="services/agent/backing.go"
if [ ! -f "${f}" ]; then
    echo "gvsub-b-membership-removed: ${f} missing. The citation-survival loop has moved AGAIN — it has" >&2
    echo "  moved twice already (answer.go -> backing.go at 24GROUND-P12). Find it with" >&2
    echo "  \`grep -rn ResolveCitation services/agent/\` and re-author this mutant against the one place" >&2
    echo "  that decides whether a citation survives; do not re-point this path blind." >&2
    exit 1
fi

# THE PRE-COUNT IS THE POINT (see gates/L2.1/mutants/g21d-class-optional.sh, r130): a post-check spelled in
# the same vocabulary as the mutation fails in the same direction as the mutation, so the anchor is
# asserted present EXACTLY ONCE BEFORE anything is written.
before='		id, ok := grounding.ResolveCitation(cite, known)'
n="$(grep -cxF "${before}" "${f}" || true)"
if [ "${n}" != "1" ]; then
    echo "gvsub-b-membership-removed: the citation resolver is not called exactly once in ${f} (found" >&2
    echo "  ${n}) — this mutant has ROTTED against the source it targets; re-author it against whatever" >&2
    echo "  now decides that a citation survives." >&2
    exit 1
fi
guard='		if !ok {'
g="$(grep -cxF "${guard}" "${f}" || true)"
if [ "${g}" != "1" ]; then
    echo "gvsub-b-membership-removed: the resolver's guard is not \`if !ok {\` exactly once in ${f}" >&2
    echo "  (found ${g}) — ROTTED; re-author it." >&2
    exit 1
fi

# The substitution is the GUARD LINE ALONE, and the pre-count above is what makes that safe: `if !ok {`
# at this indent occurs exactly once in the file, asserted before a byte is written. A \Q…\E pattern
# spanning both lines was tried first and did not fire — quotemeta over an embedded newline is not the
# same match perl's line-mode form gives, and a mutation that silently does not apply is the failure
# this whole script is a repair for, so it is the narrow anchor plus the loud pre-count instead.
perl -0pi -e 's/\t\tif !ok \{\n/\t\t\/\/ MUTANT gvsub-b: the membership answer selects exactly the wrong set - one dropped bang.\n\t\tif ok {\n/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT gvsub-b' "${f}" || { echo "gvsub-b-membership-removed: marker absent" >&2; exit 1; }
if grep -qxF "${guard}" "${f}"; then
    echo "gvsub-b-membership-removed: the \`if !ok {\` guard survived — mutation did not apply" >&2
    exit 1
fi
if [ "$(grep -cxF '		if ok {' "${f}")" != "1" ]; then
    echo "gvsub-b-membership-removed: the inverted guard was not written exactly once" >&2
    exit 1
fi
# The resolver must STILL BE CALLED. If the mutation removed it, the RED would read as "the predicate was
# deleted" rather than "its answer stopped deciding", and those are different defects.
if [ "$(grep -cxF "${before}" "${f}")" != "1" ]; then
    echo "gvsub-b-membership-removed: over-applied — the resolver call itself moved. This mutation" >&2
    echo "  inverts the guard and nothing else." >&2
    exit 1
fi
# The two rules BELOW the guard are other units' subjects (PCC-1 / VCV-1) and must be untouched: a
# mutation that took them too would red G-VSUB-b for reasons it did not name.
grep -qF 'if !c.Class.Known() {' "${f}" || {
    echo "gvsub-b-membership-removed: over-applied — the class-closure rule (PCC-1) went with it." >&2; exit 1; }
grep -qF 'if c.Class == envelope.Measured && !b.backs(id, c.Text) {' "${f}" || {
    echo "gvsub-b-membership-removed: over-applied — the backing veto (VCV-1) went with it." >&2; exit 1; }
if ! buildout=$(go build ./services/agent/ 2>&1); then
    echo "gvsub-b-membership-removed: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${f}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "gvsub-b-membership-removed: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi
exit 0
