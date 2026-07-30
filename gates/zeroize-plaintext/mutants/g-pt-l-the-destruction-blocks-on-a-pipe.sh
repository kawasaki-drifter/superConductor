#!/usr/bin/env sh
# MUTANT for G-PT-l (THE DESTRUCTION TERMINATES AT EVERY ENTRY POINT — CONTRACT.md §7, obligation 13, the
# builder's hole H-p6-1).
#
# THE DEFECT: `O_NONBLOCK` comes off the destruction's open. That is `os.OpenFile(path, os.O_WRONLY, 0)` as it
# stood for the whole life of the product up to a61d5b2, and open(2) O_WRONLY on a named pipe with NO READER
# BLOCKS UNTIL ONE ARRIVES.
#
# THIS IS THE ONE-LINE REGRESSION THE GATE EXISTS FOR, and it is entirely plausible: the flag reads like a
# performance preference. The paragraph above it — which says it "is the difference between a refusal and a
# HANG" and records the 8-second measurement — is left standing ON PURPOSE (docs/04 #5). Nothing about the
# product's shape suggests the one irreversible act in it depends on that flag; only the measurement does.
#
# WHAT IT COSTS, measured by the builder at HEAD before 24STAGE-P6 existed (REPORT-24STAGE-P6-builder.md §5):
# ShredCorpusFile over a fifo at <staging>/corpus.db.staging HAD NOT RETURNED after 8s. There is no timeout,
# context or deadline anywhere on the path. POST /v1/provision/ingest never answers (provision_ingest.go:74 runs
# the helper at the start of EVERY ingest), /v1/operator/zeroize never answers, and at boot the same helper is
# reached before the daemon binds — so the appliance never serves and launchd's KeepAlive cannot tell a wedged
# process from a working one. The planter needs no token: only the ability to write the operator's staging dir,
# at a fixed predictable name.
#
# O_NOFOLLOW is left alone: g-pt-k-the-destruction-follows-the-name removes THAT flag, and the two answer
# different obligations.
#
# EFFECT: ShredCorpusFile never returns; G-PT-l's own 15s bound fires -> G-PT-l RED. (The bound is in the GATE
# and not in this script, for the reason the gate's header gives: mutants.sh has no timeout, and a mutant that
# hangs the runner is worse than no mutant at all.)
set -eu

g="services/knowledge/staging_links_unix.go"
[ -f "${g}" ] || { echo "mutant g-pt-l-blocks: ${g} missing" >&2; exit 1; }

anchor='const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK'
if ! grep -qxF "${anchor}" "${g}"; then
    echo "mutant g-pt-l-blocks: the destruction's open flags are not where this mutant expects them — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Qconst destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK\E#const destructionOpenFlags = syscall.O_NOFOLLOW // MUTANT g-pt-l-blocks: the destruction waits for a reader#' "${g}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qxF 'const destructionOpenFlags = syscall.O_NOFOLLOW // MUTANT g-pt-l-blocks: the destruction waits for a reader' "${g}" ||
    { echo "mutant g-pt-l-blocks: the mutated flags line is not in the source — the mutation did not land" >&2; exit 1; }
# The DELETION post-check as an exact-line check and not a count: `syscall.O_NONBLOCK` also occurs in the prose
# above the constant and in a builder test, and a count guard over a recurring string is the rot class
# REPORT-24STAGE-P6-builder.md §4 diagnosed in this reviewer's g-stg-l mutant.
if grep -qxF "${anchor}" "${g}"; then
    echo "mutant g-pt-l-blocks: the O_NONBLOCK flag SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application: everything the OTHER arms rest on must be intact, or this mutant reds the gate for another
# mutant's reason.
s="services/knowledge/seal_db.go"
grep -qF 'case openFoundNothingWritable(err):' "${s}" ||
    { echo "mutant g-pt-l-blocks: over-applied — shredFile's unopenable-entry branch was disturbed" >&2; exit 1; }
grep -qF 'if !fi.Mode().IsRegular() {' "${s}" ||
    { echo "mutant g-pt-l-blocks: over-applied — descriptorRefusal's entry-type clause was disturbed" >&2; exit 1; }
grep -qF 'names, ok := hardLinkCount(fi)' "${s}" ||
    { echo "mutant g-pt-l-blocks: over-applied — obligation 12's link count was disturbed" >&2; exit 1; }

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${g}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-pt-l-blocks: the mutation's diff against HEAD is -${removed}/+${added} lines; it must be" >&2
    echo "  exactly the one destructionOpenFlags line:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-pt-l-blocks: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pt-l-blocks applied: the destruction's open waits forever for a reader on a named pipe"
