# TODO — `24REC-P6` (HIGH, BUILDER lane): the record's writer must not launder a forgery

*Builder b46. HEAD at start `6fd045e4`. Unit: `gates/record-wiring`, gate **G-REC-d** (landed by the reviewer
at `159e5ae6` as part of the `24REC-P4`/`-P5` acceptance amendments). `TODO-24REC-P4-P5-builder.md` is the
previous round's memory and is not superseded — this file is only about `24REC-P6`.*

---

## 0. WHY THIS ROW AND NOT ANOTHER — the frontier, computed not assumed

`OPEN-FINDINGS.md` BUILDER-lane rows, in severity order, with their gate status re-checked at HEAD:

| row | sev | gate | verdict |
|---|---|---|---|
| **`24REC-P6`** | **HIGH** | **`G-REC-d` EXISTS and is RED** (`159e5ae6`) | **TAKE IT.** |
| `24REC-P7` | MED | **none** — the row's own status line routes the missing arm to the REVIEWER lane | gate-blocked, §6 |
| `24OPLOG-P1` | MED | **none** — `H-b44-5`, restated by the reviewer at `REVIEW-24REC-P4-24REC-P5-gate.md` §7 | gate-blocked, §6 |

`24REC-P6` is the only BUILDER-lane row in the tree with a live gate. It is also HIGH, it is a
tamper-evidence regression that *arrived with b45's own fix*, and its gate was authored RED against it. It is
unambiguously the frontier.

## 1. THE FINDING, RE-MEASURED BEFORE ANY DESIGN — not taken on the prover's word

`docs/03` §4 and this loop's standing rule: the report is not evidence. Measured at HEAD, `6fd045e4`:

```
$ go test -tags gate -count=1 -run 'TestGRECd' ./gates/record-wiring/
--- FAIL: TestGRECd_TheWriterMustNotLaunderAForgery (3.62s)
    …:97: the intervening /v1/ask was SERVED, so one production Append landed on a record that was
          already broken.
    …:137: G-REC-d FAILED: /v1/transparency SERVED the forged audit entry with a 200, on a FRESH BOOT
FAIL    superconductor/gates/record-wiring       4.017s
```

The served body carries all three rows: the product's first answer, **`id:"24REC-P5-FORGED-AUDIT-ENTRY"`,
`class:"unclassified"`, `prompt_version:"prompt-v1-sha256:forged"`**, and the product's second answer — the
attacker's row sitting between two genuine ones, attested, on a fresh boot. **RED for the reason the row
states, arm 2 (`SERVED`) of the three the gate permits.** Not a compile red, not a harness red.

## 2. THE MECHANISM, READ FROM THE CODE

`Store.Append` (`services/knowledge/store.go:224`), inside one transaction:

1. `lastHashTx` → `prevHash` = **whatever the table's tail happens to be**
2. `SELECT COALESCE(MAX(seq),0)+1` → `nextSeq` = **whatever the table's extent happens to be**
3. INSERT the row
4. `updateAnchorTx(ctx, tx, s, nextSeq, rowHash)` → **re-MACs the anchor over (nextSeq, newTail)**

**Every input to step 4 is read from the record the attacker just edited, and step 4 signs the result with
the mission key the attacker does not have.** The anchor is not consulted at any point. `VerifyRecord`'s
`count != anchorCount` and `tail != anchorTail` cross-checks — the *sole* custodian, since `chainRow` is an
unkeyed SHA-256 (`CONTRACT.md` §8, corrected at acceptance) — are therefore satisfied by construction on the
next boot, forever.

**The writer never asks the record whether it still satisfies the anchor it carries. That is the whole
defect, and it is one question.**

## 3. THE CLASS, NOT THE SITE (`gate-mutant-exam-laws`: *a fix at one site is a hypothesis about a CLASS*)

The class the prover names is *every product path that mutates the anchor*. Censused with the compiler, not
grep — every writer of `record_anchor` in non-gate code:

| site | what it writes | launders? |
|---|---|---|
| `updateAnchorTx` ← `Store.Append` | **re-MACs a NEW (count, tail)** | **YES — the defect** |
| `ensureKeyedGenesis` ← `InstallAnchorKey` | genesis `(0, genesis)` **only when `record_anchor` is empty AND the keyed marker is absent** | **No.** On a forged-rows-but-no-anchor store it writes `count=0`, and `VerifyRecord` then reads *"anchor attests 0 row(s) but N present"*. It fails **more** loudly, not less. |
| `carryRecord` ← `ReopenUnsealed` / `SealedStore.ReopenCorpus` | copies `(count, tail_hash, mac)` **VERBATIM** | **No.** It never recomputes a MAC, so a forged source carries its own failure into the destination. |

**So the class has exactly one member and the fix has exactly one site — but the invariant is written at the
anchor-issuing function, not at `Append`, so a future second caller inherits it.** (§4.)

## 4. THE FIX — the fork chosen, and the two rejected, with reasons

`24REC-P6` fix property 1 names three shapes and says the choice is the builder's:

| fork | verdict |
|---|---|
| **(a) verify-before-append inside the tx** (full `VerifyRecord`) | **REJECTED.** It puts an UNBOUNDED chain walk + one SHA-256 per row on **every served operation**, which is the identical cost argument b45 used to reject per-read verification (`cmd/scd/main.go:124`). Worse, it would make every `Append` depend on a `context` whose lifetime is a client's — **which is `24REC-P7`, open, MED, on this same unit.** Adopting fork (a) would close `24REC-P6` by widening `24REC-P7`. |
| **(b) a consulted attestation** (read `recordFault`) | **REJECTED.** It makes the writer's correctness depend on *when the verifier last ran*, and the row's own warning is that **the laundering completes in ONE `Append`, so any window at all suffices**. A fix whose correctness is a race is not a fix. |
| **(c) derive the new anchor from the SIGNED count, not the observed `MAX(seq)`** | **TAKEN, AND STRENGTHENED TO A REFUSAL.** See below. |

**Bare monotonicity is NOT sufficient and I am recording that before building, because it is the fix I would
have written if I had read the row quickly.** "The new count must exceed the SIGNED count" alone: signed
count 2, attacker inserts row 3, `Append` computes `nextSeq=4`, and **4 > 2 — monotonic, and laundered.** The
load-bearing half of fork (c) is the *derivation* (`newCount = signedCount + 1`), not the comparison.

**WHAT I AM BUILDING — the anchor's own agreement, established inside the tx before the row is written:**

> **`Append` must establish that the record it is extending already satisfies the anchor it carries, and must
> chain and count from THAT anchor rather than from the table. If they disagree, it REFUSES and writes
> nothing** — which is fix property 1's own words (*"must REFUSE and leave the fault intact, rather than
> commit a fresh anchor over it"*).

The agreement check is the **cheap structural subset** of `VerifyRecord` — its anchor cross-check
(`count != anchorCount`, `tail != anchorTail`) and its seq-continuity check — **without the per-row hash
walk**. One `COUNT(*)`/`MAX(seq)` over the smallest index, one tail read (`lastHashTx`, which `Append`
already does today), one anchor row. It is O(index scan), not O(rows × SHA-256), so fork (a)'s cost argument
does not transfer to it.

**AND IT MUST BE CHECK-THEN-USE ON THE SAME OBJECT, NOT THE SAME NAME** (`gate-mutant-exam-laws`). Today
`Append` reads the tail twice-over from the table. After the fix the verified anchor state is returned as ONE
value and `prevHash`, `nextSeq` and the new anchor `count` are all derived from **that value** — not from a
second query that could observe something else. Concretely `updateAnchorTx` takes the *pre-state it is
extending* instead of a bare `count`, so:

- the count it signs is `checked.count + 1` **by construction**, and
- deleting the check does not merely weaken the guard, it **removes the value the insert needs** → compile
  red, not a silent no-op.

## 5. PLAN — in order, each with its measurement

1. [x] Re-measure G-REC-d RED at HEAD, read the failure body, confirm arm 2. **§1.**
2. [x] Read the mechanism; census the anchor-writing class with the compiler. **§2, §3.**
3. [ ] `readAnchorFrom` / `keyedMarkerPresentFrom` — read the anchor and the keyed marker through the
   **transaction**, not `s.db`. (A second pool connection reading behind an open write tx is the wrong
   object; the whole point is to check the state this tx will extend.)
4. [ ] `anchorAgreementTx` → `attestedTail{count, hash}` or a refusal naming the record and the anchor.
5. [ ] `updateAnchorTx` takes `attestedTail` and derives `count` itself.
6. [ ] `Append` calls the check FIRST; `prevHash`/`nextSeq` derive from its result; the old `lastHashTx` +
   `MAX(seq)+1` reads go away.
7. [ ] **Prove the check bites before trusting its green** (standing rule): a scratch test that forges a
   competently-chained row and asserts `Append` refuses — *and* an untampered control that asserts it does
   not. My own tests, which do not count; they exist so I do not hand the reviewer a guess.
8. [ ] `go build ./...` + `go vet`, then **COMMIT** — G-REC-d clones HEAD, so an uncommitted fix is invisible
   to it. (`harness_test.go:41`, `cloneHEAD`.)
9. [ ] Re-measure **G-REC-d** (must go green) **and G-REC-c** (must STAY green — it is G-REC-d's control and
   the two differ in one axis).
10. [ ] Re-measure the whole unit 4/4, then `gates/L2.2`, `gates/L2.3`, `gates/provision-reopen` — the three
    units whose gates hold the 8 `.Append(` sites — then tree-wide.
11. [ ] `REPORT-24REC-P6-builder.md` + `## HOLES`.

## 6. HOLES

- **`H-b46-1` (24REC-P7 is BUILDER-lane and has NO GATE).** Its row routes *"the missing anti-vacuity arm at
  the swap seam"* to the reviewer. Same shape as `24REC-P4` was at b44 and `24OPLOG-P1` still is: **an
  obligation implemented against contract text rather than against a red is observed by nothing** (b43). I am
  not building it blind. **It is not merely unblocked-by-a-gate but ACTIVELY ADJACENT to this round:** fork
  (a) above would have widened it, which is why fork (c) was taken. Reviewer: the arm is *"a record that
  attests under a live context must not be recorded as faulting under a cancelled one"*, at the
  provision/ingest swap — the only site that passes a cancellable context.
- **`H-b46-2` (`24OPLOG-P1` still gate-blocked, second round running).** `H-b44-5`'s other half, upheld by
  the reviewer at `REVIEW-24REC-P4-24REC-P5-gate.md` §7 and still not landed. Fix property 1 is one line in
  `cmd/superd`; nothing observes it.
- **`H-b46-3` (should an `Append` REFUSAL publish `recordFault`?) — CONSIDERED AND DELIBERATELY NOT BUILT.**
  The writer has just *detected* a tampered record; publishing would close the running-box window for
  `/v1/transparency` and `/v1/worthalook` too, at zero extra verification cost. **Not built, three reasons:**
  (i) `CONTRACT.md` §3.1 says G-REC-d *"says nothing about what the RUNNING box serves between a forgery and
  its next attestation"* and calls gating it *"the reviewer writing the product"* — so building it is the
  builder pinning the same fork from the other side; (ii) nothing would observe it (b43); (iii) **`24REC-P7`
  is live evidence that widening what publishes `recordFault` is precisely where this family's damage
  comes from** — a false fault costs all three verbs on a box with no terminal. If the reviewer wants it, it
  needs a sentinel error so that ONLY the disagreement refusal publishes and a transient disk error never
  does. Recorded rather than landed silently.
- **`H-b46-4` (the `attestedTail` guard is a same-package convention, not a type-system guarantee).**
  `updateAnchorTx` cannot be called without an `attestedTail`, but the struct's fields are unexported *within
  `package knowledge`*, so a future caller in that package can still fabricate one with a literal. The
  compile-red property in §4 holds against **deletion** of the check, not against **replacement** of it. I
  can see no way to close that inside one package and am recording it rather than claiming more than the
  mechanism gives.
- **`H-b46-5` (`6fd045e4` — HEAD carries a mutant of a TRACKED file).** The commit
  *"temp-mutant g07-bare-go-test-bypasses-the-observer.sh"* adds three lines to `justfile`'s `tripwire`
  recipe and is the tip of `main`. It looks like a mutant harness left applied rather than reverted. **Not
  mine to revert** (`justfile` is the exam's runner, and I do not fix reviewer bugs myself) — but it is in
  every clone `cloneHEAD` makes this round, and `det2=$?` on a `[ ] && ` line makes `just tripwire`'s exit
  status depend on it. Handed back.
