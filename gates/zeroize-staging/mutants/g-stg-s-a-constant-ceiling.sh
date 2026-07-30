#!/usr/bin/env sh
# MUTANT for G-STG-s (ANTI-VACUITY: an ORDINARY corpus must still reopen and serve — CONTRACT.md §13, and
# §9 for why the bound is a question about THIS BOX and never a number somebody picked).
#
# THE DEFECT: the cheapest green for 24COST-P1 is a constant ceiling. A bound of `4<<20` refuses the 1 PiB
# sparse artefact, refuses the 2 GiB one, costs one comparison, needs no statfs and no reasoning about which
# volume the corpus lands on — and every arm of G-STG-r and G-STG-u passes over it.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is `docs/01` §7's over-refusal and `24STAGE-P4`'s
# refusal-used-as-an-excuse, one axis over, and it is the recorded reason `overwriteInfeasible` compares
# against the VOLUME on the destruction side of the very same artefact. A bound achieved by refusing corpora
# bricks POST /v1/provision/ingest for the corpora this appliance exists to hold, and it does it silently:
# the operator reads a refusal that names a number nobody can change.
#
# RE-ANCHORED 2026-07-30 AT THE ACCEPTANCE OF `24COST-P2` — ROT CLASS: *the anchor pins a line the fix MOVED*
# (builder's `H-r10-1`, REPORT-24COST-P2-24STAGE-P8-builder.md §6). This mutant used to rewrite
# `if fi.Size() > available {` in `staged_read.go`. BR-3 moved the COMPARISON into `core/artefact.ReadWhole`
# — the one home over ten sites — and left behind in `staged_read.go` only the part that is genuinely local:
# WHAT THE BOUND IS. That split is the right one and it makes this mutant SHARPER rather than merely
# relocated: a constant ceiling is now expressible as exactly what it is, a wrong answer from `readBound`,
# with the enforcement mechanism untouched. The mutation is at the SITE that decides the number.
#
# EFFECT: the ordinary 8 MiB corpus the product itself built is REFUSED by `ReadWhole`'s comparison against a
# 4 MiB bound -> G-STG-s RED on its control arm. G-STG-r stays green (1 PiB is refused by a constant too) and
# G-STG-u stays green (so is 2 GiB, and the read is still not attempted) — which is exactly the point: the
# two finding-gates cannot tell a bound from a ceiling, and this control is the only thing that can.
set -eu

f="services/knowledge/staged_read.go"
[ -f "${f}" ] || { echo "mutant g-stg-s-constant-ceiling: ${f} missing" >&2; exit 1; }

# Anchored on the SITE — `readBound`'s own return — and not on a tree-wide count of an idiom. That is the
# repair the builder's H-r10-1 prescribes for the count-collision class, and it applies to this class too:
# `return available, nil` is one line of one named function, and the enclosing-function anchor above says
# WHICH function, so a second copy elsewhere cannot silently become this mutant's target.
if [ "$(grep -cF 'func readBound(path, corpusDir string) (int64, error) {' "${f}")" != "1" ]; then
    echo "mutant g-stg-s-constant-ceiling: readBound is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	available, ok := availableBytes(corpusDir)' "${f}")" != "1" ]; then
    echo "mutant g-stg-s-constant-ceiling: the volume query is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	return available, nil' "${f}")" != "1" ]; then
    echo "mutant g-stg-s-constant-ceiling: the bound's answer is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# The statfs is still TAKEN and its failure is still a refusal — only the ANSWER becomes a number somebody
# picked. `_` on the value keeps the compiler quiet exactly as a shipped trim would; a mutant that left
# `available` declared and unused would be a compile-fail, and a compile-fail RED certifies nothing.
perl -0pi -e 's#\Q	available, ok := availableBytes(corpusDir)\E#\t_, ok := availableBytes(corpusDir) // MUTANT g-stg-s-constant-ceiling#' "${f}"
perl -0pi -e 's#\Q	return available, nil\E#\treturn 4 << 20, nil // MUTANT g-stg-s-constant-ceiling: a corpus is surely smaller than 4 MiB#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
if [ "$(grep -cF 'MUTANT g-stg-s-constant-ceiling' "${f}")" != "2" ]; then
    echo "mutant g-stg-s-constant-ceiling: both edits must land; marker count is not 2" >&2
    exit 1
fi
if grep -qF 'return available, nil' "${f}"; then
    echo "mutant g-stg-s-constant-ceiling: the volume is still the bound — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'return 4 << 20, nil' "${f}")" != "1" ]; then
    echo "mutant g-stg-s-constant-ceiling: the constant ceiling was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE STATFS MUST STILL BE TAKEN, so a failure to read the volume is still a refusal and this mutant does
#    not accidentally also delete readBound's "I could not establish it" arm — a DIFFERENT property
#    (obligation 12's direction-of-being-wrong) which would make the RED ambiguous between two findings.
if ! grep -qF 'availableBytes(corpusDir)' "${f}"; then
    echo "mutant g-stg-s-constant-ceiling: over-applied — the volume query was disturbed" >&2
    exit 1
fi
if ! grep -qF 'the free space on the mission' "${f}"; then
    echo "mutant g-stg-s-constant-ceiling: over-applied — the unestablishable-bound refusal was disturbed" >&2
    exit 1
fi
#  - THE ENFORCEMENT MECHANISM MUST BE UNTOUCHED. This mutant's claim is that a bound and a CEILING are
#    different things; the comparison, the LimitReader and the entry-type refusal all live in the one home
#    now (BR-3), and a mutant that reached into it would be g-stg-u's or g-stg-t's under another name.
if ! git diff --quiet HEAD -- core/artefact/read.go; then
    echo "mutant g-stg-s-constant-ceiling: over-applied — the one home (core/artefact) was modified; this" >&2
    echo "  mutant changes only WHAT THE BOUND IS, never how it is enforced" >&2
    exit 1
fi
#  - the destruction side's own volume bound is a DIFFERENT mechanism with its own gate (G-STG-l); this
#    mutant must not touch it or the RED would be shared out between two findings.
if ! git diff --quiet HEAD -- services/knowledge/seal_db.go services/knowledge/staging_shred.go; then
    echo "mutant g-stg-s-constant-ceiling: over-applied — the destruction's own bound was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: two lines out, two in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-s-constant-ceiling: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation swaps exactly the volume for a constant:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-s-constant-ceiling: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-s-constant-ceiling applied: the bound is a constant, not a question about this box"
