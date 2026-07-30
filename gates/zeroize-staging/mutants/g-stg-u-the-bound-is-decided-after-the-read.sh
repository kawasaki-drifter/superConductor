#!/usr/bin/env sh
# MUTANT for G-STG-u (THE READ IS NOT ATTEMPTED — obligation 12, CONTRACT.md §13, OPEN-FINDINGS 24COST-P1).
# EXACTLY ONE HALF: the bound is deleted and the deferred `recover()` is left in place.
#
# THE DEFECT: the reopen still opens the artefact on a descriptor and still stats it, and then reads it
# without asking whether reading it is something this box can carry out. THE PRODUCT'S OWN COMMENT ARGUES
# FOR THIS MUTATION, verbatim at staged_read.go:43-46 — *"io.ReadAll rather than a single make([]byte,
# fi.Size()) deliberately: it grows incrementally, so if the bound above were ever wrong the cost is paid
# gradually and observably"*. Take that sentence at face value and the check above it is redundant. It is
# not: the growth is bounded by nothing and observed by nobody, and the size the artefact CLAIMS is the size
# the box pays.
#
# WHY IT IS A REAL SHIPPABLE DEFECT — AND WHY IT IS THE POINT OF THIS ACCEPTANCE: this exact state was
# MEASURED GREEN against the gate that was supposed to be observing it. The builder's own report
# (REPORT-24COST-P1-24CITE-P1-builder.md §3) records `G-STG-r` GREEN with the frozen mechanism deleted,
# because with the recover in place the 1 PiB panic is caught, `err` names the staging path and the canary
# is readable — every arm satisfied over a product that reads whatever it is handed. Obligation 12 was dead
# code as far as the exam could tell, and §13 said so in prose because no gate could say it in a fixture.
# G-STG-u is the fixture, on the axis the builder found: ALLOCATION, in the middle regime.
#
# EFFECT: `io.ReadAll` consumes the 2 GiB the artefact claims (which it never occupied) -> TotalAlloc delta
# goes from ~1 MiB to ~2 GiB -> G-STG-u RED. G-STG-s stays green (an ordinary corpus is admitted by a bound
# that is not asked, just as it is by one that is). G-STG-r is NOT in this mutant's `.gate` and would not
# terminate under it — `io.ReadAll` over a 1 PiB apparent artefact reads zeroes until the box dies, where
# `os.ReadFile` refuses the allocation immediately; that difference is why the as-shipped mutant restores
# `os.ReadFile` and this one does not.
set -eu

f="services/knowledge/staged_read.go"
[ -f "${f}" ] || { echo "mutant g-stg-u-unbounded: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if berr := readInfeasible(path, fi, corpusDir); berr != nil {' "${f}")" != "1" ]; then
    echo "mutant g-stg-u-unbounded: the bound's consultation is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	fi, serr := f.Stat()' "${f}")" != "1" ]; then
    echo "mutant g-stg-u-unbounded: the descriptor stat is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# The size is still taken (`_` keeps the compiler quiet exactly as a shipped trim would) and the question is
# no longer asked.
# NOTE for whoever edits this next: \Q…\E cannot be used for a multi-line anchor. Inside it a `\n` is
# quoted to a literal backslash-n and the pattern silently matches nothing — measured here, and the runner
# caught it as FAILED TO APPLY, which is the behaviour that stops a rotted mutant from being silent.
perl -0pi -e 's#\tif berr := readInfeasible\(path, fi, corpusDir\); berr != nil \{\n\t\treturn nil, fmt\.Errorf\("knowledge: reopen: %w", berr\)\n\t\}#\t// MUTANT g-stg-u-unbounded: io.ReadAll grows incrementally, so the bound above is redundant#s' "${f}"
perl -0pi -e 's#\Q	fi, serr := f.Stat()\E#\t_, serr := f.Stat() // MUTANT g-stg-u-unbounded#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
if [ "$(grep -cF 'MUTANT g-stg-u-unbounded' "${f}")" != "2" ]; then
    echo "mutant g-stg-u-unbounded: both edits must land; marker count is not 2" >&2
    exit 1
fi
if grep -qF 'readInfeasible(path, fi, corpusDir)' "${f}"; then
    echo "mutant g-stg-u-unbounded: the bound is still consulted — the mutation did not land" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE READ MUST STILL HAPPEN THE SAME WAY. This mutant's claim is about the BOUND, not about the reader;
#    swapping io.ReadAll for os.ReadFile here would be the as-shipped mutant under another name.
if ! grep -qF 'corpus, rerr := io.ReadAll(f)' "${f}"; then
    echo "mutant g-stg-u-unbounded: over-applied — the reader itself was changed" >&2
    exit 1
fi
#  - THE DEFERRED RECOVER MUST SURVIVE, and this is the whole point of the mutant: it deletes ONE half. If
#    the recover went too, this would red G-STG-r and certify nothing about obligation 12 on its own.
if ! grep -qF 'if r := recover(); r != nil {' services/knowledge/sealed_open.go; then
    echo "mutant g-stg-u-unbounded: over-applied — the deferred recover was disturbed; this mutant must" >&2
    echo "  delete exactly one half of the fix" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- services/knowledge/sealed_open.go; then
    echo "mutant g-stg-u-unbounded: over-applied — sealed_open.go was modified" >&2
    exit 1
fi
#  - the NON-REGULAR refusal must survive: it is part of obligation 12 (no size bound binds a FIFO) and it
#    is G-STG-k's subject on the destruction side. A mutant that removed it would red elsewhere.
if ! grep -qF 'if !fi.Mode().IsRegular() {' "${f}"; then
    echo "mutant g-stg-u-unbounded: over-applied — the non-regular refusal was disturbed" >&2
    exit 1
fi
#  - readInfeasible itself must stand: what is deleted is the CALL. Gutting the helper would also silence
#    the volume comparison G-STG-s holds honest.
if ! grep -qF 'if fi.Size() > available {' "${f}"; then
    echo "mutant g-stg-u-unbounded: over-applied — readInfeasible's volume comparison was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: four lines out (the three-line consultation and the stat), two in.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "4" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-u-unbounded: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation drops exactly the bound's consultation:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-u-unbounded: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-u-unbounded applied: the artefact is sized and the size is not asked about"
