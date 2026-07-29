#!/usr/bin/env sh
# MUTANT (G-DEK-f) — THE LAST DEFENCE IS REMOVED: CREATE PUBLISHES OVER A PROVISIONED MISSION.
#
# Two edits, because the refusal has two authorities and deleting either alone changes nothing observable:
# the `os.Lstat` pre-check goes, and the publish becomes `os.Rename` instead of `os.Link`. Rename REPLACES
# its destination silently; link refuses with EEXIST in the kernel. This is the builder's own case 10 and
# it is the single most plausible bug in `Create`, because temp+rename is THE idiom for atomic file writes
# and the contract itself offered the two as equivalent (they are not — see REPORT §4.1).
#
# Why it matters that this gate can see it: the read side (G-DEK-a, G-DEK-b) exists to stop a read error
# from routing to a write. `Create` is what stands there if that reasoning is ever wrong again — and after
# this mutation it stands aside. `provision.go:67` was `os.WriteFile`, truncate-then-write, and that is the
# syscall that destroys the mission. Note the mutation also re-opens the dangling-symlink arrival named in
# CONTRACT.md §1: rename would replace the link, link will not follow it.
#
# G-DEK-f must go RED.
set -eu

# 1 — the pre-check.
perl -0pi -e 's#\t\Qif _, err := os.Lstat(blobPath); err == nil {\E.*?\Qrefusing rather than writing over an unknown state", blobPath, err)\E\n\t\}\n##s' \
    core/dekblob/dekblob.go
# 2 — the kernel-side authority.
perl -0pi -e 's#\Qos.Link(tmpName, blobPath)\E#os.Rename(tmpName, blobPath)#' core/dekblob/dekblob.go

# Verify against CODE, both halves. The doc comment above Create still says it "REFUSES if blobPath
# already exists" and still explains link-versus-rename at length; it is left in place ON PURPOSE, because
# a self-check that read the comment would report success over a function that now overwrites (docs/04 #5).
# `os.Lstat(blobPath)` was the check and it is now AMBIGUOUS: 24PROV-P5 gave INSPECT an os.Lstat on the
# same path, so this matched a perfectly applied mutation and reported FAILED TO APPLY — an accusation
# against correct code, which is the worse direction (REPORT-24SEAL-P5 H-2, the builder's). The check now
# names the sentence that belongs to CREATE's pre-check and to nothing else.
if grep -qF 'refusing rather than writing over an unknown state' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-overwrites-an-existing-blob: mutation did not apply — Create still pre-checks for an existing blob" >&2
    exit 1
fi
if ! grep -qF 'os.Rename(tmpName, blobPath)' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-overwrites-an-existing-blob: mutation did not apply — the publish is not os.Rename" >&2
    exit 1
fi
if grep -qF 'os.Link(tmpName, blobPath)' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-overwrites-an-existing-blob: mutation did not apply — os.Link is still the publish" >&2
    exit 1
fi

# Over-application, positionally: this mutant is about the REFUSAL, so the two properties the other half
# of G-DEK-f observes — the temp is removed, the mode is 0600 — must be untouched, and Inspect must be
# entirely unmutated (its refusals are G-DEK-a/b/e's subjects).
if ! grep -qF 'os.Remove(tmpName)' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-overwrites-an-existing-blob: over-applied — the temp cleanup was disturbed" >&2
    exit 1
fi
if ! grep -qF 'tmp.Chmod(0o600)' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-overwrites-an-existing-blob: over-applied — the 0600 mode was disturbed" >&2
    exit 1
fi
if ! grep -qF 'errBlobUnreadable, blobPath, rerr' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-overwrites-an-existing-blob: over-applied — Inspect's unreadable-blob refusal was disturbed" >&2
    exit 1
fi
# ...and INSPECT's own os.Lstat — the read-side decision 24PROV-P5 installed, G-DEK-g's subject — must
# survive. This mutant removes CREATE's pre-check only; taking both would make one mutant certify the
# whole custody chain and neither gate honestly.
if ! grep -qF 'if _, lerr := os.Lstat(blobPath); lerr != nil {' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-overwrites-an-existing-blob: over-applied — Inspect's entry-first decision (G-DEK-g) was disturbed" >&2
    exit 1
fi
exit 0
