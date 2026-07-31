# TODO — builder r28: `24SEC-5`, shape B (BR-9)

*HEAD at start: `a8beb059`. Gate: `G-STOREo` (`gates/STORE/gstoreo_manifest_link_resolution_test.go`),
RED at HEAD, reproduced this pass before a line was written. The design call is MADE — shape **B**, frozen
as **BR-9** in `gates/bounded-read/CONTRACT.md` §6. I do not re-open it.*

---

## 1. What is gated, and what "done" is

`REVIEW-24SEC-5-gate.md` §8.1: `24SEC-5` is the builder's. Three test functions, and **all three must be
green together** — two of them are GREEN at HEAD and are controls, so "turn the gate green" is not the job;
**turn arm 1 green without reddening the other two** is the job.

| test | at HEAD | after |
|---|---|---|
| `TestGStoreO_ASymlinkedManifestIsNotReadThroughToOutsideTheRoot` | **RED** — 8 clauses fired | GREEN |
| `TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot` | GREEN (control) | GREEN |
| `TestGStoreO_AnOperatorNamedArtefactMayStillBeASymlink` | GREEN (control) | GREEN |

**The two controls are the shape constraint, and they are measured, not rhetorical** (`REVIEW` §3 rows 4–5):
class-wide `O_NOFOLLOW` passes every defect clause and kills control 3; deleting `read.go:112-117`'s size
message passes the SIZE clause and kills control 2. Neither is available to me.

## 2. The fix, in one line

`services/inference/ollama_store.go`'s `loadManifest` stops reading through
`artefact.ReadWhole` and reads through a **new second entry point** `artefact.ReadWholeNoFollow`, which is
`OpenRegularNoFollow` + **the same bound, the same `LimitReader`, the same overshoot detector, the same
refusals**, reached through one shared unexported implementation. `ReadWhole` is unchanged in behaviour and
**keeps following links** (BR-9's *criterion carried UNWIDENED*).

### 2.1 The anchor census — done BEFORE writing, because a refactor rots mutants

`REVIEW-24COST-P7`: rot crosses unit boundaries. Every literal a recorded mutant greps for in the two files
I touch, and whether my shape preserves it:

| anchor | mutant(s) | must survive? |
|---|---|---|
| `func ReadWhole(path string, max int64) ([]byte, error) {` ×1 | `g-br-d` | **YES** — kept verbatim |
| `f, fi, err := OpenRegular(path)` | `g-br-h`, `g-br-i` | **YES** — stays `ReadWhole`'s first line |
| `if fi.Size() > max {` | `g-br-d`, `g-br-e`, `g-br-f` | **YES** — moves into the shared helper, same file, same indent |
| `body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))` | `g-br-a`, `g-br-d`, `g-br-e`, `g-br-f` | **YES** — same, one occurrence |
| `	if int64(len(body)) > fi.Size() {` ×**1**, tab-indented | `g-br-d` | **YES** — one occurrence, one tab |
| `IT GREW AFTER IT WAS SIZED` | `g-br-f` | **YES** |
| `const ControlFileMax = 1 << 20` (line-exact) | `g-br-d` | **YES** — untouched |
| `	f, _, err := artefact.OpenRegularNoFollow(path)` ×**1**, line-exact | `g-br-h`, `g-br-i`, `gstoren-*` ×3, `g-br-f` | **YES** — I add a `ReadWholeNoFollow` call, not a second `OpenRegularNoFollow` call. This is precisely why shape A cost 4 and B costs 1. |
| `	raw, err = artefact.ReadWhole(path, artefact.ControlFileMax)` | **`g-br-a`** over-application check | **NO — THE ONE CASUALTY** |

**`g-br-a` is the predicted casualty and it is the reviewer's to re-express** (`H-r27-2`, accepted in
`REVIEW` §5, debt booked in §8.1). `gates/` is not mine — I do not touch it, I report it. Predicted here
BEFORE the code, which is what `REVIEW-r19-accept` asked for; measured after.

**Predicted casualty count: exactly 1.** Anything else that rots is a surprise and goes in `## HOLES`.

## 3. Ordered work — ALL DONE, `dbbed4c6`

1. [x] **Baseline, recorded** — `G-STOREo` RED at HEAD with the verdict lines read; `just gates`;
       `just mutants` (clean tree first — a rot count over a dirty tree is not evidence).
2. [x] `core/artefact/read.go` — extract the post-open half into an unexported shared implementation;
       `ReadWhole` unchanged; add `ReadWholeNoFollow`. **Doc comment says WHO it is for and WHY it is not
       everyone**, mirroring `OpenRegularNoFollow` — that asymmetry is the whole of BR-9.
3. [x] `services/inference/ollama_store.go` — `loadManifest` points at it. One line + its comment.
4. [x] `core/artefact/open_other.go` — the `!unix` seam's comment enumerates WHICH HALF survives on a
       platform where `noFollowOpenFlag == 0`. A second no-follow caller makes that enumeration stale, and
       a stale comment that quotes the code is the `24CITE-P2` shape. Re-state it.
5. [x] Run `gates/STORE` — all three of `G-STOREo`, plus `G-STOREn`'s three arms and the other 13.
6. [x] Run `gates/bounded-read` (10), `gates/loadverify`, `gates/L1.3` — the units r27 measured.
7. [x] `go build ./...`, `go vet -tags gate ./...`, lint.
8. [x] **COMMIT** — before `just gates` and before `just mutants` (`REVIEW-24COST-P7`: a dirty tree reports
       false ROT tree-wide; `24STAGE-P9`: commit before the sweep).
9. [x] `just gates` twice, quiescent. Expect **52 ok / 1 FAIL** — `gates/antipattern` A03 = 14, the standing
       ledger, counted **entry-for-entry** and not by arithmetic.
10. [x] `just mutants` tree-wide. Expect 451 swept / 53 units / **1 rot: `g-br-a`** / 44 MISSING. Diff the
        MISSING set **BY NAME** against `a8beb059`, not by count.
11. [x] `REPORT-24SEC-5-builder.md` + `## HOLES`.

## 4. What I must NOT do

- **Not touch `gates/` in any way** — no test, no `CONTRACT.md` row, no mutant, no comment. `g-br-a`'s
  re-expression is reviewer debt already booked; repairing it myself would be gate-writing, and the change
  log is trustworthy only because a builder's pen has never touched it.
- **Not widen `noFollowOpenFlag` into `entryTypeOpenFlags`**, and not put `O_NOFOLLOW` inside `ReadWhole`
  or `OpenRegular`. Control 3 measures exactly that and it is `log.Fatalf` at boot under `KeepAlive`.
- **Not touch `read.go:112-117`'s size message.** Control 2 measures exactly that.
- **Not point the new entry point at any other `ReadWhole` caller.** Six of eleven are appliance-derived;
  exactly one was measured and handed over. `H-r27-1` is a ROW the reviewer owes the prover
  (`REVIEW` §8.3), not a class I may widen by invention — which is the very shape that produced this row.
- **Not amend `OPEN-FINDINGS.md`.** It is Dave's.

---

## HOLES

*Full arguments in `REPORT-24SEC-5-builder.md` `## HOLES`. Kept here because this file is the memory.*

- **`H-r28-2` — the tree now contains a no-follow read entry point with EXACTLY ONE caller, and that is
  readable as a census.** Before this pass the criterion had no receptacle on the read side, so nobody
  could mistake its emptiness for a finding. Now `grep -c ReadWholeNoFollow` returns 1 and the honest
  answer — *five more callers qualify and none has been measured* — lives only in a doc comment and in
  `H-r27-1`. That is the `24COST-P2` §1 shape exactly: **the document a future round greps INSTEAD of
  grepping.** Reinforces the reviewer's own routing of `H-r27-1` to the prover; does not change it.
- **`H-r28-3` — BR-3's one-home property IS mechanically observable now, and I have the measurement.**
  The reviewer recorded it as contracted-but-unobserved with the fixture called *not obvious*, because a
  source-text count is a regex over source text. It does not have to be: with ONE bound shared by two
  entry points, a single perturbation of that one line reds gates on BOTH paths. **Measured this pass** —
  `if false && fi.Size() > max` in `readWholeOpened` alone: `gates/bounded-read` **FAIL** (via `ReadWhole`,
  the loadout) *and* `gates/STORE` `TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot` **FAIL**
  (via `ReadWholeNoFollow`, the manifest). Under shape A's two copies, perturbing one reds one. Offered as
  a mutant the reviewer may want; **not built by me, because a mutant is a `gates/` file.**
- **`H-r28-1` — the `!unix` half of this fix is a no-op, and it now has a second caller.**
  `open_other.go`'s `noFollowOpenFlag = 0`, so `ReadWholeNoFollow` and `ReadWhole` are the SAME FUNCTION
  on a non-unix platform: the manifest read follows the link and every clause of `G-STOREo` arm 1 is
  defeated there. It costs nothing today for the reason that file already records (no mission can be
  provisioned on that platform, and Ollama does not run on it), and I re-state the enumeration rather
  than leave it naming only `verifyBlob`. **It is not fixable at this layer** — it is the same standing
  limit as `24SEC-3`'s, one derivation over, and `H-r27-5` is the round that owns it. Recorded, not closed.
