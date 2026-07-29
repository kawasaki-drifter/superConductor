#!/usr/bin/env sh
# MUTANT (G-DEK-a) — 24PROV-P4 ITSELF, moved into the package built to hold it.
#
# `Inspect`'s default arm — the one reached by every read error that is not ENOENT — answers
# `FirstProvision` instead of refusing. That is `cmd/scd/provision.go:46` verbatim before this round:
# reopen selected by "os.ReadFile succeeded", so "I could not read it" is answered as "it is not there".
#
# It is the most plausible bug in this file by a distance: the switch has three arms, the default one is
# the only one that returns an error, and deleting it makes provisioning "work" on any box whose `.dek` is
# momentarily unreadable. What it costs (MEASURED, prover pass 33): with the blob at mode 0200, ReadFile
# fails while WriteFile on the same path succeeds, so the caller mints a fresh random DEK and writes it
# over the blob wrapping the real one. The SE key is unchanged, so nothing refuses; the store sealed under
# the old DEK is unreadable forever; the operator learns of it when OpenSealed fails, strictly after the
# destruction. docs/00 §3 permits no automatic wipe — "an unattended appliance that can destroy its own
# data on a misread signal is a worse failure".
#
# G-DEK-a must go RED.
set -eu

# Anchored between two spans that occur once each in the file. The `.*?` covers the refusal's message,
# which is prose and must not be part of the anchor (a mutant anchored on a sentence rots when the
# sentence is reworded — three of this round's rots were that shape from other directions).
perl -0pi -e 's#\Qreturn nil, 0, fmt.Errorf("%w (%s): there IS a directory entry here\E.*?\QerrBlobUnreadable, blobPath, rerr)\E#return nil, FirstProvision, nil#s' \
    core/dekblob/dekblob.go

# Verify against CODE. The doc comment above Inspect still promises FirstProvision "ONLY on positive
# evidence that there is no mission" and is left in place ON PURPOSE: a self-check that read the comment
# would report success over a gutted refusal (docs/04 #5 — this repo has already had one fooled that way).
if grep -qF 'errBlobUnreadable, blobPath, rerr' core/dekblob/dekblob.go; then
    echo "g-dek-a-read-error-is-a-first-provision: mutation did not apply — Inspect still refuses an unreadable blob" >&2
    exit 1
fi

# Over-application, POSITIONALLY (H-2/H-3 this round: a file-wide count and a verbatim call-site anchor
# both rotted on edits the contract itself mandated). The mutation must land in Inspect's READ switch and
# nowhere else, so the two refusals that live BELOW it — the vanished-blob refusal and the unexaminable-
# store refusal, G-DEK-b's subjects — must both survive.
if ! grep -qF 'errMissionLost, storePath, blobPath' core/dekblob/dekblob.go; then
    echo "g-dek-a-read-error-is-a-first-provision: over-applied — the vanished-blob refusal (G-DEK-b) was disturbed" >&2
    exit 1
fi
if ! grep -qF "A store that cannot be stat'd" core/dekblob/dekblob.go; then
    echo "g-dek-a-read-error-is-a-first-provision: over-applied — the unexaminable-store refusal was disturbed" >&2
    exit 1
fi
# ...and the ENTRY-side refusal added by 24PROV-P5 (G-DEK-g's subject) must survive. It shares the
# errBlobUnreadable sentinel with the arm this mutant deletes and is a DIFFERENT refusal about a different
# question — whether there is an entry at all — so it is distinguished by its cause variable, `lerr`.
if ! grep -qF 'errBlobUnreadable, blobPath, lerr' core/dekblob/dekblob.go; then
    echo "g-dek-a-read-error-is-a-first-provision: over-applied — the unexaminable-ENTRY refusal (G-DEK-g) was disturbed" >&2
    exit 1
fi
exit 0
