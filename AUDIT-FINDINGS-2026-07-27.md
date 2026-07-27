# AUDIT FINDINGS — 2026-07-27 (out-of-loop)

**Auditor:** out-of-loop scheduled pass (docs/06). **HEAD audited:** `1b56837`.
**Last audited:** `589a8e7` (2026-07-25, PROVER pass 12).
**Toolchain:** Go/`just`/Ollama UNAVAILABLE in this environment (go.dev fetch blocked). Verdicts are
**READ, not RUN** — but F1 and F2 below are plain source-logic traces (an early-return and an integer
comparison, both visible at named line numbers), for which READ is sufficient and I state exactly why.

## Scope — progress gate PASSED

A large batch of newly-accepted work landed since `589a8e7` (~30 commits). Governance-spine and LIVE
units accepted in the window: **L2.3 seal** (built + proven end-to-end on M5, `6e166f7`→`8913631`),
**24REC-P1** (record tamper-evidence, `a4f6352`), **24INJ-P1/P2** (injection defence wired + Spotlight
redesign, `dd51225`), **24RET-P1** (query-aware retrieval, `837432a`), **24L24-F3/F3B/F3C** and
**24L24-P1** (L2.4 locator/dedup), **23STORE-F3** (blob-content verify), **24TRIP-P1** (tripwires),
**24S6-EVAL** (eval harness), **24LOAD-P1**, and **24WIRE-P1** recorded at HEAD (seal not wired into
`scd main`). Per docs/06 §1 the highest-priority targets are the LIVE crypto units (L2.3) and the
governance-spine units (injection, record). I audited those first and adversarially.

Verified SOUND (no finding): **24INJ-P1/P2**. `Spotlight` genuinely no longer base64-encodes — it now
emits readable plaintext fenced by a fresh 128-bit random token (`injection.go:91-97`), and the served
path Screens-then-Spotlights each chunk (`verbs.go:287-292`, `guard.Screen` drops `Tainted`, survivors
framed). The prior pass-10 grounding-corruption hole is closed. (One stale comment noted as F3.)

---

## F1 — HIGH — `services/knowledge/record_chain.go` — 24REC-P1 arm (a) is NOT closed: a wiped or tail-truncated record verifies CLEAN

**Reopen of the CLOSED 24REC-P1 row.** The OPEN-FINDINGS 24REC-P1 CLOSED note (2026-07-26) states:
*"The prover's silent-wipe hole is closed: a tampered trail no longer verifies clean."* The commit
`a4f6352` claims *"VerifyRecord detects raw-DDL delete/DROP/reorder/edit."* Both are **false for the two
most damaging tamper cases** — precisely the *wiped==cold* scenario prior prover passes measured and
this arm was created to close.

**The effect the gate claims:** a DDL-wiped or truncated audit trail is DISTINGUISHABLE from a cold
appliance (`record_chain.go:13-14` names *"a wiped trail indistinguishable from a cold appliance"* as
THE problem; `store.go:18` claims *"raw DDL cannot edit it UNDETECTED"*).

**What `VerifyRecord` actually does (`record_chain.go:78-115`):**
- Empty record → returns `nil`. `lastHash`/the walk treat "no rows" as genesis; the discontinuity
  check is guarded by `if count > 0` (`:111`). So **a full wipe verifies clean.**
- The only tail check compares `lastSeq != count` where **both are derived from the surviving rows
  themselves** (`:104`, `:111`). Deleting the highest-`seq` rows drops `lastSeq` to equal `count`, so
  **tail-truncation verifies clean.**

**Reachable tamper cases that verify CLEAN (same threat model the gate itself uses — a raw 2nd
connection that `DROP TRIGGER`s first, exactly as `g_l22h...:56`):**

| Attack | Result | Detected? |
|---|---|---|
| `DROP TRIGGER record_no_delete; DELETE FROM record WHERE seq > 3` (erase the **newest** rows) | rows 1,2,3 remain; `count=3, lastSeq=3` | **NO** — `nil` |
| `DROP TRIGGER record_no_delete; DELETE FROM record` (wipe all) | `count=0` | **NO** — `nil` (`:111` guard) |
| `DROP TABLE record` → `knowledge.Open` recreates empty (`store.go` `CREATE TABLE IF NOT EXISTS`) | `count=0` | **NO** — `nil` — this is *literally* the wiped==cold case `record_chain.go:13` names |
| `DELETE FROM record WHERE seq = 3` (delete a **middle** row) | chain break at seq 4 **and** `4 != 5` | YES |

Only the last row — middle deletion — is detected. **G-L2.2h exercises only that one case**
(`g_l22h_record_tamper_evident_test.go:57`, `DELETE ... WHERE seq = 3`). The recorded mutant
`g-l22h-verify-noop` only proves `VerifyRecord` isn't a literal no-op. **Neither the gate nor the
mutant exercises full-wipe or tail-truncation** — so the arm (a) closure rests on the single deletion
shape that happens to break the chain visibly.

**Why the in-loop pass missed it (docs/06 §0):** the reviewer authored G-L2.2h *and* its mutant around
the tamper they imagined — mutating/removing a row *in the middle*, which breaks hash continuity. The
shared blind spot is the record's *endpoints*: deleting the tail, or wiping to empty, leaves a
self-consistent (or empty) chain, and the `count==lastSeq` arithmetic silently passes it. An attacker
erasing what they just did (the newest entries) or resetting the trail is undetected — the opposite of
tamper-evidence for an audit trail.

**Why in-DB chaining cannot fix this alone:** with the tail hash and row count stored only inside the
same DB, a DDL-capable attacker removes the evidence and any in-DB anchor together; an empty store is
indistinguishable from a cold one by construction. The claim in the CLOSED row that "the L2.3 seal is
the at-rest backstop" does not rescue arm (a): the seal provides *confidentiality*, not a
monotonic tamper-evident high-water mark, **and per F2 / 24WIRE-P1 the seal is not even wired into the
served store.**

**Recommended reopen (REVIEWER lane; a genuine fix, not cheapest-green):** VerifyRecord must check the
chain against an **external, out-of-DB anchor** — an authenticated monotonic `(count, tail_row_hash)`
persisted outside the `record` table (in the SE-sealed metadata once the seal wires, or a
separately-signed high-water file) — so an empty/truncated record fails when the anchor says N rows
existed. Cheap partial (speed-bump only): consult `sqlite_sequence` (AUTOINCREMENT high-water survives
row `DELETE`) to catch tail-truncation-without-`DROP TABLE`; note a DDL attacker can also edit
`sqlite_sequence`, so it is not a substitute for the external anchor. The gate must exercise (i)
`DELETE`-all, (ii) `DROP TABLE`+reopen, and (iii) tail-`DELETE`, not only middle-row deletion. Until
then the 24REC-P1 arm (a) CLOSED row overstates what was delivered and should be corrected in
`gates/L2.2/CONTRACT.md`'s change log per docs/06 §3.

---

## F2 — MEDIUM — L2.3 seal: no gate observes the SERVED store at rest, and the CONTRACT claims otherwise (companion to 24WIRE-P1)

24WIRE-P1 (HIGH, already OPEN) correctly flags that `cmd/scd/main.go:88` opens plain
`knowledge.Open(.run/store.db)` — an **unsealed** store — while `OpenSealed`/`SealedStore` have zero
production callers. This finding adds the audit-specific residue 24WIRE-P1 does not name:

1. **The frozen contract asserts an effect the shipping binary does not deliver (docs/06 §1
   contract-vs-implementation).** `gates/L2.3/CONTRACT.md` change-log (2026-07-26) reads:
   *"Seal WIRED into the real knowledge store … The seal now protects real mission data, not a
   reference store."* It does not — production serves from `knowledge.Open`. This is the
   marketing-vs-reality divergence the audit exists to name; the same overstatement appears in
   `REPORT-COMPLETION.md` ("at-rest core PROVEN").

2. **G-L23f observes a proxy for the served effect, and skips in the loop.** `g_l23f_..._test.go`
   exercises `knowledge.OpenSealed(...)` **directly** (`:30`) — it proves *if you call OpenSealed it
   seals*, never that `scd main` opens sealed. It also `t.Skipf`s when `OpenSealed` is unavailable
   (`:31-33`, "RAM scratch needs macOS hdiutil"), so on the loop's non-macOS runner the "real store
   sealed" gate does not run at all; the deterministic seal coverage is G-L23e over a *reference*
   `SealedStore` model, not the real store.

3. **No gate would red on a fail-open regression once 24WIRE-P1 is fixed.** If someone wires
   `OpenSealed` into main but falls back to `knowledge.Open` on error (the classic fail-open), A03
   goes green (the symbol now has a caller) and G-L23f stays green (it never touches main's path).
   24WIRE-P1's own "property to gate" (a provisioned mission serves from a sealed store, reached
   through `scd main`) therefore has **no receptacle gate** today.

**Recommended (BUILDER/REVIEWER lane, bundled with 24WIRE-P1):** an effect gate that boots the served
provision path and asserts the on-disk `.run/store.db` is ciphertext (canary through the served Append
→ whole-volume scan finds zero plaintext), which would red today and stay meaningful after wiring; and
correct the L2.3 CONTRACT change-log to say the seal protects real data *once wired* (24WIRE-P1), not
that it does so now.

---

## F3 — LOW — `services/guard/injection.go:68` — stale comment contradicts the datamarking implementation

The `Spotlight` doc-comment still opens *"The untrusted bytes ride BASE64-ENCODED between two
markers"* (`:68`), then pivots at `:73` to the actual (correct) datamarking design. The base64 sentence
is a leftover from the pre-24INJ-P2 implementation and now describes behaviour the code does not have
(`Spotlight` at `:91-97` emits readable plaintext + random-token fence, no base64). Doc-only; no
behavioural defect. Fix: delete the stale sentence so a future reader does not re-introduce base64
believing it is the intended frame.

---

## Tripwire / checklist coverage this pass (READ)

- **§1 contract vs impl:** F1 (`store.go:18` / `record_chain.go:13` claim vs code), F2 (L2.3 CONTRACT
  change-log vs `main.go:88`).
- **§2 effect vs proxy:** F1 (G-L2.2h middle-deletion proxy), F2 (G-L23f OpenSealed-in-isolation proxy).
- **§3 adversarial mutant:** F1 — the mutation the reviewer would not have written: `DELETE ... WHERE
  seq > N` (tail) and `DELETE FROM record` (wipe); both leave VerifyRecord green.
- **§4 dead wiring:** confirmed 24WIRE-P1's A03 seal-family dead exports; `OpenSealed`/`SealedStore`
  zero prod callers (grep).
- **§5 enforcement scope:** G-L23f skips off-macOS (F2.2); the deterministic tripwire subset covers
  G-L2.2h but only its middle-deletion case (F1).
- **§6 holes:** injection layer (24INJ-P1/P2) re-verified sound; no assertion-only closures found
  beyond F1's false closure and F2's overstated contract.

Findings routed to `OPEN-FINDINGS.md` (new rows `24REC-P2`, `24SEAL-P1`); reopen decisions are Dave's.
