# TODO — TRACKB-SEAL Session 2 (builder)

**HEAD at start:** `fea9ceaf` · tree clean · branch `main`.

**What directs this session.** `REVIEW-r58-widen-scan-destination-perimeter-accept-trackb-seal-s1-gates.md`
leaves exactly two things standing for the builder, and both are named in it:

1. **THE HARD STOP WITH A NAMED REMEDIATION** (`docs/03` §5, REVIEW §2.3 / `CONTRACT.md` §8.5):
   `gates/scan-destination` `G-CELL-b` is **RED at HEAD** on `Store.Query` (`store.go:439`), which scans the
   stored column `record.seq` into a `*int64`. Remediation, stated by the reviewer: *route it through
   `intCell`, exactly as its two siblings are* (`85ccaf3b` did `walkChainFrom` and `carryRecord`).
2. **`24SPILL-P8`'s remaining fix-property** (REVIEW §6 "For whoever picks this up", item 1): the frozen class
   rule in `intCell`'s doc comment still states the **believed** safe side — *"a `string` or a
   `sql.Scanner`"* — and r58 **MEASURED that false**: `sql.NullInt64`, `sql.NullInt32`, `sql.NullBool` and
   `sql.NullFloat64` all implement `sql.Scanner` and all compose the cell verbatim. *"I did not edit the
   product comment — that is the builder's."*

`gates/` is not mine. Nothing under `gates/` is touched this session.

---

**SESSION CLOSED at `48641612`. Everything below is DONE; the findings are in `REPORT-TRACKB-SEAL-S2.md`.**

## PRIORITY 1 — `Store.Query`'s `seq` through `intCell` (unblocks the gate; everything else is behind it)

- [x] **P1a. MEASURE THE DELIVERY BEFORE FIXING IT.** `CONTRACT.md` §8.5 and `G-CELL-b`'s own failure text
      both state: *"`cmd/scd/worthalook.go:36` is the **only** production caller of `Store.Query`, and it
      DROPS the error"*. `grep` finds a **second**: `cmd/scd/main.go:719` (`handleTransparency`), which does
      `http.Error(w, err.Error(), 500)`. **Probe it, do not argue it** — drive the handler with a `Query`
      that fails and read the response body.
- [x] **P1b. MEASURE THE OTHER BOUND.** `record.seq` is `INTEGER PRIMARY KEY AUTOINCREMENT` (store.go:166) —
      a rowid alias. Whether a non-integer cell can be stored there at all is the *real* severity bound, and
      it is the bound `85ccaf3b` deliberately refused to rely on. Measure SQLite's answer.
- [x] **P1c. THE FIX.** `store.go:435-441`: `var seq int64` → `var seq intCell`, with the comment stating the
      class rule's reason, matching the two siblings. `%d` downstream still works (`intCell` is an `int`).
- [x] **P1d.** `go test -tags gate ./gates/scan-destination/` — all four arms.
- [x] **P1e.** Commit.

## PRIORITY 2 — correct the frozen class rule to the MEASURED safe side (`24SPILL-P8`)

Sites carrying the false rule (product only; `gates/` is the reviewer's):

- [x] **P2a.** `services/knowledge/store.go:624-647` — `intCell`'s `═══ THE CLASS RULE ═══` block. Two
      corrections: (i) the perimeter is **every stored cell**, not "the corpus read path" (the record path is
      in it since `85ccaf3b`); (ii) **belonging to `sql.Scanner` clears nothing** — the safe side is a
      MEASUREMENT keyed by the type's spelling, re-run every exam by `G-CELL-b`.
- [x] **P2b.** `services/knowledge/store.go:598-599` — `Unwrap`'s *"the cause is safe because every
      destination on this path is a string or a sql.Scanner"*. Same false reason, third revision of the same
      comment.
- [x] **P2c.** `services/knowledge/store.go:511` — `Retrieve`'s *"not a string and not a sql.Scanner"*.
- [x] **P2d.** `services/knowledge/record_chain.go:582` — same wording, `walkChainFrom`.
- [x] **P2e.** `services/knowledge/record_cell_test.go:11` — my own test file's header states the old rule.
- [x] **P2f.** Re-run `gates/scan-destination` + the knowledge family; commit.

## PRIORITY 3 — the exam still holds around the change

- [x] **P3a.** `go build ./...`, `go test ./services/knowledge/ ./cmd/scd/`.
- [x] **P3b.** `gates/knowledge-spill`, `gates/STORE`, `gates/rest-plaintext`, `gates/L2.2`, `gates/L2.3`,
      `gates/durable-channel` — anything that drives the record or corpus read paths.
- [x] **P3c.** `sh scripts/mutants.sh --apply-all gates/scan-destination` (3 recorded) and
      `--verify-applies` — **committed tree only** (`operational-gotchas`: a dirty tree reports false
      SELF-MUTATION / ROT).
- [x] **P3d.** `REPORT-TRACKB-SEAL-S2.md`.

---

## HOLES

*(filled as they are found; this is the section the reviewer cannot get any other way)*

- **H-S2-1 — `CONTRACT.md` §8.5's delivery probe is short by one caller, and the missing one does NOT drop
  the error.** Recorded above as P1a. The contract's severity bound (*"nothing composed here reaches a
  channel today"*) rests on a census of callers that `grep '\.Query('` falsifies in one line:
  `cmd/scd/main.go:719` writes `err.Error()` into an HTTP response body. **⭐ A DELIVERY PROBE IS A CENSUS,
  AND A CENSUS OF ONE IS THE ONE SHAPE THIS UNIT EXISTS TO CATCH.** Whether that changes the severity is a
  second question (P1b: the schema may bound it independently) — but the *stated reason* is wrong, and it is
  the reason a future reader will grep. **Mine to report, the reviewer's to land in `CONTRACT.md`.**
  **RESOLVED AS MEASURED, BOTH HALVES.** P1a: `handleTransparency` → HTTP 500 body
  `"knowledge: query: sql: database is closed"`, the composed text verbatim. P1b: `INSERT` of a
  corpus-shaped string into `record.seq` → `datatype mismatch (20)`, nothing stored. **The verdict "rule
  finding, not live spill" survives; the recorded REASON for it does not.** Both facts are now in the
  product comment at the fix site.

- **H-S2-2 — eight rotted mutants at HEAD, none of them this session's.** Measured differentially against
  the parent in a clean `/tmp` clone: identical sets, so zero new rot. The debt was declared ZERO at r57 and
  is 8 at `fea9ceaf`; no round records them. `H-r46-1`'s next instance. Census in the REPORT.
- **H-S2-3 — both exported store reads have their error text wired into HTTP response bodies**
  (`main.go:708` `Retrieve`, `:721` `Query`), not only into `runDir/target.log` as the contract frames it.
  An argument for `G-CELL-c` being the unit's load-bearing arm.
- **H-S2-4 — `any` is on the measured-clean side because it never fails, not because it withholds.** True
  of the error text, but a reason that does not generalise; `G-CELL-c` covers it by effect. Gate untouched.
- **H-S2-5 — a false-green shape I walked into: zsh does not word-split `$pkgs`,** so
  `go test -tags gate $pkgs` tested nothing and printed something that reads like one build failure plus a
  package list. No `ok <pkg> <seconds>` line was the only tell.
