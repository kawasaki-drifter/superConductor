#!/usr/bin/env sh
# MUTANT for G-PT-k (THE BOUND BELONGS TO THE DESTRUCTION — 24STAGE-P6, obligation 12).
#
# THE DEFECT: `descriptorRefusal` asks whether the object it opened is a REGULAR FILE — which is exactly right,
# and exactly what 24STAGE-P3 asked for — and stops there. `IsRegular()` is not WRONG about a hard link; it is
# RIGHT about it, and that is the whole reason 24STAGE-P4 was a HIGH: the entry is a bona fide regular file with
# one perfectly ordinary path, whose bytes simply also have a name outside anything this destruction was pointed
# at. O_NOFOLLOW cannot see it — there is nothing to follow — so with this one check gone the destruction has no
# containment bound of any kind at this entry point.
#
# It is the shape anyone writes, and it is the shape this project shipped twice: once in the traversal
# (24STAGE-P4, prover pass 39, measured <nil> with the operator's file overwritten and Gone=(true,<nil>)) and
# then again at the destruction (24STAGE-P6, prover pass 41, four escapes at four fixed names, and HTTP 422
# "nothing written" while their file became 1984 bytes of crypto/rand).
#
# The long comment above descriptorRefusal — which measures why O_NOFOLLOW cannot replace this check and why
# this check cannot replace O_NOFOLLOW — IS LEFT STANDING ON PURPOSE (docs/04 #5).
#
# EFFECT: the hard-linked artefact is overwritten with crypto/rand at every name it has and the call reports nil
# -> G-PT-k RED (the second-name arm).
set -eu

s="services/knowledge/seal_db.go"
[ -f "${s}" ] || { echo "mutant g-pt-k-type-only: ${s} missing" >&2; exit 1; }

anchor='	names, ok := hardLinkCount(fi)'
if ! grep -qxF "${anchor}" "${s}"; then
    echo "mutant g-pt-k-type-only: descriptorRefusal's link count is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	names, ok := hardLinkCount(fi)\E\n.*?\Qdirectory the product owns", path, names)\E\n\Q	}\E\n#\t// MUTANT g-pt-k-type-only: the descriptor is checked for being a REGULAR FILE and nothing else.\n#s' "${s}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-pt-k-type-only' "${s}" || { echo "mutant g-pt-k-type-only: marker not present" >&2; exit 1; }
# Two DELETION post-checks (H-p3-7 — a deletion that did not happen looks exactly like one that did), both as
# exact strings rather than counts: staging_shred.go has its own `names, ok := hardLinkCount(info)` for the
# traversal, and a count guard over an idiom that recurs is the rot class the builder diagnosed at
# REPORT-24STAGE-P6-builder.md §4 in another of this reviewer's mutants.
if grep -qxF "${anchor}" "${s}"; then
    echo "mutant g-pt-k-type-only: descriptorRefusal's link count SURVIVES — the mutation did not land." >&2
    exit 1
fi
if grep -qF 'is a regular file with %d names (hard links)' "${s}"; then
    echo "mutant g-pt-k-type-only: the multiple-names refusal SURVIVES — the mutation did not land." >&2
    exit 1
fi
# ...and so must the "count could not be read" refusal, which is the same obligation's other half.
if grep -qF 'whose NUMBER OF NAMES cannot be read on this platform' "${s}"; then
    echo "mutant g-pt-k-type-only: the unreadable-count refusal SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application. Everything else on this path must be intact, or the mutant reds the gate for another
# gate's reason: the entry-TYPE half of descriptorRefusal, the call to it, its RETURN before the unlink, the
# feasibility refusal beside it (G-STG-l / G-PT-j's subjects) and obligation 11's flags.
grep -qF 'if !fi.Mode().IsRegular() {' "${s}" ||
    { echo "mutant g-pt-k-type-only: over-applied — descriptorRefusal's entry-type check was disturbed" >&2; exit 1; }
if ! perl -0ne 'exit(index($_, "} else if refusal := descriptorRefusal(t.display, fi); refusal != nil {\n\t\t\t_ = f.Close()\n\t\t\treturn refusal") >= 0 ? 0 : 1)' "${s}"; then
    echo "mutant g-pt-k-type-only: over-applied — the descriptor refusal no longer returns before the unlink;" >&2
    echo "  that is g-pt-k-the-refusal-is-recorded-and-shredded-anyway's subject, not this one." >&2
    exit 1
fi
grep -qF 'if refusal := overwriteInfeasible(t.display, fi); refusal != nil {' "${s}" ||
    { echo "mutant g-pt-k-type-only: over-applied — the feasibility refusal was disturbed" >&2; exit 1; }
grep -qxF 'const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK' services/knowledge/staging_links_unix.go ||
    { echo "mutant g-pt-k-type-only: over-applied — obligation 11's open flags were disturbed" >&2; exit 1; }

# GUARD THE DIFF by ADDED lines, and deliberately not by the removed count: the deleted block is two multi-line
# error MESSAGES, so pinning their line count pins prose that any contract amendment may reword — and a guard
# pinned to a line a live row will change ACCUSES THE FIX (REPORT-24STAGE-P4-24SWEEP-P3-builder.md §4). The
# exact-string deletion checks above are what prove the mutation landed.
added="$(git diff -U0 HEAD -- "${s}" | grep -c '^+[^+]' || true)"
if [ "${added}" != "1" ]; then
    echo "mutant g-pt-k-type-only: the mutation ADDED ${added} lines, not the single marker comment:" >&2
    git diff -U0 HEAD -- "${s}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant g-pt-k-type-only: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-pt-k-type-only: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pt-k-type-only applied: the destruction's bound is the entry TYPE and nothing about the bytes"
