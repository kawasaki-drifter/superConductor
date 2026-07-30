# TODO — the round `REVIEW-24COST-P1-24CITE-P1-accept.md` §11 opened

*Builder memory. Read `REVIEW-24COST-P1-24CITE-P1-accept.md` §11 first — it is the list; this file is the
plan, the order, and what I measured on the way.*

Reviewer HEAD at start: `076fa5a4`. Six items owed, four gate-first RED units:
`gates/bounded-read` (NEW) · `gates/zeroize-staging` (`G-STG-t`, `G-STG-v`) · `gates/guard-output`
(`G-GO-cite-a`) · `gates/verb-cite` (does not compile).

---

## The order, and what blocks what

| # | item | unit | blocked by | state |
|---|---|---|---|---|
| 1 | `index` out of `guard.CorpusChunkForContext` | `gates/verb-cite` | nothing — it is a deletion | DONE |
| 2 | CITE-3's three fixture items in `cmd/scd/verbs_gate.go` | `gates/guard-output` `G-GO-cite-a/b` | nothing (the PRODUCT half of CITE-3 already shipped last round: `guard.CitationsForScreening`, wired into `answerText`/`reportText`) | DONE |
| 3 | obligation 16 — the READ is bounded, not only the decision | `gates/zeroize-staging` `G-STG-t` | **item 5**: it must land in the ONE HOME or the eight new sites get the decision-bound and not the read-bound, which is this round's own defect repeated | DONE (in the one home) |
| 4 | obligation 15 — the ANCESTOR axis | `gates/zeroize-staging` `G-STG-v` | nothing | DONE |
| 5 | `24COST-P2` — BR-1…BR-4, the ONE HOME, nine sites | `gates/bounded-read` | nothing | DONE |
| 6 | `scripts/mutants.sh`: NO-OP may now disqualify | `gates/D0` `G0.3b` must stay green | reviewer landed the gate half at `ee0a5262` | DONE |

Items 3 and 5 are ONE fix. That is the finding of this round's planning and it is recorded here before any
code was written: **`readStagedCorpus` cannot keep its own bound.** BR-3 says *"the question has ONE
implementation"*, and if `staged_read.go` keeps an inline copy then obligation 16's `io.LimitReader` has to be
written twice — which is `24COST-P1`'s defect (a fix at one call site over a class) committed a second time in
the round that exists to close it.

---

## The class, as I enumerated it — NINE sites, not eight

`gates/bounded-read/CONTRACT.md` §1 lists eight. `grep -rn 'os.ReadFile' --include='*.go' api core services cmd`
finds a ninth and a tenth:

| # | site | in §1 | disposition |
|---|---|---|---|
| 1 | `services/knowledge/seal_db.go:560` — the sealed ciphertext | yes | bounded by the mission's **scratch**, not a constant |
| 2 | `services/inference/loadout.go:53` | yes | `artefact.ControlFileMax` |
| 3 | `services/inference/ollama_store.go:120` | yes | `artefact.ControlFileMax` |
| 4 | `core/dekblob/dekblob.go:127` | yes | `artefact.ControlFileMax` |
| 5 | `cmd/scd/main.go:274` — the operator pubkey | yes | `artefact.ControlFileMax` |
| 6 | `cmd/scd/provision.go:224` — the mission key material | yes | `artefact.ControlFileMax` |
| 7 | `cmd/scd/provision_refresh_dark.go:81` | yes | `artefact.ControlFileMax` |
| 8 | `cmd/superd/main.go:303` + `:429` — probe.json, deploy.json | yes (as one row; it is TWO reads) | `artefact.ControlFileMax` |
| **9** | **`core/capability/capability.go:110` — the status ledger** | **NO** | bounded. §1's grep missed it. Recorded as a hole. |
| 10 | `services/knowledge/seal_db.go:590` — `Seal` reads `s.workPath` | no | **NOT bounded, and MEASURED out of the class rather than reasoned out of it** (report §5): the RAM scratch REFUSES `truncate` past its own free space (`truncate(work.db, 63 MiB)` → ENOSPC on a 64 MB volume), so the apparent size can never exceed the scratch. A bound here would have to be volume CAPACITY, not `availableBytes` — which excludes the file's own blocks and would brick the seal. `H-r10-6`. |
| 11 | `services/knowledge/staged_read.go` — the staging corpus | it IS `24COST-P1` | moved INTO the one home (see above) |

## HOLES

*(the live list is in `REPORT-24COST-P2-24STAGE-P8-builder.md` §HOLES — this section is the working
scratchpad it is assembled from)*

- **H-r10-1 — FIVE recorded mutants rot (I predicted four), and TWO are a class I did not predict: a COUNT
  COLLISION.** `g-stg-r` counts `if r := recover(); r != nil {` == 1 and BR-4 makes it 2; `g-pt-k` counts
  `case openRefusedALink(err):` == 1 and obligation 15 makes it 2. Diagnosed with `sh -x`, not repaired
  (`gates/` is not mine). Exact failing line for each is in the report §6.
- **H-r10-2** — `gates/bounded-read` §1 enumerates eight sites and there are nine (`core/capability`).
- **H-r10-3** — `os.IsNotExist` does NOT unwrap `%w`; `errors.Is(err, fs.ErrNotExist)` does. `seal_db.go`'s
  reopen-vs-fresh branch turned on the first.
- **H-r10-4** — obligation 15's mechanism is an `lstat`-then-open with a window, i.e. §14's own excluded TIME
  axis. Named because the refusal reads as if it were atomic.
- **H-r10-6/7/8** — see the report: `Seal`'s working-path read is bounded BY THE VOLUME (measured, and it is
  NOT a member of the class); `ReadWhole` refuses a non-regular file, which is a behaviour change on
  `-mission-key-file`; `readBound`'s `path` parameter is only used to name the artefact.
- **H-r10-5** — `G-BR-c`'s census globs `/Volumes/sc-gbrprobe-*` and `G-BR-b` uses the SAME mission id, so the
  two gates collide when `go test` runs them in the same package without `-p 1`.

---

## OUTCOME (measured, 2026-07-30, builder HEAD `d2d04eeb`)

**All six items DONE. `just gates` 48 ok / 5 FAIL -> 52 ok / 1 FAIL**, the FAIL being `antipattern` A03 = 14
(the recorded ledger, no new item). `gates/bounded-read` 4/4 - `G-STG-t` GREEN (worst allocation 78,464,360 B
vs the reviewer's satisfiability figure of 78,454,680 B) - `G-STG-v` 2/2 - `G-GO-cite-a/b` GREEN -
`gates/verb-cite` compiles, 3/3 - `G0.3b` survives the NO-OP change. Five mutants rot, all diagnosed and none
repaired. Every new mechanism was probed RED before its green was trusted (report §8). Full detail:
`REPORT-24COST-P2-24STAGE-P8-builder.md`.
