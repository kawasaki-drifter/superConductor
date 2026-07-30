#!/usr/bin/env sh
# MUTANT (G-DEK-g) — 24PROV-P5 RESTORED VERBATIM: absence is decided by reading THROUGH the entry.
#
# The `os.Lstat` gate is removed and the read's ENOENT routes to the mint branch — which is the code that
# shipped, not an invention. A read that FOLLOWS a symlink reports the TARGET's ENOENT, and that is
# byte-for-byte the answer an empty directory gives, so a dangling symlink at the blob path is answered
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
# RE-ANCHORED 2026-07-30 AT THE ACCEPTANCE OF `24COST-P2` — ROT CLASS: *the anchor pins a line the fix MUST
# change* (builder's `H-r10-1`). BR-3 replaced `os.ReadFile(blobPath)` here with
# `artefact.ReadWhole(blobPath, artefact.ControlFileMax)` — site 4 of the bounded-read class — so the
# anchor for the second half stopped matching and the post-check failed loudly. NOTHING ABOUT THE FINDING
# MOVED: the bound is a different question asked of the same read, and it lands in the branch this mutant
# perturbs precisely because a bound's refusal is a read failure like any other. Only the call's spelling
# changed, so only the anchor did.
#
# G-DEK-g must go RED.
set -eu

f="core/dekblob/dekblob.go"
[ -f "${f}" ] || { echo "g-dek-g-dangling-symlink-is-an-absence: ${f} missing" >&2; exit 1; }

# Anchored on the SITE — Inspect's own entry-first decision and its own read — before anything is written.
# A pre-check is what turns "this mutant has rotted" into one legible line instead of a post-check failure
# after a partial mutation has already landed.
if [ "$(grep -cF 'if _, lerr := os.Lstat(blobPath); lerr != nil {' "${f}")" != "1" ]; then
    echo "g-dek-g-dangling-symlink-is-an-absence: Inspect's entry-first decision is not where this mutant" >&2
    echo "  expects it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'blob, rerr := artefact.ReadWhole(blobPath, artefact.ControlFileMax)' "${f}")" != "1" ]; then
    echo "g-dek-g-dangling-symlink-is-an-absence: Inspect's read is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# 1. Remove the entry-first decision. The leading tab is part of the anchor: without it the match starts
#    mid-line and the NEXT line inherits the orphaned indentation, so the diff carries a spurious
#    re-indented comment. Measured at re-authoring — a mutant whose diff contains a line it did not mean to
#    touch cannot have a diff guard worth the name.
perl -0pi -e 's#\t\Qif _, lerr := os.Lstat(blobPath); lerr != nil {\E\n.*?\Qreturn inspectStore(storePath, blobPath)\E\n\s*\}\n\n##s' "${f}"

# 2. ...and route the read's own ENOENT to the mint branch, which is what made it an absence. The read is
#    left BOUNDED: this mutant is about what an ENOENT MEANS, not about what a read costs, and a mutation
#    that also unbounded it would red gates/bounded-read's G-BR-a for an unrelated reason.
perl -0pi -e 's#(\Qblob, rerr := artefact.ReadWhole(blobPath, artefact.ControlFileMax)\E[^\n]*\n\s*\Qif rerr != nil {\E)#$1\n\t\tif errors.Is(rerr, fs.ErrNotExist) {\n\t\t\treturn inspectStore(storePath, blobPath)\n\t\t}#' "${f}"

# Verify against CODE. Inspect's doc comment still says absence is a property of the directory entry ON
# PURPOSE — a check that read the prose would report success over a gutted decision (docs/04 #5).
if grep -qF 'if _, lerr := os.Lstat(blobPath); lerr != nil {' "${f}"; then
    echo "g-dek-g-dangling-symlink-is-an-absence: mutation did not apply — Inspect still decides on the directory entry" >&2
    exit 1
fi
if ! grep -qF 'if errors.Is(rerr, fs.ErrNotExist) {' "${f}"; then
    echo "g-dek-g-dangling-symlink-is-an-absence: mutation did not apply — the read's ENOENT does not reach the mint branch" >&2
    exit 1
fi

# Over-application. `Create`'s Lstat is the containment this finding is ABOUT, and it must survive: a
# mutant that took both would be testing a different, much louder defect, and G-DEK-f would red for it.
if ! grep -qF 'if _, err := os.Lstat(blobPath); err == nil {' "${f}"; then
    echo "g-dek-g-dangling-symlink-is-an-absence: over-applied — Create's own refusal (G-DEK-f) was disturbed" >&2
    exit 1
fi
# ...and the unreadable-entry refusal (G-DEK-a's subject) must still be reachable for a non-ENOENT read.
if ! grep -qF 'there IS a directory entry here and it could not be read' "${f}"; then
    echo "g-dek-g-dangling-symlink-is-an-absence: over-applied — the unreadable-blob refusal (G-DEK-a) was disturbed" >&2
    exit 1
fi
# ...and the store half of the evidence is G-DEK-b/c/h's and is untouched.
if ! grep -qF 'errMissionLost, storePath, blobPath' "${f}"; then
    echo "g-dek-g-dangling-symlink-is-an-absence: over-applied — the vanished-blob refusal (G-DEK-b) was disturbed" >&2
    exit 1
fi
# ...and the BOUND survives, unchanged, at this site. It is gates/bounded-read §1 site 4 and it has its own
# gate; this mutant must not be able to stand in for one of G-BR-a's.
if ! grep -qF 'blob, rerr := artefact.ReadWhole(blobPath, artefact.ControlFileMax)' "${f}"; then
    echo "g-dek-g-dangling-symlink-is-an-absence: over-applied — the bounded read (BR-1, site 4) was disturbed" >&2
    exit 1
fi
# ...and the one home itself is untouched: this mutant perturbs a CALLER's interpretation of an error, not
# the mechanism that produces it.
if ! git diff --quiet HEAD -- core/artefact/; then
    echo "g-dek-g-dangling-symlink-is-an-absence: over-applied — core/artefact was modified" >&2
    exit 1
fi

# GUARD THE DIFF: the twelve-line entry-first block out, the three-line ENOENT route in, one file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "12" ] || [ "${added}" != "3" ]; then
    echo "g-dek-g-dangling-symlink-is-an-absence: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation deletes the entry-first decision and routes the read's ENOENT to the mint branch:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./core/dekblob/ 2>&1); then
    echo "g-dek-g-dangling-symlink-is-an-absence: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
