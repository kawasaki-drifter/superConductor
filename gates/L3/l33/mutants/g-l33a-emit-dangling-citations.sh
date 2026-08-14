#!/usr/bin/env sh
# MUTANT (G-L3.3a) — the grounding filter is skipped: every proposed citation is emitted verbatim,
# including ids absent from the known set.
#
# The resolver stops being consulted, so `ok` is unconditionally true and `id` is whatever string the
# model returned. The loop keeps a citation to `ghost-9` — an id that is not in `known`. That is the
# footnote-pointing-at-nothing laundered into an answer (docs/04 #3, docs/00 §3): the model's proposed
# citation reaches the record with no source behind it. This is the exact v1 defect ANSWER exists to make
# structurally impossible, and it is a real bug someone could ship (one line, and the whole known-set
# question disappears with it). G-L3.3a must go RED — ghost-9 is emitted, and grounding.Validate over the
# output is no longer empty.
#
# RE-AUTHORED 2026-07-30 (24GROUND-P1 amended the predicate: `if known[cite]` became
# `if grounding.Citable(cite, known)`), and the rot was SILENT — the old script's only self-check was a
# NEGATIVE grep for the line it meant to replace, and the product having renamed that line satisfied it.
# The mutation applied to nothing and reported success: docs/04 #3 inside the mechanism built to catch it.
# Every check below is now POSITIVE — it asserts what the mutation WROTE, not what it failed to find.
#
# RE-AUTHORED 2026-08-01 at the 24GROUND-P2 review (`beae5378` — `Citable` became `ResolveCitation`).
#
# RE-DERIVED 2026-08-14 at r131, and the file it targets CHANGED. `24GROUND-P12` (`b3d81302`) consolidated
# the citation-survival loop out of BOTH assemblers into `keptCitations` (services/agent/backing.go) — one
# predicate shared by AssembleAnswer and AssembleReport, which is the fix's whole point. `answer.go` retains
# only PROSE about the departed call, so the old anchor matched nothing and this mutant ROTTED. It is
# re-DERIVED against the source as it now stands, not re-pointed: the mutation is the same DEFECT (the
# resolver is not consulted and the model's own string is taken as the id), expressed at the one site that
# now decides it.
#
# THE CONSEQUENCE OF THAT MOVE, RECORDED RATHER THAN HIDDEN: this mutant and `gates/L3/l34`'s g-l34b are now
# the SAME mutation, because the product no longer has two sites for them to be different at. They remain
# two mutants because they certify two different gates over two different assemblers' dispositions — the
# answer DOWNGRADES, the report UNKNOWNs — and a regression at the shared predicate must be visible in both.
#
# Verified against CODE: the resolver call is gone; the filter admits every string the model returned.
set -eu

f="services/agent/backing.go"
[ -f "${f}" ] || { echo "g-l33a: ${f} missing" >&2; exit 1; }

# PRE-COUNT: prove the line unique before a byte is written, so the narrow anchor below is safe (r130).
if [ "$(grep -cF 'id, ok := grounding.ResolveCitation(cite, known)' "${f}")" != "1" ]; then
    echo "g-l33a: the citation resolution is not where this mutant expects it — it has ROTTED against the" >&2
    echo "  source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'kept = append(kept, id)' "${f}")" != "1" ]; then
    echo "g-l33a: the surviving-citation append is not where this mutant expects it — ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's/\t\tid, ok := grounding\.ResolveCitation\(cite, known\)\n/\t\t\/\/ MUTANT g-l33a: the resolver is not consulted — every proposed citation resolves to ITSELF, so an\n\t\t\/\/ id that is in no chunk of the corpus is emitted as a footnote (docs\/04 #3).\n\t\tid, ok := cite, true\n/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# POSITIVE first: the marker must be in the file, or nothing happened.
grep -qF 'MUTANT g-l33a' "${f}" || { echo "g-l33a: marker absent — the mutation applied to nothing" >&2; exit 1; }
if [ "$(grep -cF 'id, ok := cite, true' "${f}")" != "1" ]; then
    echo "g-l33a: the always-resolve assignment was not written exactly once" >&2
    exit 1
fi
if grep -qF 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "g-l33a: the resolver is still consulted — the mutation did not land" >&2
    exit 1
fi
# Over-application, in three directions. The shared predicate is now where FOUR units meet, so a mutation
# here that disturbs a neighbour reds this gate for another unit's reason and localises nothing.
# (1) The class-closure skip (24GROUND-P13, G-PCC) must survive.
if ! grep -qF 'if !c.Class.Known() {' "${f}"; then
    echo "g-l33a: over-applied — the unrecognised-class skip (G-PCC) was disturbed" >&2
    exit 1
fi
# (2) The support veto (24GROUND-P12, G-VCV) must survive. It is inert in this gate (no Backing is
#     supplied, so backs() returns true), which is exactly why it must be left standing: a RED here must
#     attribute to the known-set question and not to the veto.
if ! grep -qF 'if c.Class == envelope.Measured && !b.backs(id, c.Text) {' "${f}"; then
    echo "g-l33a: over-applied — the support veto (G-VCV) was disturbed" >&2
    exit 1
fi
# (3) The uncited-measured DOWNGRADE lives in answer.go and belongs to G-L3.3b. This mutant no longer
#     touches that file at all, so the guard is the strongest available form: it must be byte-identical.
if ! git diff --quiet HEAD -- services/agent/answer.go services/agent/report.go; then
    echo "g-l33a: over-applied — an assembler file is modified; this mutant edits the shared predicate only" >&2
    exit 1
fi
# GUARD THE DIFF: one line out, three in, in ONE product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "3" ]; then
    echo "g-l33a: the diff against HEAD is -${removed}/+${added} lines; the intended mutation replaces the" >&2
    echo "  resolution line and adds a two-line marker comment (-1/+3):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- api services cmd | grep -v "^${f}$" || true)" ]; then
    echo "g-l33a: it touched a product file other than ${f}:" >&2
    git diff --name-only HEAD -- api services cmd >&2
    exit 1
fi
# A compile-fail RED certifies nothing — it reds every arm for a reason the gate does not name.
if ! buildout=$(go build ./services/agent/ 2>&1); then
    echo "g-l33a: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
