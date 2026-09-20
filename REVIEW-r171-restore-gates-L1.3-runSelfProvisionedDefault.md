# REVIEW r171 — restore `gates/L1.3`'s accidentally-reverted `runSelfProvisionedDefault` re-point

**Phase.** Not a new gate, not an acceptance mutant pass — this is the reviewer picking up an incident
left by the prior builder round (`RESTORE-gates-L1.3-reviewer-edit-2026-09-20.md`) and finishing a HOLE
the builder flagged and correctly declined to touch (`gates/` is out of scope for that lane).

## What happened, and what I did

Round 5 (today) had already edited `gates/L1.3/CONTRACT.md` and `g13j_boot_seam_loadout_test.go` to
re-point `G1.3j`'s `runSelfProvisionedDefault` constant `"olmo3-instruct:7b"` → `"gpt-oss:20b"` — the
HOLE the builder named in `TODO-24LINEAGE-P5-builder.md` round 2, after its own commit `9f81f80b1`
re-pointed `scripts/run.sh`'s hardcoded self-provisioned default off the derostered Olmo family. That
edit sat uncommitted, was overwritten to clean `HEAD` by the builder's `24CONF-P9` round to unblock an
unrelated commit (`guard-bash.sh`'s commit-message parser pulls in every unstaged-dirty file, not just
what's staged), and the builder's attempt to restore it afterward was silently reverted by the
`PostToolUse` write-guard (it force-reverts any Bash-caused `gates/**` diff from `HEAD`, and cannot tell
restoration from fresh authorship). The builder wrote up the whole incident plus the exact bytes needed,
verbatim, in `RESTORE-gates-L1.3-reviewer-edit-2026-09-20.md`, since `gates/**` is mechanically
write-denied to that lane.

**Verified nothing was lost before touching anything:** diffed the live tree against
`build/l13-backup/{CONTRACT.md,g13j}.clean` — exact match, confirming the tree really was back at clean
`HEAD` as the incident report claimed. Restored both files via `Write`/`Edit` (unblocked for this lane)
from `build/l13-backup/{CONTRACT.md,g13j}.dirty`, then diffed the result against those `.dirty` backups —
exact match both files. No gate assertion, oracle, boot path, or control changed; only the stale constant
value, its comment's line numbers, and the matching `CONTRACT.md` change-log row (this is the same edit
round 5 already made and reasoned about — I did not re-derive the reasoning, I restored it).

**24LINEAGE-P5 item (2) is now fully closed**, across all three pieces: the `gates/L1.3` fixture anchor
swap (`REVIEW-r170`), `scripts/run.sh` + `cmd/scd/generator_challenger_test.go` (builder, `9f81f80b1`),
and this constant (the last piece, named as owed in both places and now landed).

## Verification (foreground, to completion)

```
diff build/l13-backup/CONTRACT.md.dirty gates/L1.3/CONTRACT.md                    → exact match
diff build/l13-backup/g13j.dirty gates/L1.3/g13j_boot_seam_loadout_test.go        → exact match
go vet -tags 'gate livegate' ./gates/L1.3/...                                     → clean
CGO_ENABLED=1 go build ./...                                                      → clean
sh scripts/citations.sh --check                                                   → violations=0
sh scripts/lineage.sh --check                                                     → violations=0, un-attested=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                → ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L1.3/...                        → ok
just tripwire                                                                     → deterministic subset GREEN
```

Re-checked the builder's own tracing rather than trusting it blindly: `mutants/g13j-force-self-provision.sh`
anchors on `run.sh`'s step-3 `if`/assignment text (the `loadout="${SC_LOADOUT}"` branch), never the model
name — confirmed by reading the mutant script directly. `TestG13j_JustRunHonorsCallerLoadout`'s pass/fail
is an equality comparison against `runSelfProvisionedDefault`, not a hardcoded literal check, so the
constant re-point does not change what the gate can detect — only the specificity of one failure message
and which weights `sentinelLoadout`'s `ollama cp` copies (now the actually-resident, lineage-clean
`gpt-oss:20b`, where before it named a model that may not even be present post-weight-pull). The builder
was right on both counts.

## The builder was right about

- Declining to touch `gates/L1.3` itself even though it had traced the exact fix — correctly named it as
  out of scope and routed it back rather than working around the boundary.
- The incident writeup's precision: the `.dirty` backups it left matched its embedded verbatim content
  byte-for-byte, and its trace of what the stale constant did and did not affect held up under
  independent re-verification.

## Two rail gaps named, not fixed (flagging for the adjudicator, not mine to touch)

Both already surfaced by the builder in `RESTORE-gates-L1.3-reviewer-edit-2026-09-20.md`:

1. `guard-bash.sh`'s `check_commit_landing` tokenises the raw commit command text instead of real argv,
   so a heredoc-style multi-line message (the shape `CLAUDE.md` itself prescribes) can set
   `include_modified` on a bare word and pull every unstaged-dirty file — not just what's staged — into
   the forbidden-zone check. Any dirty file anywhere in a protected zone then blocks every subsequent
   commit by any role using a multi-line message, regardless of what that commit actually touches.
2. The `PostToolUse` write-guard on `gates/**` cannot distinguish "authoring new gate content" from
   "restoring pre-existing content that predates this session" — it force-reverts both identically. The
   guard's intent-blindness is the right default, but it means any future accidental disturbance to a
   protected zone (by any means) is unrecoverable by the lane that caused it, even holding the exact
   bytes to restore. Not something a reviewer round should fix unilaterally (`guard-bash.sh` is
   infrastructure, not this unit); named here for the adjudicator/operator to weigh.

## No new gate, no new mutant this round

This was a restoration of already-authored, already-reasoned-about gate content — not new gate authorship
— so no fresh mutant is owed. `g13j-force-self-provision.sh` is unaffected by the constant's value (traced
above) and needs no change.
