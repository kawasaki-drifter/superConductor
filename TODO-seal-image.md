# TODO — gates/seal-image (24SPILL-P37 + 24SPILL-P36, ONE unit)

Gated r75, `gates/seal-image/CONTRACT.md`. `G-IMG-a`/`-b`/`-d` RED at HEAD, `G-IMG-c` GREEN and must
stay green.

## The defect in one line
`seal_db.go:886` is `pt, err := os.ReadFile(s.workPath)`. It never asks whether those bytes are **the**
database this product just closed (`P37`: the WAL is not folded in when a second sqlite connection is
open across `Close`, and sqlite skips the checkpoint SILENTLY), nor whether they are **a** database
this product can open (`P36`: one forged `sqlite_schema` row and the whole image is rejected forever,
with every attestation minted correctly).

## The two halves, and why one fix cannot be a path-parse (§3.1)
`SealedStore.Close` = `Store.Close` (→ `db.Close()`) → `sealed.Seal()` → `detachScratch()`.
So by the time `Seal` runs the sqlite handle is GONE — the checkpoint can only be taken by the live
handle, i.e. inside `Store.Close` **before** `db.Close()` (§3.2, and it is `H-b76-2`'s trap inverted).
And the parse must certify `pt` (the bytes), not `s.workPath` (the path) — builder dry-pass Q3
measured the path-parse defeated by the same writer it was written against (DIRECTION B).

## Items, in order

1. **[ ] MEASURE FIRST — the checkpoint question, which nothing in this tree has ever asked.**
   Does `PRAGMA wal_checkpoint(TRUNCATE)` on the live handle SUCCEED while `/usr/bin/sqlite3` holds an
   idle connection? Record `(busy, log, ckpt)`. This decides the entire shape of the `P37` fix and it
   is currently a guess. **If it is busy, a wait is not a remedy (§3.5) and the answer must be to
   materialise a recovered serialization instead.**
2. **[ ] MEASURE — §6.4, on the product's OWN close.** Does `work.db-wal` exist after `Store.Close()`,
   at what length, honest vs held? The reviewer measured `/usr/bin/sqlite3`'s close, one host; the
   builder's dry pass measured `modernc` REMOVING both under `file:%s`. Neither is the product's close
   with a holder present.
3. **[ ] MEASURE — §6.2, which statement forces the parse.** `p36_seal_parse_probe_test.go` (my own dry
   pass) already has the matrix; re-run it and quote it. `sql.Open` alone and `PRAGMA schema_version`
   are both 100 % blind — that second one is `gates/seal-image` §6.8 mutant (1), which is mine.
4. **[ ] Build the `P37` half in `Store.Close`.** Checkpoint asked for explicitly, status READ, and its
   failure must NOT be returned from `Store.Close` — `SealedStore.Close` returns early on that error,
   `Seal` never runs and the plaintext stays on the scratch (§2 P3, and `Seal`'s own comment).
   The report has to travel THROUGH the seal, the way the record mark's absence does.
5. **[ ] Build the `P36` half in `Seal`.** Fresh connection over the BYTES: materialise `pt`, parse it,
   shred the materialisation. ⚠️ `shredDBFiles` walks `dbWorkingSet(workPath)` and will NOT reach a
   temp name of its own (dry-pass Q4 caveat) — shred it explicitly or the fix for an availability
   finding manufactures new mission plaintext.
   ⚠️ `?mode=ro` LEAVES `-wal`/`-shm` after close; `?mode=ro&immutable=1` creates nothing and is
   semantically correct (dry-pass Q5, contract §3.4).
6. **[ ] `G-IMG-b`: the operator must not get the engine's sentence** — "database disk image is
   malformed" / "malformed database schema" are forbidden BY NAME (`docs/00` §5).
7. **[ ] `G-IMG-d`: a reader is not a writer.** Whatever `Seal` says when the image is short must be
   distinguishable from `gates/seal-checkpoint`'s write accusation, AND `seal-checkpoint`'s refusal
   must still fire on a real write attack (§3.7 — that unit stays green).
8. **[ ] Run the gate**, then the frozen neighbours: `gates/seal-checkpoint`, `gates/seal-corpus`,
   `gates/seal-generation`, `gates/seal-absence`, `gates/zeroize-plaintext`, `gates/corpus-*` (§6.6).

## Owed to the REPORT (§6, non-negotiable)
1. the checkpoint status and what was done when it was not OK
2. which statement forces the parse, measured red-on-forged / clean-on-healthy
3. bytes or path — and if path, what makes them the same thing
4. §3.3 re-measured on the product's own close
5. **what happens to a mission ALREADY SEALED in either state** (every field box shut down with a
   second connection open is in that state)
6. what this cost `gates/seal-checkpoint`'s and `gates/corpus-*`'s accepted mutants
7. journal-mode change ⇒ say what durability it traded

## HOLES
*(none yet — filled as they are found)*

---

## STATE at 8693f157 — BUILT, gate GREEN 4/4

- [x] item 1 — MEASURED. ⭐ `ckpt == log` is the discriminator; `busy` and `log` are BOTH false
      (`busy=1 log=36 ckpt=36` over a COMPLETE main file). `p37_checkpoint_probe_test.go`.
- [x] item 2 — MEASURED on the product's own close, honest and held, before and after the fix.
- [x] item 3 — MEASURED. `sql.Open` and `PRAGMA schema_version` both 100 % blind; `sqlite_schema` reads bite.
- [x] items 4–7 — built. `gates/seal-image` `ok 57.243s`.
- [x] item 8 — 11 seal/zeroize neighbours green; 20 units `--verify-applies` clean, rot debt ZERO.

## HOLES
1. `G-IMG-a` cannot red the `parse-the-path-not-the-bytes` mutant once the fold-in is ordered first — the
   interlock is closed by construction and enforced by no arm. Contract §5 predicts this shape.
2. The `ckpt < log` recovery limb is UN-GATED: no arm reaches the reader-pinned-first state.
3. 🚨 `gates/scan-destination` `G-CELL-b` goes INCONCLUSIVE on `PRAGMA wal_checkpoint(TRUNCATE)` —
   `bSelectList` hard-codes ONE expression for every PRAGMA and this one returns THREE. **Gate-side; handed
   back, not routed around.**
4. `gofmt -e -l` is dirty on three pre-existing files nobody touched this round.
