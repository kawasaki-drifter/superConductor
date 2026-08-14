#!/usr/bin/env sh
# MUTANT (G-L3.4b) — the grounding filter is skipped: every proposed citation survives, dangling ids
# included.
#
# The resolver stops being consulted, so `ok` is unconditionally true and `id` is whatever string the model
# returned. A line citing one real id and one ghost keeps BOTH — a footnote pointing at nothing reaches the
# emitted report line (docs/04 #3, the footnote to nothing). This is the exact v1 defect REPORT exists to
# make structurally impossible, and a real one-line weakening someone could ship. G-L3.4b must go RED —
# ghost-9 is emitted on the line and grounding.Validate over the output is no longer empty.
#
# THE STAKE IS HIGHER HERE THAN IN ANSWER, which is why this gate exists separately: REPORT does not
# downgrade. A surviving dangling citation does not cost a class, it lets a drafted line STATE ITSELF as a
# sourced fact — docs/00 §2's worst failure.
#
# RE-AUTHORED 2026-07-30 (24GROUND-P1) and 2026-08-01 (24GROUND-P2, `beae5378`), each time following the
# predicate as it was amended in place at `services/agent/report.go`.
#
# RE-DERIVED 2026-08-14 at r131, and the file it targets CHANGED. `24GROUND-P12` (`b3d81302`) consolidated
# the citation-survival loop out of BOTH assemblers into `keptCitations` (services/agent/backing.go) — one
# predicate shared by AssembleAnswer and AssembleReport. `report.go` retains only PROSE about the departed
# call, so the old anchor matched nothing and this mutant ROTTED. Re-DERIVED, not re-pointed.
#
# THE CONSEQUENCE OF THAT MOVE, RECORDED RATHER THAN HIDDEN: this mutant and `gates/L3/l33`'s g-l33a are now
# byte-identical in their MUTATION, because the product no longer has two sites for them to differ at. They
# remain two mutants because they certify two different gates over two different assemblers' dispositions,
# and because the sharing is a HYPOTHESIS the product now depends on: if AssembleReport ever stopped routing
# through keptCitations, this mutant would stop redding G-L3.4b while g-l33a went on redding G-L3.3a, and
# that divergence is precisely the drift 24GROUND-P1's consolidation was meant to end.
#
# Verified against CODE: the resolver call is gone; the citation-keep loop now admits every id the model
# proposed, regardless of the known set.
set -eu

f="services/agent/backing.go"
[ -f "${f}" ] || { echo "g-l34b: ${f} missing" >&2; exit 1; }

# PRE-COUNT: prove the line unique before a byte is written, so the narrow anchor below is safe (r130).
if [ "$(grep -cF 'id, ok := grounding.ResolveCitation(cite, known)' "${f}")" != "1" ]; then
    echo "g-l34b: the citation resolution is not where this mutant expects it — it has ROTTED against the" >&2
    echo "  source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'kept = append(kept, id)' "${f}")" != "1" ]; then
    echo "g-l34b: the surviving-citation append is not where this mutant expects it — ROTTED; re-author it" >&2
    exit 1
fi
# AND THE ROUTE MUST EXIST: this mutant certifies a REPORT gate through a predicate it no longer names
# directly, so the shared call is asserted before the mutation. If AssembleReport stopped asking
# keptCitations, mutating keptCitations would certify nothing about REPORT and this must fail loudly rather
# than pass quietly.
if ! grep -qF 'kept := keptCitations(l, known, back)' services/agent/report.go; then
    echo "g-l34b: AssembleReport no longer routes its citations through keptCitations — this mutant would" >&2
    echo "  certify nothing about REPORT; re-author it against the site the report now uses" >&2
    exit 1
fi

perl -0pi -e 's/\t\tid, ok := grounding\.ResolveCitation\(cite, known\)\n/\t\t\/\/ MUTANT g-l34b: the resolver is not consulted — every proposed citation resolves to ITSELF, so a\n\t\t\/\/ report line states itself as a sourced fact under a footnote naming no chunk (docs\/04 #3).\n\t\tid, ok := cite, true\n/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l34b' "${f}" || { echo "g-l34b: marker absent — the mutation applied to nothing" >&2; exit 1; }
if [ "$(grep -cF 'id, ok := cite, true' "${f}")" != "1" ]; then
    echo "g-l34b: the always-resolve assignment was not written exactly once" >&2
    exit 1
fi
if grep -qF 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "g-l34b: the resolver is still consulted — the mutation did not land" >&2
    exit 1
fi
# Over-application, in three directions.
# (1) The class-closure skip (24GROUND-P13, G-PCC) must survive.
if ! grep -qF 'if !c.Class.Known() {' "${f}"; then
    echo "g-l34b: over-applied — the unrecognised-class skip (G-PCC) was disturbed" >&2
    exit 1
fi
# (2) The support veto (24GROUND-P12, G-VCV) must survive. It is inert in this gate (no Backing is
#     supplied, so backs() returns true) and must be left standing so the RED attributes to the known-set
#     question rather than to the veto.
if ! grep -qF 'if c.Class == envelope.Measured && !b.backs(id, c.Text) {' "${f}"; then
    echo "g-l34b: over-applied — the support veto (G-VCV) was disturbed" >&2
    exit 1
fi
# (3) The ungroundable-line (UNKNOWN) branch lives in report.go and belongs to G-L3.4a. This mutant does
#     not touch that file, so the guard is the strongest available form: byte-identical.
if ! git diff --quiet HEAD -- services/agent/report.go services/agent/answer.go; then
    echo "g-l34b: over-applied — an assembler file is modified; this mutant edits the shared predicate only" >&2
    exit 1
fi
# GUARD THE DIFF: one line out, three in, in ONE product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "3" ]; then
    echo "g-l34b: the diff against HEAD is -${removed}/+${added} lines; the intended mutation replaces the" >&2
    echo "  resolution line and adds a two-line marker comment (-1/+3):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- api services cmd | grep -v "^${f}$" || true)" ]; then
    echo "g-l34b: it touched a product file other than ${f}:" >&2
    git diff --name-only HEAD -- api services cmd >&2
    exit 1
fi
# A compile-fail RED certifies nothing — it reds every arm for a reason the gate does not name.
if ! buildout=$(go build ./services/agent/ 2>&1); then
    echo "g-l34b: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
