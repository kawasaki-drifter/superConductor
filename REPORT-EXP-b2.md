# REPORT-EXP-b2 — `surface/export` tree, builder round 2: `gates/L2.7` committed and fully green;
`services/export` built to green against `gates/L3.6` E1–E9; blocked on a second a03-ledger hand-back

*Tree: `surface/export`. Reads `REVIEW-EXP-r2.md` and `REPORT-EXP-b1.md` first — this round opens with
r2's "what's next" item 1.*

## Part 1 — closed out `gates/L2.7` (r2's item 1)

Committed the prior round's uncommitted work exactly as staged (`services/classification/`,
`cmd/scd/main.go`, `services/knowledge/store.go`, `services/knowledge/library_scoped_reads.go`,
`REPORT-EXP-b1.md`) — the a03 ledger already carried both symbols as of `cc420753f`, so this landed
cleanly (`b0e20df20`). `ops/conductor/DIGEST-20261012.md`'s pre-existing modification (not this tree's,
noted in b1) was left untouched and unstaged, as before.

Re-ran `gates/L2.7` IN FULL against the committed HEAD — the one thing `REPORT-EXP-b1.md` predicted but
could not measure:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L2.7/...
# PASS x15, ok  superconductor/gates/L2.7  14.431s
```

`G-L27-c1-wire` and `G-L27-c5-mutate` are confirmed green against committed `HEAD` — the clone-HEAD
mechanical gap b1 flagged is closed by the commit alone, no code change needed.

Also ran the standard post-commit integrity checks (CLAUDE.md "run after EVERY commit"):

```
sh scripts/citations.sh --check     # CENSUS: cited=420 resolving=415 declared=0 violations=0
sh scripts/lineage.sh --check       # files=415 json-bindings=11 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
```

And independently re-verified the one hole `REPORT-EXP-b1.md` left unmeasured:

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/library-scoped-reads/...   # ok, 21.7s
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.8/...                    # FAIL — see HOLES, unrelated
```

## Part 2 — built `services/export` against `gates/L3.6` E1–E9 (r2's item 1, second half)

New package `services/export/export.go`, implementing `gates/L3.6/CONTRACT.md` §2's frozen signatures
exactly: `Destination`/`NewLocalDestination`/`ErrNetworkDestination` (E2), `Confirm` (E1), `Artifact`
(E3/E6), `RenderFunc`/`RecordFunc` (the two injected effects), `Shell`/`NewShell`/`Export` (E1/E5/E7
sequencing). Plus the one shared-file touch the addendum names: `core/auth.Gate` gains
`Export Gate = "export"`.

**Design choices, where the CONTRACT left them to the builder (H-L36-home, H-L36-operator-id-derivation):**

- `NewLocalDestination` refuses leading `\\`/`//` (checked before `url.Parse`, since a bare `//path`
  parses as a scheme-less URL that would otherwise slip through), any URL with a non-empty scheme, any
  non-absolute path, and the `/net/…` automount prefix — in that order. Accepts every other absolute
  path. This is the STRING-SHAPE refusal only, per CONTRACT.md §2/§6 (`H-L36-live-mount` — no real
  statfs/mount-table check).
- `Shell.authorize` mirrors `services/operator.Shell.authorize` exactly: gate-match BEFORE `Verify`, so
  a cross-gate replay (a validly-signed Zeroize/OpAccess grant) is refused without reaching the crypto
  check at all — then the envelope-binding check (`Grant.Payload == []byte(e.ID)`) after Verify succeeds.
- `operatorID` (`H-L36-operator-id-derivation`) is `hex.EncodeToString(operatorPub)` — deterministic,
  non-empty whenever the public key is, stable for the life of one `Shell`. The gate asks for exactly
  that and no more (`g36e7_record_test.go`'s own comment: "gates only that `operatorID` is non-empty
  and stable per-shell, not any particular derivation").
- `Export` writes the three forms to `filepath.Join(dest.path, e.ID+{".pdf",".sidecar.json",".md"})`,
  `MkdirAll`-ing `dest.path` first (every CONTRACT-named use passes a directory, never a file path).
  No gate in this round checks the files on disk directly, but CONTRACT.md §2's own text says the three
  forms "were written under dest" on success, so I built it rather than skip it — `os.WriteFile`,
  nothing cleverer.
- `pdfHash` passed to `record` is computed by `Shell` from the PDF bytes the renderer actually
  returned (`sha256.Sum256(a.PDF)`), never trusted from the renderer — exactly what
  `g36e7_record_test.go`'s header names as the property being checked ("Shell must derive pdfHash
  itself... never trust a renderer to self-report it").
- A `record` failure is wrapped (`fmt.Errorf("export: record: %w", err)`) so `errors.Is` sees the
  underlying cause — `TestG36E7_ARecordFailureIsNotReportedAsSuccess` checks this specifically.

**Gate state — all of E1–E9 green on the first run:**

```
CGO_ENABLED=1 go build ./...                              # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...
# PASS x19 (every TestG36* including sub-tests), ok  superconductor/gates/L3.6  0.327s
```

This includes the three §5-named mutant classes being CAUGHT by the (unmodified) checker from
`g36e3469_renderfunc_contract_test.go` — `g-l36-e3-unknown-dropped`, `g-l36-e4-max-to-min`, and the
`g-l36-e6`/`g-l36-e9` shapes it also exercises — against the reference `RenderFunc` that file defines,
exactly as r2 scoped this round ("the real mutant pass is owed against the builder's actual renderer").
I did not re-point the checker at my own code (that re-pointing is the reviewer's recorded amendment,
per `CONTRACT.md` §7's own note) — but every test in the file passed unmodified, so nothing about my
`Shell`/`Confirm`/`Artifact` shapes conflicts with it.

## Why I have not committed `services/export` — HAND-BACK, same mechanism as `REPORT-EXP-b1.md`

`NewLocalDestination` and `NewShell` are both exported, and neither has a production caller — by
`gates/L3.6/CONTRACT.md` §3's own design: *"Wiring `POST /v1/export` itself... is a prepared diff...
not this contract's to restate"* and the tree addendum explicitly reserves that wire change for the
prepared-diff channel. Verified independently, not taken on my own code's word:

```
grep -rn "export\.NewShell\|export\.NewLocalDestination" --include="*.go" . | grep -v "_test.go:" | grep -v "/gates/"
# (no output — no production caller anywhere)

CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/...
# A03-LEDGER FAILED — 2 exported symbol(s) ... ADDED
#   services/export/NewLocalDestination
#   services/export/NewShell
# The ledger went from 29 to 31.
```

This is the ledger's own named, permitted shape again — landed ahead of its consumer, on purpose, and
the CONTRACT says so in writing (§3, §7's "H-L36-home"). It is not a regression (no caller was removed;
there never was one). I ran the FULL `just tripwire` to make sure this is the *only* thing this round's
work reds, not just the one test I expected:

```
just tripwire
# everything else green/UNREACHABLE-PER-ROUND as expected; the ONLY RED line:
#   frozen-ledger-delta-detector (24SPILL-P21 meta-tripwire) -> ./gates/antipattern/ TestA03Ledger_TheStandingSetIsFrozen  RED
```

(This also incidentally re-confirms the `/Volumes/sc-*` scratch-contention symptom `REVIEW-EXP-r1.md`/
`REPORT-EXP-b1.md`/`REVIEW-EXP-r2.md` each hit is NOT present this round — `seal-persistent-custody-decision`
ran green this time. Third-time's-the-charm, or just shared-machine contention that isn't always live;
not this tree's to chase either way.)

I did not write `gates/antipattern/g_a03_ledger_test.go` myself — that file is reviewer-owned, same rule
`REPORT-EXP-b1.md` already applied once this tree. `services/export/` sits uncommitted in the working
tree, exactly as built, for the same reason b1 gave: it is a complete, gate-verified implementation of a
reviewer-frozen CONTRACT's exact signatures, not a builder-invented seam — discarding it would mean
redoing identical work next round for nothing.

## What is uncommitted, exactly

```
 M core/auth/auth.go           (the one Export Gate constant, addendum §0's permitted shared-file touch)
 M ops/conductor/DIGEST-20261012.md   (pre-existing, not mine — left untouched, per b1/r1/r2)
?? REPORT-EXP-b2.md            (this report)
?? services/export/            (export.go — complete, gate-verified)
```

**Confirmed by attempting it, not assumed:** `git add REPORT-EXP-b2.md && git commit -m "..."` — i.e.
committing ONLY this report, nothing under `services/export/` or `core/auth/` — was refused by
`guard-bash.sh`'s `PreToolUse` hook with the identical `TestA03Ledger` tail. The hook runs `just
tripwire` unconditionally on any commit-shaped command, over the whole working tree, regardless of
which paths are staged — so with `services/export/` sitting in the tree uncommitted, EVERY commit from
this role is blocked right now, not just one that would land those files. Nothing in this round can
reach history until the reviewer's a03 row lands.

## What's next (not this round)

1. **Reviewer**: verify the a03 case above (same check I ran), and if it agrees, add
   `services/export/NewLocalDestination` and `services/export/NewShell` to `a03Ledger` in
   `gates/antipattern/g_a03_ledger_test.go`, each with its own reason, confirm
   `go test -tags gate -count=1 ./gates/antipattern/...` green, record the decision.
2. **Builder** (next round): once (1) lands, `git add core/auth/auth.go services/export/ REPORT-EXP-b2.md
   && git commit`. `just tripwire` should then be fully green (nothing else in this round touched a
   tripwire-covered path) — worth a final confirming run before declaring the tree's two queued units
   (`Q-L2.7` → `Q-L3.6`) both done.
3. **Reviewer, regardless of (1)**: the real mutant pass this unit still owes — `sh scripts/mutants.sh
   --apply-all gates/L3.6`, foreground, to completion, now that a concrete renderer-adjacent `Shell`
   exists (though note: there is still no concrete `RenderFunc` — `H-L36-home`'s renderer itself was
   never asked for by any gate in this unit; `g36e3469_renderfunc_contract_test.go`'s checker is proven
   against a REFERENCE render, not mine, because `Shell.Export` takes an injected `RenderFunc` rather
   than owning one. Whether this unit is "done" without ANY concrete renderer ever being written is a
   question for the reviewer's acceptance reading, flagged in HOLES below, not decided here).
4. Once this tree's two units are both accepted, the operator's own "coming home" merge
   (`ops/conductor/EXPORT-TREE.md`) is the next act — not this loop's.

## HOLES

- **`gates/L3.8` FAILED when independently re-run this round — confirmed PRE-EXISTING and UNRELATED,
  not touched, not fixed (out of this tree's scope per addendum §0: "nothing about L3.7, L3.8, L3.9 or
  L5.8").** Failure is in the X10 composer mechanism's refusal accounting
  (`TestGL38X10d_RefusalAccountingUnaffectedByComposition`,
  `TestGL38X10i_ComposerFailureFallsBackToSpanList`) — nothing to do with `classification`,
  `corpus_chunk`, or anything this tree touches. Recorded as a data point for whichever tree/role owns
  L3.8 (main tree, per the pinned `24L38-P2`/`24L38-P3`/`D-29` work in the addendum), not acted on here.
- **Whether `services/export` is "done" with zero concrete `RenderFunc` ever written is unresolved.**
  `Shell` takes `RenderFunc`/`RecordFunc` as constructor arguments by design (CONTRACT.md §2) — there is
  no gate in this unit that requires a concrete PDF/A writer to exist, only that the injected function
  SATISFIES the contract (which the reference render in the gate file already proves is checkable). If
  the reviewer's acceptance reading wants an actual builder-authored renderer landed in production
  before calling L3.6 done, that renderer (and its home, `H-L36-pdfa-conformance`'s PDF/A byte format)
  is new work this round did not do — flagged rather than assumed either way.
- **`H-L36-home`, `H-L36-live-mount`, `H-L36-pdfa-conformance`** (r1/r2, unchanged) — still open, per
  CONTRACT.md §6.
- **No prepared diff written for `POST /v1/export`'s `docs/07` row.** CONTRACT.md §3 and addendum §0
  both say this is a prepared-diff item, not restated here; I did not write one this round because
  nothing in `gates/L3.6` asked for it and the route's own shape (request/response JSON, how a client
  supplies `Confirm`/`Destination`) is not frozen by the CONTRACT either — writing one would mean
  inventing wire shape the CONTRACT deliberately left silent. Flagged rather than silently skipped.

## Commands I ran, in order

```
git status --short ; git log --oneline -15                                    # orientation
CGO_ENABLED=1 go build ./...                                                   # clean, before committing b1's work
git add services/classification/ cmd/scd/main.go services/knowledge/store.go services/knowledge/library_scoped_reads.go
git add REPORT-EXP-b1.md
git commit -m "..."                                                           # b0e20df20
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L2.7/...                  # PASS x15
sh scripts/citations.sh --check ; sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/            # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/library-scoped-reads/...     # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.8/...                     # FAIL, unrelated (see HOLES)
# built services/export/export.go, added core/auth.Export
CGO_ENABLED=1 go build ./...                                                   # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...                  # PASS x19
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/...  # FAIL, hand-back
just tripwire                                                                  # RED, only the a03 line
```
