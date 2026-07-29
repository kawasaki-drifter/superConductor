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
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-k: $f missing" >&2; exit 1; }

if ! grep -qxF '		case info.Mode().IsRegular():' "$f"; then
    echo "mutant g-stg-k: the entry-type classification not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		case info.Mode().IsRegular():\E\n.*?\n\Q			sc.plaintext = append(sc.plaintext, p)\E\n\Q		case info.Mode()&os.ModeSymlink != 0:\E\n\Q			sc.classifyLink(root, p)\E#\t\tcase !info.IsDir(): // MUTANT g-stg-k: !IsDir, as 24STAGE-P3 shipped — a fifo is opened O_WRONLY and the destruction never returns\n\t\t\tsc.plaintext = append(sc.plaintext, p)#s' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-k' "$f" || { echo "mutant g-stg-k: marker not present after mutation" >&2; exit 1; }
if grep -qF 'case info.Mode().IsRegular():' "$f"; then
    echo "mutant g-stg-k: the IsRegular classification survives — the mutation did not land" >&2
    exit 1
fi
# The DELETED thing must be gone (H-p3-7): nothing may route a non-regular entry away from shredFile any
# more, or the fifo never reaches the open(2) this mutant is about.
if grep -qF 'sc.classifyLink(root, p)' "$f"; then
    echo "mutant g-stg-k: the traversal still routes symlinks to the classifier — the mutation did not land" >&2
    exit 1
fi
# The walk's switch must now have exactly ONE case ahead of its default, and it must be the `!IsDir` one —
# otherwise some branch still catches a fifo before it reaches shredFile and this mutant proves nothing. (A
# 2-tab `case` line belongs to the traversal's switch only: entryKindName's and classifyLink's are 1 tab.)
# Checked by COUNT, and measured: the first draft of this script asserted the DEFAULT branch was gone, which
# is false — the mutation leaves it in place and merely unreachable for non-directory entries. The script
# refused to apply, which is the failure mode this project wants (loud), but the check was still wrong.
ncase="$(grep -cE '^		case ' "$f")"
if [ "${ncase}" -ne 1 ]; then
    echo "mutant g-stg-k: expected exactly one case in the traversal's switch after the mutation, found ${ncase}:" >&2
    grep -nE '^		case ' "$f" >&2
    exit 1
fi
grep -qxF '		case !info.IsDir(): // MUTANT g-stg-k: !IsDir, as 24STAGE-P3 shipped — a fifo is opened O_WRONLY and the destruction never returns' "$f" ||
    { echo "mutant g-stg-k: the surviving case is not the !IsDir one — the mutation did not land" >&2; exit 1; }
# ...and the destruction must still be the OPENING one. If shredFile stopped being called the gate would go
# red by returning instantly with a survivor, which is a different defect and G-STG-a's.
grep -qF 'if err := shredFile(p); err != nil {' "$f" ||
    { echo "mutant g-stg-k: over-applied — the plaintext loop no longer calls shredFile." >&2; exit 1; }

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-k: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-k applied: the traversal classifies on !IsDir, so shredFile opens a named pipe and blocks"
