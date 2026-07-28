# REVIEW-24REC-P3 — mutant pass over `G-L2.2i` (reviewer)

**Phase: ACCEPTANCE (§3).** Gate `G-L2.2i` was frozen and RED at HEAD `2b74158`; builder fix `fea244b`
(+ report `56e4ece`) turned the teeth GREEN. Dave's `ac245ae` reverted a builder-authored CONTRACT
change-log row and left the closure row for the reviewer to land at the mutant pass. This is that pass.
I read the implementation (`record_chain.go`, `store.go` schema, `sealed_open.go`) — permitted now, and only
now, because the gate is frozen and cannot learn from what it reads.

## What I did

**No new gate authored.** `G-L2.2i` (teeth + two controls) was the reviewer's own from `d1167d3` and stays
frozen. Adding a gate at acceptance is legitimate only if acceptance exposed a protocol hole; it did not.

**Four mutants written** to `gates/L2.2/mutants/`, one `.sh`+`.gate` pair each, all certified RED:

| mutant | deletes | reds |
|---|---|---|
| `g-l22i-verify-no-keyed-check` | the keyed-marker consultation in `VerifyRecord`'s `!present && count==0` branch (the exact pre-fix defect the prover measured) | teeth `TestG_L22i_KeyedDropBothDetected` |
| `g-l22i-genesis-not-idempotent` | the `ensureKeyedGenesis` `if present { return nil }` guard, so a reopen re-mints the genesis and re-hides the wipe | teeth `TestG_L22i_KeyedDropBothDetected` |
| `g-l22i-no-genesis-anchor` | the genesis-anchor write at keying (cold keyed store then reads `present=false` → refused) | control `TestG_L22i_ColdKeyedVerifiesClean` |
| `g-l22i-no-anchor-crosscheck` | the present-anchor count/tail cross-check (24REC-P2, on the keyed path) | control `TestG_L22i_KeyedDropRecordOnlyDetected` |

Two mutants target the teeth by two independent mechanisms, so both the `record_keyed` marker **and** its
idempotency are separately proven load-bearing — the idempotency mutant is the important one: a "write genesis
if anchor absent" fix with no marker-gate passes the teeth once but re-hides the wipe on the next reopen, and
`g-l22i-genesis-not-idempotent` is exactly that near-miss. Each control has a mutant reding it, so neither is
decoration (§4 "both halves, always").

**`--apply-all` result, verbatim:**

```
$ sh scripts/mutants.sh --apply-all gates/L2.2
  g-l22i-genesis-not-idempotent.sh: RED  (gate TestG_L22i_KeyedDropBothDetected caught it, -tags 'gate')
  g-l22i-no-anchor-crosscheck.sh: RED  (gate TestG_L22i_KeyedDropRecordOnlyDetected caught it, -tags 'gate')
  g-l22i-no-genesis-anchor.sh: RED  (gate TestG_L22i_ColdKeyedVerifiesClean caught it, -tags 'gate')
  g-l22i-verify-no-keyed-check.sh: RED  (gate TestG_L22i_KeyedDropBothDetected caught it, -tags 'gate')
  g22a-add-delete-method.sh: RED  (gate TestG22a_RecordIsAppendOnly caught it, -tags 'gate')
  g22b-add-corpus-write.sh: RED  (gate TestG22b_NoCorpusWritePathAtRuntime caught it, -tags 'gate')
  g22c-add-queryall.sh: RED  (gate TestG22c_QueriesAreBounded caught it, -tags 'gate')
  g22c-cap-bypass.sh: RED  (gate TestG22c_QueriesAreBounded caught it, -tags 'gate')
  g22c-limit-unbounded.sh: RED  (gate TestG22c_QueriesAreBounded caught it, -tags 'gate')
  g22c-topk-unbounded.sh: RED  (gate TestG22c_QueriesAreBounded caught it, -tags 'gate')
  g22d-skip-validate.sh: RED  (gate TestG22d_AppendRefusesInvalid caught it, -tags 'gate')
  g22f-second-file.sh: RED  (gate TestG22f_OneFile caught it, -tags 'gate')
  g22g-drop-triggers.sh: RED  (gate TestG22g_RecordRefusesRawDML caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Full L2.2 suite green at HEAD: `go test -tags gate -count=1 ./gates/L2.2/` → `ok`.

**Closure row landed** in `gates/L2.2/CONTRACT.md` (reviewer-authored; the row `ac245ae` reserved for this
pass, with `REPORT-24REC-P3.md` in hand). `24REC-P3` is DONE.

## Builder's HOLES — resolved / deferred

1. **`record_keyed` is itself a droppable table.** *Resolved as honest limit, not a defect.* An attacker who
   drops all three tables returns to cold-shaped — the same in-DB-witness recursion the anchor already has; it
   terminates only at the L2.3 seal / hardware root of trust (docs/00 §3). The gate scopes drop-`record`+`record_anchor`
   (the case 24REC-P2's closure claimed to cover), and the marker closes exactly that. Correctly named, not
   over-gated. I did **not** manufacture a gate for the triple-drop — a gate for the seal backstop belongs to
   L2.3, unbuilt (see the frontier-DRY note: don't manufacture a gate for an unbuilt unit).
2. **24PROV-P2 (reopen route) vs this direct drop-both.** *Deferred — remains OPEN·REVIEWER, awaiting Dave's
   `Status`.* The builder is right that `carryRecord` (already accepted) covers the online-reopen route and that
   genesis+marker additionally catch a direct drop-both on a reopened keyed store; `gates/provision-reopen`
   stays green. I did not gate 24PROV-P2 here — same-`!present`-branch root cause, but a distinct finding with
   its own row; not folded in.
3. **CONTRACT change-log correction — builder appended a row.** *Resolved: superseded.* `ac245ae` reverted that
   builder row (contract is read-only to the builder in its entirety, PROMPT-BUILD §3); the correction now lives
   in the reviewer-authored acceptance row I just landed. The builder's instinct — preserve append-only history
   rather than rewrite the frozen 2026-07-27 row — was the right *content* judgement in the wrong *channel*, and
   it recorded that honestly. The CLOSED OPEN-FINDINGS `24REC-P2`/`24WIRE-P1` notes stay Dave's `Status` domain.
4. **No per-round tripwire observer.** *Deferred — this is the OPEN `24TRIP-P3` shape, one unit over.* The
   builder correctly declined to wire a source-regex proxy (the "green over a regression" antipattern). `G-L2.2i`
   proves the property under `-tags gate` but is not in the `just tripwire` `-run` subset, so a regression of the
   fix would be caught only at the next acceptance sweep, not per-round. Left as the genuine design tension it is;
   folding G-L2.2i into the tripwire subset is 24TRIP-P3's remedy, not this gate's to invent.

## What the builder was right about

- **The idempotency-by-marker crux.** The report flags that a naive "write genesis if anchor absent" re-hides
  the wipe on reopen, and builds the marker-gated idempotency instead. My `g-l22i-genesis-not-idempotent` mutant
  independently confirms this is load-bearing — remove the guard and the teeth go RED. This is the subtle heart
  of the fix and the builder saw it before I did.
- **`InstallAnchorKey` now returns `error`.** Correctly identified as *not* a frozen CONTRACT signature (the
  contract names `Open`/`Append`/`Query`/`Retrieve`, not `InstallAnchorKey`), every call site used it as a
  statement, all still compile. No contract drift; I verified `go build ./...` is clean via the mutant runs.
- **Non-vacuity self-check.** The builder stashed the four product files and watched the teeth fail before
  trusting green — the same discipline this pass mechanizes. Honoring that channel: it was right.

## My own errors / notes

- **Design caution I nearly got wrong:** my first sketch of `g-l22i-verify-no-keyed-check` was to flip
  `if keyed {` → `if false {`, which leaves `keyed` unused and fails to *compile* — the runner would have
  reported "GATE DID NOT EXECUTE" (a runner error, return 4), **not** a passing mutant, and I might have
  misread a clean tree as success. I caught it before writing and instead delete the whole marker-consultation
  block (no orphaned var). Recording it because a compile-failure mutant that reads as "didn't execute" is
  exactly the false-signal class the runner's zero-tests-ran backstop exists for, and I should treat any
  "did not execute" as red-flag, never green.
- **g-l22h has no mechanical `.sh` mutant** — only `.md` write-ups (`g-l22h-verify-noop.md`,
  `g-l22h-anchor-revert.md`), so `--apply-all` does not exercise it. That is a pre-existing state of the
  already-accepted `G-L2.2h`, out of scope for 24REC-P3; noting it, not fixing it, so a future pass can decide
  whether to mechanize those two.

`24REC-P3` DONE. Status flip for `24REC-P3` (and its coupled `24PROV-P2`, unchanged) is Dave's.
