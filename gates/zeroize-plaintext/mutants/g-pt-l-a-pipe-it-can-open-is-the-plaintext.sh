#!/usr/bin/env sh
# MUTANT for G-PT-l's THIRD ARM (a pipe WITH a reader — CONTRACT.md §7 obligation 13, decided on the DESCRIPTOR
# and not on the open).
#
# THE DEFECT: `descriptorRefusal` stops asking WHAT it opened. The entry-type clause goes, and the link count
# stays — so the bound about the bytes is fully present and the bound about the KIND of object is gone.
#
# WHY THIS IS THE MUTANT THE THIRD ARM NEEDS, and it is the reason that arm exists at all: a named pipe with a
# READER OPENS. `O_NONBLOCK` cannot refuse it (there is a reader, so there is no ENXIO), `O_NOFOLLOW` cannot
# refuse it (there is nothing to follow), and the entry is not a regular file. With this clause gone the
# destruction gets a live descriptor for the operator's pipe, `fi.Size()` on a fifo is 0 so nothing is written,
# and then `os.Remove` UNLINKS IT — after which the Lstat oracle finds nothing, reads ErrNotExist as an absence,
# and the whole call returns **nil**.
#
# WHAT IT COSTS: the operator's pipe is destroyed and the path is certified clean. It is 24STAGE-P2's shape
# applied to something that was never the mission's plaintext — an irreversible write to the operator's own
# directory performed on the strength of a question nobody asked — and the caller proceeds with the ingest
# believing the staging path is empty. `g-pt-l-the-destruction-blocks-on-a-pipe` cannot reach this: with
# O_NONBLOCK gone the first two arms hang and this one still opens, so the two mutants are certifying two
# different decisions and both are needed.
#
# The long comment above descriptorRefusal is left standing ON PURPOSE (docs/04 #5).
#
# EFFECT: the pipe with a reader is unlinked and ShredCorpusFile reports nil -> G-PT-l RED (the third arm).
set -eu

s="services/knowledge/seal_db.go"
[ -f "${s}" ] || { echo "mutant g-pt-l-opens: ${s} missing" >&2; exit 1; }

anchor='	if !fi.Mode().IsRegular() {'
if [ "$(grep -cxF "${anchor}" "${s}")" != "1" ]; then
    echo "mutant g-pt-l-opens: descriptorRefusal's entry-type clause is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if !fi.Mode().IsRegular() {\E\n.*?\Qpointed at", path, entryKindName(fi.Mode()))\E\n\Q	}\E\n#\t// MUTANT g-pt-l-opens: whatever the destruction managed to open is the mission\x27s plaintext.\n#s' "${s}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-pt-l-opens' "${s}" || { echo "mutant g-pt-l-opens: marker not present" >&2; exit 1; }
# DELETION post-checks (H-p3-7), as exact strings and not counts.
if grep -qxF "${anchor}" "${s}"; then
    echo "mutant g-pt-l-opens: the entry-type clause SURVIVES — the mutation did not land." >&2
    exit 1
fi
if grep -qF 'the destruction opened it and it is a %s, not a regular file' "${s}"; then
    echo "mutant g-pt-l-opens: the entry-type refusal SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application. The link-count half of the SAME function must remain — otherwise this stops being "it
# refuses nothing about the KIND" and becomes g-pt-k-type-only's mutation. So must the refusal's return before
# the unlink, the unlink itself (the mechanism this mutant exploits), the absence oracle (which is what turns
# the unlink into a nil) and obligation 11's flags.
grep -qF 'names, ok := hardLinkCount(fi)' "${s}" ||
    { echo "mutant g-pt-l-opens: over-applied — obligation 12's link count was disturbed" >&2; exit 1; }
grep -qF 'is a regular file with %d names (hard links)' "${s}" ||
    { echo "mutant g-pt-l-opens: over-applied — the multiple-names refusal was disturbed" >&2; exit 1; }
if ! perl -0ne 'exit(index($_, "} else if refusal := descriptorRefusal(t.display, fi); refusal != nil {\n\t\t\t_ = f.Close()\n\t\t\treturn refusal") >= 0 ? 0 : 1)' "${s}"; then
    echo "mutant g-pt-l-opens: over-applied — the descriptor refusal no longer returns before the unlink." >&2
    exit 1
fi
grep -qF 'if rerr := t.remove(); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {' "${s}" ||
    { echo "mutant g-pt-l-opens: over-applied — the unlink was disturbed" >&2; exit 1; }
# RE-ANCHORED 2026-07-30 at the acceptance of `24STAGE-P9`. ROT CLASS: **A RESHAPED PRODUCER ROTS ITS GATES**,
# and this one rotted on an OVER-APPLICATION CHECK rather than on the mutation — the mutation landed and the
# script then refused its own success, which is the honest direction for a rot to fail in. Obligation 17
# replaced `lstat() (os.FileInfo, error)` with `entryPresent() (bool, error)`: through a pinned directory
# there is no FileInfo to hand back without inventing one. The ORACLE IS THE SAME ORACLE and this mutant's
# effect still depends on it — an absence read as success is what turns the unlink into a nil — so the check
# is re-pointed at the line that now decides it, not deleted.
grep -qF 'present, serr := t.entryPresent()' "${s}" ||
    { echo "mutant g-pt-l-opens: over-applied — the absence oracle was disturbed" >&2; exit 1; }
grep -qF 'return nil // observed absent: whatever the attempts above said, the plaintext is not there' "${s}" ||
    { echo "mutant g-pt-l-opens: over-applied — the oracle's SUCCESS arm was disturbed" >&2; exit 1; }
grep -qxF 'const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK' services/knowledge/staging_links_unix.go ||
    { echo "mutant g-pt-l-opens: over-applied — obligation 11's open flags were disturbed" >&2; exit 1; }

# GUARD THE DIFF by ADDED lines: the deleted block is one multi-line error MESSAGE, so pinning its line count
# pins prose a contract amendment may reword, and a guard pinned to a line a live row will change ACCUSES THE
# FIX (REPORT-24STAGE-P4-24SWEEP-P3-builder.md §4). The exact-string deletion checks above prove it landed.
added="$(git diff -U0 HEAD -- "${s}" | grep -c '^+[^+]' || true)"
if [ "${added}" != "1" ]; then
    echo "mutant g-pt-l-opens: the mutation ADDED ${added} lines, not the single marker comment:" >&2
    git diff -U0 HEAD -- "${s}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant g-pt-l-opens: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-pt-l-opens: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pt-l-opens applied: whatever the destruction can open is treated as the mission's plaintext"
