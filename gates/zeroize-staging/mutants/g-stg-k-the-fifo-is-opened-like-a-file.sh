#!/usr/bin/env sh
# MUTANT for G-STG-k (the destruction TERMINATES — CONTRACT.md §8, the builder's hole H-p3-2).
#
# THE SAME MUTATION as g-stg-h-a-symlink-is-the-plaintext-it-names, DELIBERATELY POINTED AT A DIFFERENT
# OBSERVER, and the duplication is the point rather than an oversight — the pattern g-l23r/g-l23s
# established for this project.
#
# `case !info.IsDir():` is one word and it shipped. It has TWO independent effects, they were measured
# separately, and they are gated separately:
#
#   G-STG-h  a symlink is followed OUT of the staging dir and the operator's file is overwritten (a
#            destruction that is too STRONG, and it returns).
#   G-STG-k  a NAMED PIPE is opened O_WRONLY and the call NEVER RETURNS (a destruction that does not
#            terminate at all — /v1/operator/zeroize never answers, and at boot the daemon never serves).
#
# If a future edit makes one of them vacuous, this pair is what says so: both must red under this mutation,
# and if only one does, the other has stopped observing.
#
# EFFECT: ShredStagingDir blocks forever on the fifo; G-STG-k's own 15s bound fires -> G-STG-k RED. (The
# bound is in the GATE and not in this script for the reason the gate's header gives: mutants.sh has no
# timeout, and a mutant that hangs the runner is worse than no mutant at all.)
# RE-AUTHORED 2026-07-30 (24STAGE-P6 acceptance, reviewer's). It MEASURED GREEN at a61d5b2, correctly:
# obligation 12's precondition put `O_NONBLOCK` on the destruction's open, so a fifo handed to shredFile by a
# mutated traversal comes back ENXIO and is refused by name instead of blocking. THE LAW
# (REVIEW-24STAGE-P5-accept.md §2): a mutant that removes only PART of a multi-decision fix MEASURES GREEN.
# The builder measured which decision holds this arm and handed the table over
# (REPORT-24STAGE-P6-builder.md §4): D2, and specifically `O_NONBLOCK` — not the same flag that holds
# g-stg-h, which is why these two remain SEPARATE mutants rather than becoming one.
#
# The pair is still one believable regression: the traversal classifies on `!IsDir` and the destruction opens
# the artefact the way it did for the whole life of the product before 24STAGE-P6.
set -e
# RE-ANCHORED 2026-08-04 (r61) — 24SPILL-P19's CENSUS and 24SPILL-P23's LITTER ARM. The regular-file case no
# longer appends to sc.plaintext: it reads the link count, tallies it and holds the entry in `regulars`,
# with the plaintext set decided after the walk. The symlink case gained an `own` argument, and the switch
# gained a third arm for an appliance-owned root's litter. THE MUTATION IS UNCHANGED IN SUBSTANCE: the
# classification becomes `!info.IsDir()`, so a FIFO is admitted as though it were a file and shredFile's
# blocking open is reached — with O_NONBLOCK removed at the second site, the destruction never returns.
f="services/knowledge/staging_shred.go"
g="services/knowledge/staging_links_unix.go"
[ -f "$f" ] || { echo "mutant g-stg-k: $f missing" >&2; exit 1; }
[ -f "$g" ] || { echo "mutant g-stg-k: $g missing" >&2; exit 1; }

if ! grep -qxF '		case info.Mode().IsRegular():' "$f"; then
    echo "mutant g-stg-k: the entry-type classification not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		case info.Mode().IsRegular():\E.*?\Q			sc.classifyLink(root, entry, own)\E#\t\tcase !info.IsDir(): // MUTANT g-stg-k: !IsDir, as 24STAGE-P3 shipped — a fifo is opened O_WRONLY and the destruction never returns\n\t\t\tregulars = append(regulars, entry)#s' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-k' "$f" || { echo "mutant g-stg-k: marker not present after mutation" >&2; exit 1; }
if grep -qF 'case info.Mode().IsRegular():' "$f"; then
    echo "mutant g-stg-k: the IsRegular classification survives — the mutation did not land" >&2
    exit 1
fi
# The DELETED thing must be gone (H-p3-7): nothing may route a non-regular entry away from shredFile any
# more, or the fifo never reaches the open(2) this mutant is about.
if grep -qF 'sc.classifyLink(root, entry, own)' "$f"; then
    echo "mutant g-stg-k: the traversal still routes symlinks to the classifier — the mutation did not land" >&2
    exit 1
fi
# The walk's switch must now have exactly ONE case ahead of its default, and it must be the `!IsDir` one —
# otherwise some branch still catches a fifo before it reaches shredFile and this mutant proves nothing. (A
# 2-tab `case` line belongs to the traversal's switch only: entryKindName's and classifyLink's are 1 tab.)
# Checked by COUNT, and measured: the first draft of this script asserted the DEFAULT branch was gone, which
# is false — the mutation leaves it in place and merely unreachable for non-directory entries. The script
# refused to apply, which is the failure mode this project wants (loud), but the check was still wrong.
# TWO, NOT ONE, SINCE 24SPILL-P23: the switch gained an `own == applianceOwned` litter arm, so collapsing
# the regular-file and symlink arms into the !IsDir one leaves that arm plus this mutant's own — and the
# `default:` has never been a `case`. The count is a GUARD ON THE DIFF (this mutation must collapse exactly
# two arms, not three), which is why it stays a count and is simply re-measured.
ncase="$(grep -cE '^		case ' "$f")"
if [ "${ncase}" -ne 2 ]; then
    echo "mutant g-stg-k: expected exactly two cases in the traversal's switch after the mutation, found ${ncase}:" >&2
    grep -nE '^		case ' "$f" >&2
    exit 1
fi
grep -qxF '		case !info.IsDir(): // MUTANT g-stg-k: !IsDir, as 24STAGE-P3 shipped — a fifo is opened O_WRONLY and the destruction never returns' "$f" ||
    { echo "mutant g-stg-k: the surviving case is not the !IsDir one — the mutation did not land" >&2; exit 1; }
# ...and the destruction must still be the OPENING one. If shredFile stopped being called the gate would go
# red by returning instantly with a survivor, which is a different defect and G-STG-a's.
grep -qF 'if err := shredClassified(sc.root, e); err != nil {' "$f" ||
    { echo "mutant g-stg-k: over-applied — the plaintext loop no longer calls shredClassified." >&2; exit 1; }

# --- SITE 2: the DESTRUCTION's open blocks again (obligation 12's precondition, 24STAGE-P6) -------------
# `os.OpenFile(path, os.O_WRONLY, 0)` on a named pipe with NO READER blocks until one arrives, which is why
# the bound has to be in the gate: there is no timeout, context or deadline anywhere on this path. O_NOFOLLOW
# is left alone deliberately — g-stg-h is the mutant that removes THAT flag, and this one is about BLOCKING.
anchor2='const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK'
if ! grep -qxF "${anchor2}" "$g"; then
    echo "mutant g-stg-k: the destruction's open flags are not where this mutant expects them — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
perl -0pi -e 's#\Qconst destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK\E#const destructionOpenFlags = syscall.O_NOFOLLOW // MUTANT g-stg-k: the destruction BLOCKS on a pipe again#' "$g"

# Verify against CODE. The paragraph above that line still explains that O_NONBLOCK "is the difference between
# a refusal and a HANG" and cites the 8-second measurement — left standing ON PURPOSE (docs/04 #5). The
# deletion post-check is an exact-line check, not a count: `syscall.O_NONBLOCK` also occurs in that prose and
# in a builder test, and a count guard on a recurring string is the rot class the builder diagnosed at
# REPORT-24STAGE-P6-builder.md §4.
grep -qxF 'const destructionOpenFlags = syscall.O_NOFOLLOW // MUTANT g-stg-k: the destruction BLOCKS on a pipe again' "$g" ||
    { echo "mutant g-stg-k: the mutated flags line is not in the source — the mutation did not land" >&2; exit 1; }
if grep -qxF "${anchor2}" "$g"; then
    echo "mutant g-stg-k: the O_NONBLOCK flag SURVIVES — the mutation did not land" >&2
    exit 1
fi
# Over-application: the ENXIO refusal branch must still EXIST in shredFile. If it went too, the gate could red
# for the wrong reason (a missing refusal rather than a missing return), and this mutant claims termination.
grep -qF 'case openFoundNothingWritable(err):' services/knowledge/seal_db.go ||
    { echo "mutant g-stg-k: over-applied — shredFile's unopenable-entry branch was disturbed" >&2; exit 1; }

# GUARD THE DIFF, per file, and for the reason g-stg-h gives: the traversal's half deletes a thirteen-line
# PROSE block along with the four lines of code, so pinning that count would pin a paragraph. The flags line
# is pinned exactly.
dg="$(git diff -U0 HEAD -- "$g")"
ag="$(printf '%s\n' "${dg}" | grep -c '^+[^+]' || true)"
rg="$(printf '%s\n' "${dg}" | grep -c '^-[^-]' || true)"
if [ "${rg}" != "1" ] || [ "${ag}" != "1" ]; then
    echo "mutant g-stg-k: the flags mutation's diff against HEAD is -${rg}/+${ag} lines; it must be exactly the" >&2
    echo "  one destructionOpenFlags line:" >&2
    printf '%s\n' "${dg}" >&2
    exit 1
fi
# STILL ONE, MEASURED: the mutation's second line (`regulars = append(regulars, entry)`) is byte-identical
# to a line inside the block it replaces, so git aligns it and the -U0 diff records ONE addition, not two.
# This was measured after a first attempt raised the bound to 2 on the reasoning that the replacement is
# two lines — reasoning, not measurement, and wrong. (g-stg-h's bound IS 2 because it mutates this file at
# two separate sites, not because its replacement is two lines.)
af="$(git diff -U0 HEAD -- "$f" | grep -c '^+[^+]' || true)"
if [ "${af}" != "1" ]; then
    echo "mutant g-stg-k: the traversal mutation ADDED ${af} lines, not the single marker case:" >&2
    git diff -U0 HEAD -- "$f" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-k: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-k applied: the traversal classifies on !IsDir AND the destruction opens a pipe blocking again"
