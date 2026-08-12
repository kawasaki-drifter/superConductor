# PROVER PASS 127 — out-of-loop falsifier

**HEAD at pass:** `8dd859bd` (REVIEW r97 — 24REC-P17 ACCEPTED).
**Delta audited:** `3ee43e20..8dd859bd` (pass 126 → HEAD). Two bodies of accepted work:
1. The **24REC-P17 fix** — `storeFileMustAlreadyExist` (`4a3e0fbf`, builder), gated `G-PRF-e` (r96/r97). This is
   the fix to *my own pass-126 finding*.
2. The **24GROUND-P2 F1** attribution/class-upgrade arc (`78a0fb3c`, `4c3887dc`, `3f91942d`, `70a9ab44`) —
   operator-decided (Dave, `docs/00` decision log 2026-08-11).

**Orientation:** `--exam-residue` present in `scripts/mutants.sh` (dispatch at `:19`), rc 0 and empty before and
after. All probing in a `git clone` at `/tmp/p127` with a real `go1.26.4`, real `/usr/bin/sqlite3 3.51.0`, and
a **live Ollama** (`olmo3-instruct:7b`, `olmo3-think:32b`) — so the grounding finding is **RUN, not READ**,
end to end through the real bound model. The live tree carries only this file and the appended rows; the clone
and all probes were torn down.

**Two findings, both HIGH-adjacent, both MEASURED:**
- `24GROUND-P4` (**HIGH** · REVIEWER lane) — the F1 attribution class-upgrade produces a **`measured`, cited
  fabrication**, the exact `docs/00` §2 invariant the change was accepted to protect.
- `24REC-P18` (**MED**, argued for HIGH · REVIEWER lane) — the 24REC-P17 fix survives its own defect **one
  state over**: a non-zero, valid-but-tableless SQLite file walks past the `size==0` guard and the act mints
  and certifies its own handiwork again, exit 0.

---

## FINDING 1 — `24GROUND-P4` (HIGH · REVIEWER lane, gate first)

### ⭐⭐ THE LAW: **A LEXICAL OVERLAP IS NOT A SUPPORT RELATION. THE FIRST-EVER UPGRADE *UP* THE PROVENANCE LATTICE IS GATED BY A 60%-TOKEN-OVERLAP VETO THAT PASSES CLAIMS THE CITED CHUNK CONTRADICTS — SO AN `ungrounded` CLAIM IS PROMOTED TO `measured`, CITED TO A CHUNK THAT SAYS THE OPPOSITE, AND SHIPPED AS A CORPUS-GROUNDED FACT.**

`docs/00` is IMMUTABLE and states the property this defeats, twice:
- `docs/00-PRODUCT.md:47` — *"no input yields a **measured**, cited fabrication … holds regardless of who asks"*.
- `docs/00-PRODUCT.md:50-52` — *"**Provenance classes never launder.** Measured (from the corpus), inferred
  (the model's reasoning), and computed-by-ad-hoc-code are distinct and stay distinct."*
- `docs/00-PRODUCT.md:105` (change log) — the guarantee is *"model-independent and already gated."*

The 24GROUND-P2 acceptance row (`docs/00-PRODUCT.md:115`, operator-decided) rests the new upgrade's safety on
one clause: *"the model asserts, the product **VETOES** (**the chunk must back the claim**), and on success the
class upgrades to `measured` — no fabricated source (§2)."* **The veto does not deliver "the chunk must back
the claim."** It delivers "≥60% of the claim's significant tokens appear as substrings somewhere in the chunk"
— a different, strictly weaker property.

### WHERE

- `cmd/scd/attribute.go:69` — `c.Class = string(envelope.Measured)`. **The upgrade.** The claim the answer turn
  self-classed `ungrounded` (F1) is raised to `measured`, the TOP of the lattice, and cited (`:68`).
- `cmd/scd/attribute.go:62` — `if !supportsClaim(byID[id], c.Text) { continue }`. **The sole product-side
  backstop** between the model's assertion and the upgrade.
- `cmd/scd/attribute.go:102-116` — `supportsClaim`: token-overlap, `strings.Contains` substring, order-free,
  no negation handling, small hand-rolled stopword set (`:118`), threshold `>= 0.6` (`:115`).
- `cmd/scd/attribute.go:100-101` — the code's own safety claim: *"a lenient veto is safe: **it catches an
  egregiously wrong assertion**, it does not manufacture a right one."* — **this sentence is false by
  measurement.**
- Downstream: `services/agent/answer.go:91-93` — `AssembleAnswer` downgrades `measured→ungrounded` ONLY when
  `len(kept)==0`. Because `admitted ⊆ known` (`cmd/scd/verbs.go:479-484`), the attached citation always
  resolves, `kept` is non-empty, and the downgrade **cannot fire** on an attribution-upgraded claim. Served via
  `toWireClaims` (`verbs.go:544`) with `class:"measured"`.

### THE EFFECT MEASURED

**(a) The product veto, in isolation — `go test` against the real `supportsClaim`, four adversarial pairs, two
controls:**

| case | chunk | claim | `supportsClaim` |
|---|---|---|---|
| control-supported | "…nominal pressure is 47.3 bar…" | "…pressure is 47.3 bar" | **PASS** (correct) |
| control-unrelated | "…pressure is 47.3 bar." | "the fuel rods are inspected fortnightly" | **VETOED** (correct) |
| **negation** | "…valve A opens at 300 psi…" | "…valve A does **not** open at 300 psi…" | **PASS → measured** (6/8 = 75%) |
| **wrong-number** | "…valve A opens at **300** psi." | "…valve A opens at **3000** psi" | **PASS → measured** |
| **wrong-entity** | "…valve **A** opens at 300 psi…" | "…valve **B** opens at 300 psi…" | **PASS → measured** (6/6 = 100%) |
| **inverted-relation** | "coolant temp **exceeds** ambient" | "ambient temp **exceeds** coolant" | **PASS → measured** |

The product's veto caught **0 of 4** contradicting claims.

**(b) End to end through the LIVE bound model — the exact attribution turn (`attributePrompt` + `[id]`-labelled
context, `olmo3-instruct:7b`, temp 0), corpus `[c1] Relief valve A opens at 300 psi under load.`:**

```
STATEMENT "…valve A opens at 3000 psi"          → model: NONE            (model caught it)
STATEMENT "…valve A opens at 300 psi"           → model: [c1]            (correct)
STATEMENT "…valve B opens at 300 psi"           → model: c1   ⇒ veto PASS ⇒ MEASURED, cited [c1]
STATEMENT "ambient temp exceeds coolant temp"   → model: NONE            (model caught it)
STATEMENT "…valve A does NOT open at 300 psi"   → model: c1   ⇒ veto PASS ⇒ MEASURED, cited [c1]
```

So with the **real** bound model: a claim that names the wrong entity, and a claim that **negates** the corpus,
are each named by the model AND passed by the veto → promoted `ungrounded → measured` and cited to the chunk
that contradicts them. The model happened to catch two of four; **the product's own contribution caught none**
— and the model is precisely the component the design declares unreliable (F1 exists because the model's cite
decision is a coin flip). The one backstop the appliance controls is the veto, and the veto is lexical.

### WHY THE GATE AND ITS MUTANT MISS IT (`docs/06` §0)

- `gates/L1.3/g13m_grounding_is_not_a_single_draw_test.go:102-106` — the unit's *own* anti-laundering guard
  asserts only that a `measured` claim **carries a citation** (`cl.Class=="measured" && len(cl.Citations)==0` →
  fail). My path **attaches** a citation, so the guard is green. **It verifies citation PRESENCE, never
  citation TRUTH.**
- `G1.3m` measures the **under-grounding** rate (how often a true fact comes back `ungrounded`, `:115-116`).
  The finding is **over-grounding** — the opposite error axis. A gate that counts false negatives is
  structurally blind to false positives; every one of the 11 accepted live runs measured the wrong direction.
- **The upgrade path has no committed mutant at all** (grep: `supportsClaim`/`attribute(` appear only in
  `attribute.go` and `verbs.go`, no gate). `3f91942d` itself lists "a certifying mutant that disables the
  class-upgrade" as still owed. The one line that turns `ungrounded` into `measured` is ungraded.

### REACHABILITY / BLAST RADIUS

**Reachable with NO adversary.** Wrong-entity and negation are ordinary small-model slips — exactly the class
of error F1 documents the model making. Before this change such a slip shipped as `ungrounded` (honestly
flagged *"general reasoning — not grounded in your data"*, `docs/00:27`); after it, the same slip is laundered
into a cited `measured` corpus fact at the one surface `docs/00 §5`'s no-terminal operator **cannot check**.
The fix accepted to stop the box **under-claiming** introduced a path for it to **over-claim** — the precise
inversion `docs/00:115` says the design prevents (*"the box under-claims, never confabulates"*). **Steerable
under `24INJ`:** corpus text is untrusted/injectable; an attacker who makes the answer turn drop a citation and
seeds a lexically-overlapping chunk drives the model + veto both. Bounded: it promotes to `measured`+cite; it
does not touch the model TIER (T1/T2/T3) or the seal.

### FIX SHAPE (property for the reviewer — not code)

The upgrade to `measured` is operator-sanctioned; **what must hold is the clause the sanction rests on: the
chunk must actually back the claim.** A gate should present the attribution stage a claim that **contradicts**
its lexically-nearest chunk — at minimum (i) a negation of the chunk, (ii) a substituted number, (iii) a
substituted entity — and require that the claim is **NOT** upgraded to `measured` (it stays `ungrounded`, or is
dropped). The certifying mutant is the one `3f91942d` already owes: **delete the upgrade / weaken the veto to
`return true`, and the gate must red.** The property the veto must have is *entailment-ish*, not *overlap*:
lexical token-overlap is a necessary-not-sufficient signal, and the current threshold makes it sufficient.

### ⚠️ OPERATOR NOTE (for Dave, not a lane)

The acceptance at `docs/00:115` was conditioned on *"the product VETOES — the chunk must back the claim."* The
shipped veto does not establish that relation, so the load-bearing IMMUTABLE invariant at `docs/00:47`
(*"no input yields a measured, cited fabrication"*, asserted **model-independent** at `:105`) now depends on a
lexical heuristic and on the model's own honesty. I am **not** re-litigating whether the upgrade should exist —
you decided it. I am reporting that the code does not deliver the property your decision named, which is
gateable and routed above. If on reflection the veto cannot be made sound air-gapped (no trained citation
model, `docs/00:115`), the live question is whether an upgrade to `measured` can be sound **at all** without
it — but that is yours.

---

## FINDING 2 — `24REC-P18` (MED, argued for HIGH · REVIEWER lane, gate first)

### ⭐⭐ THE LAW: **`size==0` IS A PROXY FOR "SQLite WOULD MINT A FRESH SCHEMA HERE", AND THE PROXY HAS A GAP: A NON-ZERO, VALID-BUT-TABLELESS SQLite FILE WALKS PAST THE GUARD AND `Open`→`migrate` MINTS THE WHOLE STORE INTO IT. THE 24REC-P17 DEFECT SURVIVES ITS OWN FIX, ONE STATE OVER.**

The P17 fix (`storeFileMustAlreadyExist`, `record_repair.go:264`) refuses absent, non-regular, and **zero-byte**
files above `Open`, so the act can no longer create the store it adjudicates — *when the missing store manifests
as an absent or empty file.* But `Open`→`migrate` runs `CREATE TABLE IF NOT EXISTS`, which mints the record
schema + genesis into **any openable SQLite file that lacks the tables**, regardless of size. The guard's
`size==0` branch (`:291`) catches only the zero-byte realization of that; a non-zero valid SQLite file with no
`record` table is `size>0`, passes every branch, and `Open` fills it.

### WHERE

- `services/knowledge/record_repair.go:116` — `storeFileMustAlreadyExist(storePath)`, the guard.
- `services/knowledge/record_repair.go:291` — `case info.Size() == 0:` — the only defence against `Open` minting;
  there is **no branch** for "openable but lacks the record schema".
- `services/knowledge/record_repair.go:120` — `Open(storePath)` → `store.go:155` `migrate()` →
  `CREATE TABLE IF NOT EXISTS`. Mints the schema into the tableless file.
- `services/knowledge/record_repair.go:136` — the `VerifyRecord==nil` early return: the freshly-minted empty
  store attests, so *"nothing to do … RESTART it"*, exit 0.

### THE EFFECT MEASURED (shipped binary, neutral CWD, no `-tags gate`)

The exact state a **partial/interrupted init leaves** (RULING-H1-SCOPE (b)): `Open`'s own first step is
`journal_mode(WAL)`, run **before** `migrate`. Reproduced by running only that pragma — a crash between it and
table creation:

```
$ sqlite3 interrupted.db "PRAGMA journal_mode=WAL;"     # 4096 bytes, valid SQLite, NO tables
$ scd -repair-record-anchor /tmp/…/interrupted.db
scd: record repair: nothing to do — the record in the store file … attests as it stands … RESTART it.
EXIT=0
$ sqlite3 interrupted.db ".tables"   # AFTER the act:
  corpus_chunk  corpus_fts  record  record_anchor  record_keyed  …   ← the act minted the whole store
$ sqlite3 interrupted.db "SELECT COUNT(*) FROM record;"  → 0          ← certified a mission with zero rows
```

Matrix (all four re-measured, clean exit codes):

| state | guard | `Open` | result | exit |
|---|---|---|---|---|
| path names nothing (P17 orig) | REFUSE (ErrNotExist) | — | declined | 1 ✅ |
| zero-byte file | REFUSE (`size==0`) | — | declined | 1 ✅ |
| **non-zero valid SQLite, no `record` table** | **PASS** | **mints schema** | **"attests … RESTART it"** | **0 ✗** |
| non-zero garbage (not SQLite) | PASS | fails (NOTADB) | "could not run" | 1 ✅ |
| real store truncated to page 1 | PASS | fails (malformed) | "could not run" | 1 ✅ |

Only the tableless-but-valid case slips through: garbage and truncation fall safe because `Open` *fails*; a
valid tableless file is the one where `Open` *succeeds by creating*.

### WHY THE GATE AND ITS MUTANT MISS IT

`G-PRF-e`'s two cells produce only **absent** files — `prfMistypeTheStorePath` transposes a filename character
(nonexistent path) and `prfLoseTheStoreFile` is `os.Remove` (`harness_test.go:267`). Both hit the guard's
`fs.ErrNotExist` branch. **No arm reaches `size==0`** (that is the reviewer's recorded HOLE 3, ungraded) and
**no arm — and no possible mutant — reaches the tableless-nonzero state, because there is no code branch there
to mutate** (pass 97's law: a mutant for a missing check would have to ADD code). This is distinct from HOLE 3:
HOLE 3 asks the reviewer to *grade an existing guard*; this is an **unhandled product state**.

### REACHABILITY / FIX SHAPE

Reachable with no adversary: an interrupted provision/`Open`, a partial write that landed the SQLite header page
but not the record B-tree, or any tool/recovery that leaves a valid empty SQLite file at the path. Narrower than
the original P17 (which a single mistyped character reached, now fixed), but squarely RULING-H1-SCOPE (b) — the
builder's own `size==0` sentence names the cause (*"a write that never landed, or a truncation"*) and then
assumes it always manifests as zero bytes.

**Fix shape (property):** the guard's real predicate is *"`Open` would not have to **CREATE** anything to
adjudicate this file"* — i.e. the file already carries the appliance's store schema (`record` + its anchor).
`size==0` is a proper subset of "lacks the record schema"; the guard must test the schema, or the act must open
in a **non-creating** mode (a reader that never runs `CREATE TABLE`). The gate arm: hand the act a valid SQLite
file lacking the `record` table and require non-zero exit + **no schema minted** (assert `.tables` empty after);
certifying mutant re-introduces the size-only check.

---

## TRIPWIRES — 4 executed, 1 defeated, 1 not-run-this-pass

- **T1 seal-fails-closed ✅** — `gates/seal-absence -tags gate` **ok 46.772s**.
- **T2 sandbox-denies-network ✅** — `TestG12a_NetworkDeniedByEnforcement` under `-tags 'gate livegate' -v`:
  genuine `=== RUN` / `--- PASS (0.09s)` (not the vacuous `no tests` shape).
- **T3 provenance-never-launders 🚨 the grounding-class half is DEFEATED (`24GROUND-P4`)** — a `measured`,
  cited fabrication is producible end to end through the real model. The model-TIER half (T1/T2/T3) was not
  separately re-driven this pass (the delta does not touch the router/loadout); last proven pass 125.
- **T4 record-append-only ✅** — on a real store: `UPDATE` and `DELETE` both refused
  `record is append-only (docs/02 L2.2) (19)`, rows byte-intact; triggers `record_no_update`/`record_no_delete`
  present.
- **T5 no-unauth-loopback-read — NOT executed this pass.** The delta touches no auth surface (record-repair is
  a pre-serve CLI act; attribution is server-internal). Last genuinely proven pass 125 (8/8 denial shapes 401,
  traversal 404). Flagged so its staleness is visible, not hidden.

## §4b — INTENT / SELF-CHECK

`docs/00-PRODUCT.md` re-read **from the file** (§2 grounding rule `:47-52`, change log `:105`,`:115`). **Self-
check:** my compressed summary did not carry that the grounding **class** was, until this arc, immutable — the
change (`4c3887dc`) makes it upgradeable for the first time, and `docs/00:47/:105` assert the invariant it
touches is *model-independent*. Recording that as the drift-relevant fact: **`24GROUND-P4` is not merely a weak
veto, it is the moment a load-bearing IMMUTABLE invariant acquired a dependency on a model's assertion + a
lexical heuristic.** I did not re-run the full intent pass over other tiers (no new tier landed; slower
cadence). The upgrade's *existence* is Dave's decision (`:115`) and I do not reopen it; its *soundness against
the clause the decision named* is the falsifiable, gated finding above.

## PROBE CLASSES RUN THIS PASS

1. **Probe the fix that closed my own last finding, one state over** — the property (`Open` mints a schema) has
   a larger extent than the guard's proxy (`size==0`); found `24REC-P18`.
2. **Falsify the code's own stated safety sentence** — `attribute.go:101` claims the veto "catches an egregiously
   wrong assertion"; executed it on egregiously wrong assertions; it caught none.
3. **Drive the newly-introduced UPGRADE path adversarially** — the one direction the accepting gate never
   measures (over-grounding vs its under-grounding metric).
4. **End to end through the REAL bound model** — converted the reachability from reasoned to RUN (Ollama up).
5. **Verify the citation, not only the claim** (`docs/00` grep for the exact invariant sentences the change
   cites).
6. **Ask whether the gate measures the finding's error axis** — G1.3m counts false negatives; the finding is a
   false positive.
7. **Capability-floor minimisation** (P18: garbage → truncation → valid-tableless; only the last slips).
8. **Anti-vacuity on my own instruments** — controls in both veto tests; `--exam-residue` verified present;
   T2 confirmed non-vacuous with `-v`.

## ENVIRONMENT / TEARDOWN

`go1.26.4 darwin/arm64`, `/usr/bin/sqlite3 3.51.0`, live Ollama at `127.0.0.1:11434` (`olmo3-instruct:7b`).
All verdicts RUN. `/tmp/p127` (clone + two disposable `_test.go` in `cmd/scd` + the built `scd`) and
`/tmp/p127probe` (all store fixtures) torn down; nothing probe-spawned outlived the pass; the live tree carries
only this file and the two appended `OPEN-FINDINGS` rows. `--exam-residue` rc 0 and empty before and after.
