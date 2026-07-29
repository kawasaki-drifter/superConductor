# TODO — 24ZERO-P3 (the crypto-shred's THIRD half: the mission's working PLAINTEXT) + the owed `obs` line

**Round opened at `a9017c9`** (REVIEW-24ZERO-P2-24PROV-P5-accept.md). Two things are gated to this builder:

1. **`gates/D0` G0.10 / G0.3c / `gates/L2.3` G-L23k** — one action: the justfile `obs` line for the
   reviewer's `declaredIndex` #22 (`REVIEW …-accept.md` §9). Blocked last round on the declaration; the
   declaration now exists, so the block is discharged.
2. **`gates/zeroize-plaintext`** — 24ZERO-P3 (HIGH), gate-first and RED-by-compile-failure.
   `gates/zeroize-plaintext/CONTRACT.md` freezes five signatures; **three of them are changes from `void`**,
   and that is the finding.

---

## PHASE 1 — gap analysis

### What exists today

| symbol | today | frozen by the contract |
|---|---|---|
| `knowledge.ShredCorpusFile(path)` | `func(string)` — void, `shredDBFiles` | `func(string) error` |
| `knowledge.shredDBFiles` / `shredFile` | void, best-effort, every error discarded | must carry a failure out |
| `(*SealedDB).Scrub()` | void; `_ = s.closeDB()` | `func() error` |
| `knowledge.WorkingPlaintextGone` | **does not exist** | `func(string) (bool, error)` |
| `(*SealedStore).Zeroize()` | void; `_ = os.Remove(...)` at the end | `func() error` |
| `(*SealedStore).ShredHalf()` | **does not exist** | `func() cryptoshred.Half` |
| `newRAMScratch` cleanup | `func()` — `_ = hdiutil detach -force` | must return `error` (contract §3, fix property 3) |
| `cmd/scd` `shredEffect` | `sealed.Zeroize(); if keyShred != nil { return keyShred() }; return nil` | ONE `cryptoshred.Shred` over key + blob + **plaintext** halves |

### Order of work (what blocks what)

- **B0 — the `obs` line.** Independent of everything below. Clears three of the four intended REDs. Do first,
  commit alone, so the 24ZERO-P3 diff does not carry it.
- **B1 — `services/knowledge` destroy path returns errors.** `shredFile` → `shredDBFiles` → `ShredCorpusFile`
  + `Scrub`. The oracle inside `shredFile` is `os.Lstat` AFTER the attempt, never the attempt's own return —
  the same rule one layer down that `cryptoshred` applies one layer up. Blocks B2, B4, B5.
- **B2 — `WorkingPlaintextGone`.** Pure observation over `path` + `-wal`/`-shm`/`-journal`. It must NOT be
  derived from B1 (contract Forbidden #2): it re-`Lstat`s and can DISAGREE. Blocks B4.
- **B3 — `newRAMScratch` cleanup becomes `func() error`** (darwin hdiutil detach + `!darwin` `/dev/shm`
  `RemoveAll`), and its two call sites (`sealed_open.go`, `scratch_testseam.go`). Blocks B4.
- **B4 — `SealedStore.Zeroize() error` + `ShredHalf()`.** Zeroize = scrub + detach + key destroy, every
  failure joined and named; ShredHalf = `{"working plaintext", Zeroize, WorkingPlaintextGone ∧ not-mounted}`.
  Blocks B5.
- **B5 — the caller obligations** (contract §3): `shredEffect` composes THREE halves in ONE `cryptoshred.Shred`
  (so PBKDF2 mode is one genuinely-attempted half, not an unconditional `nil`); the `:216` comment *"it is
  the plaintext scrub and it cannot fail"* does not survive; the sealed reopen's `ShredCorpusFile` error is
  no longer dropped.
- **B6 — run `go test -tags gate -count=1 ./gates/zeroize-plaintext/`** and the regression set
  (`gates/L2.3`, `gates/operator`, `gates/provision-reopen`, `gates/antipattern`).

### Idempotency is REQUIRED, not a nicety — found while reading G-PT-g

`G-PT-g` calls `ss.Zeroize()` at step (2) and then `cryptoshred.Shred(ss.ShredHalf())` at the end, so
**`Zeroize` runs TWICE on a mission that is already destroyed**. If the second run reports the failure of a
detach that already happened, `Shred` records "destroy reported an error and the thing was then observed
GONE" → a survivor → G-PT-g RED for a reason that is not the property. So each destructive sub-step is
performed at most once and is a no-op after it has succeeded (`scratchStop` is nil'd on success;
`sql.DB.Close` is already idempotent). The observation is untouched by this: it re-reads the filesystem
every time and is free to disagree.

---

## PHASE 2 — items

- [ ] **B0** justfile `obs` line, `declaredIndex` #22
- [ ] **B1** `shredFile`/`shredDBFiles`/`ShredCorpusFile`/`Scrub` return errors
- [ ] **B2** `WorkingPlaintextGone`
- [ ] **B3** `newRAMScratch` cleanup → `func() error`
- [ ] **B4** `SealedStore.Zeroize() error` + `ShredHalf()`
- [ ] **B5** caller obligations in `cmd/scd`
- [ ] **B6** gate run + regression set

---

## HOLES

### `H-pt-1` — `ShredCorpusFile`'s IFF makes a FAILED OVERWRITE that was then successfully unlinked report `nil`

The contract: *"It returns nil IF AND ONLY IF nothing remains at path or at any of its sidecars."* The state
that falls in the gap is a **non-writable file in a WRITABLE directory**: `OpenFile(O_WRONLY)` fails, so the
plaintext is never overwritten, but `os.Remove` succeeds (unlink is a directory permission), so nothing
remains at the path and the IFF requires `nil`. The bytes are unlinked-but-unoverwritten — on a RAM scratch
that is fine (the volume is detached moments later and the medium is cleared by physics), on durable storage
it is the exact residue `shredFile`'s overwrite exists for.

Implemented to the contract as written (`nil`), because the IFF is explicit and I do not get to soften a
frozen signature. Recorded because the two rules genuinely conflict on that one state and the reviewer owns
the choice. The overwrite's failure is *not* silently dropped in the state that matters — when the file
survives, the cause is carried into the refusal.

### `H-pt-2` — nothing in the frozen surface observes the *staging* corpus, only the *working* one

`WorkingPlaintextGone` is asked about the mission's working DB. The sealed reopen path shreds a SECOND
plaintext (`cmd/scd`'s staging `corpus.db`, `G-REOPEN-d`'s subject) and there is no `Gone` for it — its
destruction is now error-returning (B5) but it is still *attempt*-reported, not *observation*-reported.
`ShredCorpusFile`'s own final `Lstat` narrows this a lot (it returns `nil` only over an observed absence),
so what is left is that no HALF names it. Not invented: flagged.

### `H-pt-3` — `Zeroize` reports the detach failure, and nothing re-attempts the detach

Fix property 3 is now live: a scratch volume that will not detach reaches `Zeroize`'s error and the
confirm boundary refuses. What no longer happens anywhere is a RETRY — `SweepOrphanedScratch` sweeps
orphans at the NEXT `OpenSealed`, which on a captured box is never. The half is honestly reported as a
survivor, which is the contract's requirement; whether an appliance that cannot detach should escalate
beyond a 500 is a product question I did not answer.

### `H-pt-4` — `SealedDB.Scrub`'s sqlite close error now reaches the operator

The contract freezes `Scrub() error` with *"same rule, same reason"* and does not say what the CLOSE failure
is. I joined it in: a shred that ran while sqlite still held the handle can be undone by the eventual close
flushing cached plaintext pages, which is the reason the close is there at all (`seal_db.go`'s own comment).
So a close failure is a plaintext-survival condition and it is reported. If the reviewer wants the close
error out of `Scrub`'s contract it is a one-line change, but silence was not an available option here.

### `H-pt-5` — REVIEWER-OWNED ROT: `gates/provision-reopen/mutants/g-reopen-d` cannot survive this contract

`g-reopen-d-no-shred-plaintext-staging.sh` replaces the **expression** `knowledge.ShredCorpusFile(stagingCorpusPath)`
with the **statement** `_ = stagingCorpusPath`. That was well-formed against a `void` call. The contract
makes the call yield a value the caller must consume, so **every** form of the fixed call site (`if err := …;`,
`err := …`, `_ = …`) turns that substitution into a compile error — and the mutant's own did-it-apply greps
still pass, so it reports RED over `setup: build`. **This is `g-l23j`'s class exactly** (REVIEW §2), found by
the same practice: grep `gates/*/mutants/` for every call site a contract renames or re-types. It is in
`gates/` and it is not mine to repair. Detail + the payload that would work: `REPORT-24ZERO-P3-builder.md`.

### `H-pt-6` — `gates/operator-runtime/mutants/g-oprt-a-noop-shred.md` prose names `keyShred`, which no longer exists

Contract §3 requires ONE `cryptoshred.Shred` over the key, blob and plaintext halves, so
`provisionSealedStore` now returns the key halves (`[]cryptoshred.Half`) instead of a pre-composed
`keyShred func() error`. The `.md` mutant is documentation of a 2026-07-27 certification, not a runnable
`.sh`, so nothing goes silently green — but its payload no longer describes any code in the tree. Reviewer's.

### `H-l23e` — still open, fourth round, and it is `gates/`

`gates/L2.3/g_l23e_canary_scan_test.go` has no `//go:build gate`, so `just test` is permanently RED with
`undefined: scanVolumeForCanary`. Named again because it is still true; it is a one-line edit inside
`gates/` and I may not make it.
</content>
</invoke>
