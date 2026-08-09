# TODO — `24SPILL-P29` / `gates/seal-repair` (builder round, at `0932ec38`)

**The unit:** `gates/seal-repair`, gated r65 (`79fa68c0`). No `GATES.md`; `CONTRACT.md` is the definition of
done. `G-REP-a` / `G-REP-b` RED at HEAD, `G-REP-c` / `G-REP-d` GREEN and must STAY green.

**The property (CONTRACT §2):** a state ONE unprivileged write can reach must have a way back that keeps the
mission — P1 there is a way back, P2 the fail-closed survives it (automatic republication IS the bypass),
P3 the verdict is the mission's rows and never `openErr == nil`, P4 the act is deliverable with no terminal.

`sh scripts/mutants.sh --exam-residue` → no output, exit 0. Tree clean at `0932ec38`.

---

## The shape (decided before writing, so it can be contested)

**A NEW ENTRY POINT, NEVER A PARAMETER ON `OpenSealed`** (CONTRACT §3.1: 19 call sites in 11 frozen units).

1. `services/knowledge/seal_repair.go` (NEW) — `RepairMissionCommitment(sealedPath, dek, scratchSizeMB)`.
   Reads the sealed store (bounded), decrypts it under the mission key, decodes its envelope for the
   generation THE STORE ITSELF CARRIES, and republishes the commitment beside it at that generation. It
   mints nothing. It writes nothing to the store. It is not on any boot path.
2. The same file carries `repairable(err, sealedPath, storeGen)` — the typed marker — and
   `RepairableCommitment(err)`, so `cmd/scd` can tell a refusal that HAS a route from one that does not.
3. `cmd/scd` gains ONE flag, `-repair-mission-commitment <sealed store path>`, handled before anything else
   in `main` (before `MkdirAll`, before the sweeps, before the registry): it does not serve, it repairs and
   exits.
4. `cmd/scd`'s provision refusal composes **exactly one** `SC-REPAIR-ACT: <command line>` (CONTRACT §3.5)
   from `os.Executable()` and this box's own flags, absolute and shell-quoted. The library does NOT emit the
   marker — one emitter, so "exactly one line" is a property of the code and not of a count.

**WHICH REFUSALS GET AN ACT, AND WHICH MUST NOT.** The rollback (`storeGen < c.gen`) keeps NO act: the
commitment there is intact evidence that a newer generation was sealed, and republishing over it would
launder exactly what `24SPILL-P27` closed. Repairable is only where the companion is unusable:

| store | commitment | boot verdict | act? |
|---|---|---|---|
| gen ≥ 1 | absent | REFUSE | **YES** — republish at the store's gen (`G-REP-a`) |
| gen ≥ 1 | present, unreadable/foreign/undecodable | REFUSE | **YES** — republish at the store's gen (`G-REP-b`) |
| gen ≥ 1 | present, no gen (pre-P27) | REFUSE | **YES** — republish at the store's gen |
| gen S | present, gen C, S < C | REFUSE | **NO** — the rollback; the evidence is intact and must stand |
| gen 0 | present, gen C ≥ 1 | REFUSE | **NO** — minting one would invent evidence the store does not carry |
| gen 0 | unreadable | REFUSE | **YES** — republish the BARE pre-P27 sentinel; still not a mint |
| anything | agrees / torn seal | serves | n/a |

## Order of work

1. [x] Orientation, `--exam-residue`, read `CONTRACT.md` + the arms + `seal_generation.go` /
       `seal_commitment.go` / `seal_db.go` / `cmd/scd`.
2. [x] **Mutant-anchor census BEFORE touching a line** — every frozen mutant that patches a file I must edit.
       Findings, all load-bearing:
   - `g-gen-c` patches `import "fmt"\n` **in `seal_generation.go`** → **that file may gain NO import.**
   - `g-gen-c` also patches `func checkSealGeneration(...) error {\n\tswitch {\n` → **the signature and the
     `switch {` immediately after it are frozen.** Nothing may be inserted between them.
   - `g-gen-d` patches `\tcase storeGen < c.gen:` → that line is frozen.
   - `g-gen-a-the-comparison-is-deleted` patches the exact three lines
     `\t\tif gerr := checkSealGeneration(sealedPath, gen, reading); gerr != nil {…}` AND
     `\t\treading, rerr := readSealCommitment(sealedPath, key)` in `seal_db.go` → both frozen byte-for-byte.
   - `g-gen-a-the-generation-never-advances` patches `\tnext := s.generation + 1`; `g-gen-a-only-the-store-
     advances` patches `\tcerr := publishSealCommitment(s.sealedPath, s.key, next)` → frozen.
   - `g-abs-a-commitment-published-under-a-name-nothing-reads` patches
     `(func publishSealCommitment.*?)\tpath := commitmentPathFor(sealedPath)` (lazy, `/s`) and self-checks
     `grep -cF 'path := commitmentPathFor(sealedPath)' == 1` AFTER the mutation → if `publishSealCommitment`
     is split, the write half must be the FIRST such line after that `func`, and `readSealCommitment`'s copy
     must remain the only other one.
   - `g-l23j-se-custody-falls-back-to-pbkdf2` patches `dek, shred, derr = provisionDEKWithSE(…)` followed by
     `return nil, nil, nil, derr`, and self-checks the 4-value `return nil, nil, nil, fmt.Errorf("read
     mission key material %q: %w", keyFile, err)` → **`provisionSealedStore` must NOT be refactored** and
     its arity must not change. The repair derives its DEK through the SAME two helpers
     (`deriveMissionDEK`, `provisionDEKWithSE`) rather than through a new extraction.
   - `g-l23j-refusal-half-provisions` patches `storePath := filepath.Join(*runDir, "store.db")` in `main.go`
     → that statement stays, exactly once, and the repair branch must not create a second copy of it.
   - `g-br-b` / `g-br-c` self-check counts of `\tct, err := artefact.ReadWhole(sealedPath, bound)` and
     `\tbound, ok := availableBytes(filepath.Dir(workPath))` **within `seal_db.go`** → the repair's own
     bounded read lives in a NEW file and must not reuse those spellings.
3. [x] `services/knowledge/seal_repair.go` — the marker + the repair, with a TOTAL decision table.
4. [x] Mark the two repairable rows inside `checkSealGeneration`'s existing arms (no signature change, no
       new import) and the `readSealCommitment` failure at `OpenSealedDB` (no anchor line touched).
5. [x] Split `publishSealCommitment`'s write half so the repair can publish a BARE pre-P27 sentinel for a
       store that carries no generation, without loosening `encodeCommitment`'s gen ≥ 1 refusal.
6. [x] `cmd/scd`: the `-repair-mission-commitment` flag, the repair runner, the `SC-REPAIR-ACT:` composer.
7. [x] `go build ./...`, `go vet ./...`, my own throwaway tests.
8. [x] `go test -tags gate -count=1 -p 1 ./gates/seal-repair/...` → all four arms.
9. [x] Regression, in this order (they are the ones this fix can break):
       `gates/seal-generation`, `gates/seal-absence`, `gates/seal-checkpoint`, `gates/bounded-read`,
       `gates/L2.3`, `gates/provision-dek`, `gates/zeroize-staging`, `gates/rest-plaintext`, `gates/D0`.
10. [x] **ROT CHECK — the law says every fix is a candidate rot event.** `--verify-applies` ONE UNIT PER
        INVOCATION over a COMMITTED tree for every unit whose mutants patch a file this round touched.
11. [x] `REPORT-24SPILL-P29-builder.md` with CONTRACT §6's five obligations answered, especially §6.4 (the
        laundering residual, re-asked AFTER the fix).

## OUTCOME

`gates/seal-repair` **4/4** (`ok 59.828s`); regression + `gates/D0` (`ok 306.187s`) + `go test ./...` all
green; `--exam-residue` clean before and after. Committed `a1ea3c91`. Report:
`REPORT-24SPILL-P29-builder.md`.

🚨 **THE ROT CHECK FOUND ELEVEN, AND NONE OF THEM ARE MINE.** `24SPILL-P27` rotted every mutant in
`gates/seal-absence` (6/6) and `gates/seal-checkpoint` (5/5) — 0 rotted at `dc60fd57` (pre-P27), 11 at
`0932ec38` (r65's HEAD, before my round), 11 at `a1ea3c91` (mine). Two signature widenings: the `g-abs-*`
self-checks grep the two-argument `publishSealCommitment(s.sealedPath, s.key)` and the `g-chk-*` mutations
target the two-parameter `encodeSealEnvelope(cp, dbImage)`. **REVIEWER's file; reported, not repaired.**
See `REPORT` §5 — including why the loop could not see it (`--verify-applies` was asked of the one unit
whose mutants cannot have rotted).

## HOLES

- **`H-b66-1` — `docs/` STILL HAS NO WORD ON RECOVERY ACTS, AND THIS IS THE FIFTH SHAPE.** `H-r65-2` said a
  fifth was one round away; this is it, and it is the first that is a COMMAND rather than prose. `docs/02`
  L5.6 names the recovery shell and `docs/00` §5 forbids a terminal; nothing says what a refusal must OFFER.
  `gates/seal-repair` §3.5 is a gate freezing a product decision that `docs/` does not make. **OPERATOR.**
- **`H-b66-2` — SE CUSTODY IS SUPPORTED BY THE ACT AND GATED BY NOTHING.** The act line carries
  `-se-custody` when the box was booted with it, and the repair unwraps the DEK through `provisionDEKWithSE`
  (state `Reopen`, because the store is present — it cannot reach the mint branch). No arm in this exam
  boots in SE mode; `CONTRACT.md` §5 says so and declines the axis. So the SE half of the act is REASONED
  and not MEASURED, which is the thing this loop distrusts most. Named rather than quietly shipped.
- **`H-b66-3` — THE REPAIR'S READ BOUND IS THE MISSION'S SCRATCH SIZE, NOT A STATFS.** `OpenSealedDB` bounds
  the ciphertext read by the free space on the volume the plaintext lands on; the repair lands the plaintext
  NOWHERE (memory only, scrubbed), so that volume does not exist for it. The bound it takes instead is the
  mission's configured scratch size — a store whose plaintext cannot fit the scratch is one this box can
  never open, so its commitment is not worth repairing. It is a fact about this box and not a number
  somebody picked, but it is a DIFFERENT fact from the one `gates/bounded-read` froze, and no arm covers it.
- **`H-b66-4` — THE `gen 0` + UNREADABLE-COMMITMENT CORNER IS BUILT AND UNGATED.** Both arms seed with the
  current binary, so every fixture store carries a generation ≥ 1; the pre-P27-store branch of the repair
  (republish the BARE sentinel) is reachable in the field and by no arm here. `gates/seal-generation` §5
  already records that no fixture in this exam can produce a pre-fix store.
- **`H-b66-5` — `gofmt` DEBT UNPAID, DELIBERATELY.** `seal_crypto.go` and `sealed_open.go` are still
  `gofmt`-dirty at HEAD and I have not reformatted them: `gates/bounded-read`'s `g-br-c`/`g-br-g` self-check
  an exact line count of the teardown idiom there. r65 §3 accepted this and recorded the repair as
  reviewer-lane debt. Restated so it is not read as forgotten. Everything this round WRITES is `gofmt`-clean.
