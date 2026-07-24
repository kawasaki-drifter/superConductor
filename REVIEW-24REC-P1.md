# REVIEW — 24REC-P1 (record append-only: proxy → effect, the non-foreclosing half)

HEAD at start: `aa491ac` (the PROVE commit). No `*.go` diff outside `gates/` since the last reviewer word
(`cf713b8`) — frontier is DRY; this pass is a live REVIEWER-lane OPEN finding, not a unit acceptance.

## The finding (prover-appended `cf713b8`, `AUDIT-…-PROVER.md` P-1)

`G2.2a_RecordIsAppendOnly` is a **regex over `services/knowledge` source text** — it forbids a Go
`Update`/`Delete`/`Set` method existing. That is a PROXY. The real append-only enforcement is two SQLite
triggers, `record_no_update` / `record_no_delete` (`store.go:100-105`), that `RAISE(ABORT)`. **Nothing
observed their EFFECT.** The prover measured that DML (`UPDATE`/`DELETE`) is refused by the triggers, but that
DDL (`DROP TRIGGER … ; DELETE`, `DROP TABLE`) destroys the trail silently — so `store.go:99`'s claim *"even
raw SQL against the file is refused"* is false at the DDL level. The record-append-only **tripwire** runs
`G2.2a` every round — i.e. the round-every-round guard was watching a proxy.

The finding's fix is an **operator fork** (`property, operator picks`): (a) tamper-EVIDENCE — seq-continuity +
chained per-row hash checked on read, making a DROP *detectable*; or (b) correct the claim — append-only holds
vs the Store API + DML, at-rest integrity is the L2.3 seal's job (unbuilt). Status: `OPEN · REVIEWER+OPERATOR`,
**Dave adjudicates Status.**

## What I did — and, as important, what I did NOT do

**I gated only the intersection of the two arms** — the DML-refusal property **both (a) and (b) affirm** —
and left the fork itself untouched.

- Added `gates/L2.2/g22g_raw_dml_test.go` — `G2.2g_RecordRefusesRawDML`. It opens a real `Store`, `Append`s one
  valid envelope, then opens a **raw second `modernc.org/sqlite` connection** to the same file (the "attacker
  with file write" the finding models, holding no reference to the Store's handle) and asserts: a `SELECT`
  succeeds (anti-vacuous: the connection genuinely reaches a present row, so a per-row `BEFORE` trigger will
  fire), and raw `UPDATE`/`DELETE` are **refused**, with the row unchanged afterward.
- Added mutant `gates/L2.2/mutants/g22g-drop-triggers.sh` (+ `.gate`) — neutralises both `BEFORE` triggers in
  the schema (mutates CODE, not a comment). This is a real, shippable regression: no Go method is added, so
  `G2.2a` cannot see it.
- Wired `G2.2g` into `just tripwire` as `record-append-only (EFFECT)` alongside the surviving `(surface)`
  `G2.2a`, so the round-every-round tripwire now observes the effect, not only the proxy. Updated the target's
  teeth-list comment.
- Recorded the frozen-unit gate addition in `gates/L2.2/CONTRACT.md` change log (`docs/06` §3).

**I did NOT author a seq-continuity / chained-hash gate.** That is arm (a) of the fork; a RED driver gate for
it would *compel* the builder to implement (a) and thereby foreclose (b) — the `HELD`/`docs/04` #15 shape the
protocol forbids the reviewer from resolving. `G2.2g` adds no seq mechanism and asserts nothing about
DROP-detectability, so it is safe to freeze before Dave decides: it is true under either answer.

### The certification (verbatim)

The load-bearing proof — under the mutant, the proxy is blind and the effect gate reds:

```
sh gates/L2.2/mutants/g22g-drop-triggers.sh   → APPLIED
go test -run TestG22a_RecordIsAppendOnly  ./gates/L2.2/  → ok      (GREEN — regex is blind to trigger removal)
go test -run TestG22g_RecordRefusesRawDML ./gates/L2.2/  → FAIL    (RED — "raw UPDATE against the record SUCCEEDED")
git checkout -- services/knowledge/store.go   → REVERTED (2 triggers restored)
```

Full unit pass — `sh scripts/mutants.sh --apply-all gates/L2.2`:

```
  g22a-add-delete-method.sh: RED
  g22b-add-corpus-write.sh: RED
  g22c-add-queryall.sh: RED
  g22c-cap-bypass.sh: RED
  g22c-limit-unbounded.sh: RED
  g22c-topk-unbounded.sh: RED
  g22d-skip-validate.sh: RED
  g22f-second-file.sh: RED
  g22g-drop-triggers.sh: RED
MUTANT PASS: every recorded mutant made its gate RED.
```

`just tripwire` → deterministic subset GREEN with the effect gate wired in; tree clean afterward.

## What remains OPEN on 24REC-P1 (do not read this as resolved)

The **DDL hole itself is not closed.** `DROP TRIGGER`/`DROP TABLE` still destroys the trail silently, and
`Open`'s `CREATE TABLE IF NOT EXISTS` recreates an empty record so a wiped trail and a cold appliance look
alike. That is the operator fork (a vs b), tied to L2.3-seal sequencing, and it is Dave's to adjudicate. This
pass strengthened the tamper-**prevention** teeth (triggers-present, observed by effect) and made the tripwire
watch the effect; it did **not** provide tamper-**evidence** or fix the false at-rest claim. 24REC-P1 stays
`OPEN`.

## The prover was right, plainly

P-1 is a correct, mechanically-reproduced finding: the append-only tripwire's teeth were a source-text proxy,
gate and mutant sharing the blind spot (`docs/06` §0). Converting the DML half to an effect observation is a
direct, non-foreclosing response to exactly that critique. (P-2 / `24L24-F4` — the `docs/02` L2.4 ledger↔
frozen-doc mismatch — is also correct and is an OPERATOR-lane question; not reviewer work.)

## Other REVIEWER-lane rows this pass (no action, with reason)

- **24TRIP-P1** — `OPEN · REVIEWER`, but the work is **done**: `just tripwire` exists as the standing subset
  (3 deterministic + 3 unreachable-per-round), both halves proven at `cf713b8`. This pass only *extended* that
  subset with `G2.2g`. Awaits Dave's Status flip; no further reviewer work.
- **24L24-F3** — `OPEN · REVIEWER`, but **unauthorable and correctly declined last round** (`cf713b8`). Its
  premise (locator + ingest-id are mandatory fields in `docs/02` L2.4, "added 2026-07-24") is false at the
  frozen file: `git log --since=2026-07-23 -- docs/02` is empty; `grep -rniE "locator|ingest identity|run-id"
  docs/` has no hits — the fields live only in the scratch `PROPOSAL`. **`24L24-F4` (prover, OPERATOR-lane)
  confirms this exact mismatch and routes it to Dave.** Authoring the gate now would forge a driver over an
  unamended immutable deliverable (the `23META-M1` violation one unit later). Needs the `docs/02` amendment
  first — an operator act. Not authored.

## My own errors / risks named

- I edited `justfile` (loop harness, reviewer-authored under 24TRIP-P1) and a *frozen* unit's gate set. The
  justification is a live prover finding + a recorded CONTRACT change-log entry; I weakened nothing and added
  no product code. If the standing-subset ownership is meant to be immutable-once-set, flag it — but leaving
  the tripwire watching a proxy the prover just named would be the worse error.
- `G2.2g` opens a second `*sql.DB` on a WAL file while the `Store` holds its own handle. Verified empirically
  (green on real code, red under mutation, tree clean) rather than reasoned — modernc concurrent-reader
  visibility is a real hazard I did not assume away.
