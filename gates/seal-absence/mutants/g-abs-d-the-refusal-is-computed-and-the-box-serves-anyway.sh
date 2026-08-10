#!/usr/bin/env sh
# MUTANT (G-ABS-d) — THE DELIVERY HALF. A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED.
#
# services/knowledge is left ENTIRELY INTACT: the commitment is published at every seal, the absent-store
# arm consults it, `absentStoreRefusal` is constructed with all four of its paragraphs, and G-ABS-a stays
# GREEN under this mutation. What changes is one line of `cmd/scd`: the boot LOGS the refusal instead of
# obeying it, and falls back to `knowledge.Open` on the same path — the unsealed cold store the else-branch
# already builds for a keyless box. The operator gets the sentence. The box serves the mission anyway, and
# then attests a freshly minted empty record as clean.
#
# THIS IS THE MUTANT THIS ARM EXISTS FOR, and it is the one no library gate in the tree can see. The
# project has shipped its shape twice: 24REC-P4 ("a verdict computed is not a verdict published") and
# 24OPLOG-P1, where the message was perfected and the descriptor to deliver it on was never assigned.
#
# Plausible as shipped code to an uncomfortable degree — it is what "docs/00 §5 says no terminal, ever, so
# do not brick the box" looks like when it is applied by someone who has read §5 and not §3. It even keeps
# the operator informed. What it destroys is the only thing docs/00 §3 asks for: that the mission is NOT
# SERVED.
#
# G-ABS-d must go RED. G-ABS-a must NOT — that asymmetry is the whole justification for a boot-level arm
# costing three real boots and a `go build`, and it is asserted below rather than argued.
set -eu

# NO TABS INSIDE \Q...\E. \Q quotes the BACKSLASH too, so `\Q\tfoo\E` matches a literal backslash-t and
# never the indentation it was meant to skip — this mutant's first run reported FAILED TO APPLY for exactly
# that reason. Both patterns below start at the first non-whitespace character; the existing indentation is
# left in front of the replacement, which is why the replacement's own first line carries no leading tab.
#
# (A) The refusal is demoted from fail-closed to a log line, and the boot continues on an unsealed store.
perl -0pi -e 's#\Qlog.Fatalf("scd: provision sealed store (mission %q): %v", *missionID, perr)\E#log.Printf("scd: provision sealed store (mission %q): %v", *missionID, perr)\n\t\t\tvar oerr error\n\t\t\tif store, oerr = knowledge.Open(storePath); oerr != nil {\n\t\t\t\tlog.Fatalf("scd: store: %v", oerr)\n\t\t\t}\n\t\t\tdefer func() { _ = store.Close() }()#s' \
    cmd/scd/main.go

# (B) The sealed close is now conditional, because on the fallback path there is no sealed store to close.
# Without this the mutation would take the box down with a nil dereference at shutdown, and a mutant that
# reds its gate by crashing has measured the crash, not the defect.
#
# ⚠️ REPAIRED r80 (H-r46-1 again, and the BUILDER handed it back — REPORT-seal-readback-builder.md).
# This matched the deferred close as a LITERAL: `defer func() { _ = sealed.Close() }() // seals working DB
# back to ciphertext, scrubs RAM scratch`. 24SPILL-P39 rewrote that line to
# `defer func() { shutdown.sealReported(*missionID, storePath, sealed.Close()) }() // …` — the seal's verdict
# stopped being discarded, which is a FIX and not a regression — and half (B) silently stopped applying. The
# script then failed its own half-applied self-check, which is the mechanism working: ⭐ IT IS THE SELF-CHECK
# THAT CATCHES THE ROT, and a mutant without one would have reported a red it did not cause.
#
# ⭐ SO THE REPAIR MATCHES THE PROPERTY, NOT THE ARGUMENT LIST — the r66 repair's own law, one half over.
# What this mutant needs is "the line that DEFERS the sealed store's Close", whatever that deferred call
# now composes. ⚠️ AND IT IS ANCHORED TO THE START OF A LINE ON PURPOSE: main.go carries a COMMENT quoting
# the old form verbatim thirteen lines above, and a pattern that could match prose is docs/04 #5 — the trap
# that has now been paid for twice in this tree.
if [ "$(grep -cE '^[[:space:]]*defer func\(\).*sealed\.Close\(\)' cmd/scd/main.go)" != "1" ]; then
    echo "g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway: the deferred sealed close is not a" >&2
    echo "    single statement line in cmd/scd/main.go. Re-author against the current shape." >&2
    exit 1
fi
perl -0pi -e 's#(?m)^([\t ]*)(defer func\(\).*sealed\.Close\(\).*)$#$1if sealed != nil {\n$1\t$2\n$1}#' \
    cmd/scd/main.go

# Verify against CODE. The fail-closed line is the whole subject: if it is still there, nothing happened.
if grep -qF 'log.Fatalf("scd: provision sealed store (mission %q): %v", *missionID, perr)' cmd/scd/main.go; then
    echo "g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway: mutation did not apply — the boot still fails closed on a refused sealed provision" >&2
    exit 1
fi
if ! grep -qF 'log.Printf("scd: provision sealed store (mission %q): %v", *missionID, perr)' cmd/scd/main.go; then
    echo "g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway: mutation did not apply — the refusal is not being logged-and-ignored" >&2
    exit 1
fi
if ! grep -qF 'if store, oerr = knowledge.Open(storePath); oerr != nil {' cmd/scd/main.go; then
    echo "g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway: mutation did not apply — there is no unsealed fallback, so the box would not serve" >&2
    exit 1
fi
# Counted, not grep'd as a two-line pattern: `grep -F` with an embedded newline is an OR of two patterns in
# every shell's grep here, so it would have reported success on the guard that main.go already carries at
# the zeroize wiring. Before this mutation there is exactly ONE `if sealed != nil {` in the file; after it
# there must be two.
if [ "$(grep -cF 'if sealed != nil {' cmd/scd/main.go)" != "2" ]; then
    echo "g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway: mutation half-applied — the sealed close was not made conditional and the fallback boot would panic at shutdown" >&2
    exit 1
fi

# Over-application, measured as properties. THE ONE THAT MATTERS IS THE FIRST: this mutant's claim is that
# the defect is entirely in the delivery, so every part of the library-side refusal must be found intact.
# If any of these had moved, G-ABS-d's red would be G-ABS-a's red arriving late.
if ! grep -qF 'sealedBefore, cerr := missionWasSealedHere(sealedPath, key)' services/knowledge/seal_db.go; then
    echo "g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway: over-applied — the library's commitment consultation was disturbed; this mutant must change cmd/scd ONLY" >&2
    exit 1
fi
if ! grep -qF 'return nil, absentStoreRefusal(sealedPath)' services/knowledge/seal_db.go; then
    echo "g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway: over-applied — the library refusal was disturbed; this mutant must change cmd/scd ONLY" >&2
    exit 1
fi
# ⚠️ REPAIRED r66 (H-r46-1, and it is REPORT-24SPILL-P29-builder.md §5 that found it). This read
# `grep -qF 'publishSealCommitment(s.sealedPath, s.key)'`; 24SPILL-P27 widened the call to
# `(s.sealedPath, s.key, next)` and the trailing `)` made the two-argument literal stop being a substring,
# so this check accused a Seal that publishes perfectly and ALL SIX MUTANTS OF THIS UNIT REPORTED ROTTED.
# ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION — so the repair MEASURES THE PROPERTY (the
# seal path calls the publisher) instead of re-pointing the grep at today's argument list, which would rot
# again at the next parameter.
if ! grep -qE '(^|[^[:alnum:]_])publishSealCommitment\(' services/knowledge/seal_db.go; then
    echo "g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway: over-applied — Seal no longer publishes the commitment; this mutant must change cmd/scd ONLY" >&2
    exit 1
fi
# The keyless (cold) branch is a different property and boots 1 and 2 do not go near it; it must survive so
# that what the mutant added is a FALLBACK and not a replacement of the whole store wiring.
if ! grep -qF 'log.Printf("scd: no mission key — honest COLD state' cmd/scd/main.go; then
    echo "g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway: over-applied — the keyless cold-state branch was disturbed" >&2
    exit 1
fi
# And the provision call itself must still be made: a mutation that stopped calling provisionSealedStore
# would never compute the refusal at all, which is the opposite of this mutant's claim.
if ! grep -qF 'provisionSealedStore(storePath, *missionKeyFile, *missionID, *seCustody)' cmd/scd/main.go; then
    echo "g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway: over-applied — the sealed provision is no longer attempted, so no refusal is computed to ignore" >&2
    exit 1
fi
exit 0
