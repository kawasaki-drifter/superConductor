#!/usr/bin/env sh
# MUTANT (G-DEK-g) — 24PROV-P5 RESTORED VERBATIM: absence is decided by reading THROUGH the entry.
#
# The `os.Lstat` gate is removed and `os.ReadFile`'s ENOENT routes to the mint branch — which is the code
# that shipped, not an invention. os.ReadFile FOLLOWS a symlink and reports the TARGET's ENOENT, and that
# is byte-for-byte the answer an empty directory gives, so a dangling symlink at the blob path is answered
# `state=FirstProvision err=<nil>` (MEASURED, prover pass 34). There IS a directory entry there. "I cannot
# resolve this entry" is being answered as "there is no entry" — 24PROV-P4's own conflation, one
# indirection along.
#
# It is the most plausible mutation in this directory, because it is the SHORTER code and it passes every
# other gate here: one call instead of two, and ENOENT is ENOENT. What it costs shows up only through an
# entry that exists and does not resolve.
#
# THE CONTAINMENT IS NOT THE POINT, AND THIS IS WHY THE MUTANT EXISTS. `Create` refuses the same state at
# its own `os.Lstat`, and `os.Link` refuses it again in the kernel, so the box is not exploitable today —
# the prover could not escape it. The finding is that the containment lives entirely in a DIFFERENT
# FUNCTION under a different contract section while this one states the invariant it does not hold. The
# moment a second consumer reads `Inspect`'s answer without going through `Create` — a provisioning
# preflight, a /v1/status "no mission" field, an installer check — that reader calls a provisioned box
# unprovisioned, and the next thing it does is mint a DEK over a store sealed under the old one.
#
# G-DEK-g must go RED.
set -eu

# 1. Remove the entry-first decision.
perl -0pi -e 's#\Qif _, lerr := os.Lstat(blobPath); lerr != nil {\E\n.*?\Qreturn inspectStore(storePath, blobPath)\E\n\s*\}\n\n##s' \
    core/dekblob/dekblob.go

# 2. ...and route the read's own ENOENT to the mint branch, which is what made it an absence.
perl -0pi -e 's#(\Qblob, rerr := os.ReadFile(blobPath)\E[^\n]*\n\s*\Qif rerr != nil {\E)#$1\n\t\tif errors.Is(rerr, fs.ErrNotExist) {\n\t\t\treturn inspectStore(storePath, blobPath)\n\t\t}#' \
    core/dekblob/dekblob.go

# Verify against CODE. Inspect's doc comment still says absence is a property of the directory entry ON
# PURPOSE — a check that read the prose would report success over a gutted decision (docs/04 #5).
if grep -qF 'if _, lerr := os.Lstat(blobPath); lerr != nil {' core/dekblob/dekblob.go; then
    echo "g-dek-g-dangling-symlink-is-an-absence: mutation did not apply — Inspect still decides on the directory entry" >&2
    exit 1
fi
if ! grep -qF 'if errors.Is(rerr, fs.ErrNotExist) {' core/dekblob/dekblob.go; then
    echo "g-dek-g-dangling-symlink-is-an-absence: mutation did not apply — the read's ENOENT does not reach the mint branch" >&2
    exit 1
fi

# Over-application. `Create`'s Lstat is the containment this finding is ABOUT, and it must survive: a
# mutant that took both would be testing a different, much louder defect, and G-DEK-f would red for it.
if ! grep -qF 'if _, err := os.Lstat(blobPath); err == nil {' core/dekblob/dekblob.go; then
    echo "g-dek-g-dangling-symlink-is-an-absence: over-applied — Create's own refusal (G-DEK-f) was disturbed" >&2
    exit 1
fi
# ...and the unreadable-entry refusal (G-DEK-a's subject) must still be reachable for a non-ENOENT read.
if ! grep -qF 'there IS a directory entry here and it could not be read' core/dekblob/dekblob.go; then
    echo "g-dek-g-dangling-symlink-is-an-absence: over-applied — the unreadable-blob refusal (G-DEK-a) was disturbed" >&2
    exit 1
fi
# ...and the store half of the evidence is G-DEK-b/c/h's and is untouched.
if ! grep -qF 'errMissionLost, storePath, blobPath' core/dekblob/dekblob.go; then
    echo "g-dek-g-dangling-symlink-is-an-absence: over-applied — the vanished-blob refusal (G-DEK-b) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./core/dekblob/ 2>&1); then
    echo "g-dek-g-dangling-symlink-is-an-absence: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
