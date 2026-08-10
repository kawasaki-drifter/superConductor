# PROVER pass 104 — out-of-loop falsification at HEAD `139e6ba6`

**Date:** 2026-08-10 · **HEAD:** `139e6ba6` (BUILDER b76, `24SPILL-P34`) · **Tree:** `/tmp/p104`, disposable
clone, live repo touched only to append this file and two `OPEN-FINDINGS.md` rows.

**One OPEN finding (`24SPILL-P36`, HIGH), one OPERATOR-lane question (`24INTENT-Q6`, §4b), six cleared
probes, five tripwires executed — four HELD, one measured STILL BROKEN (`24SPILL-P35`, already open, NOT
re-filed).**

---

## 0. b76's fix was falsified FIRST, at the seam its own report could not reach, and it DELIVERS

`24SPILL-P34`'s fix is real. I did not re-run `gates/corpus-address` — the prover agreeing with the loop is
the failure this role exists to avoid. Instead I took **the contract's own verdict on the three doors the
gate does not drive.**

b76 measured doors 2, 3 and 4 at the **custody** level (`REPORT-24SPILL-P34-builder` §1: *a door is a BRICK
if `takeCorpus*Custody` returns an error*). `gates/corpus-address` drives **door 1 only**. But
`gates/corpus-address/CONTRACT.md` §2 P2 says the verdict is *"is the mission still openable"*, taken **after
two boots** — so the "SURVIVES" claim for doors 2–4 had never had the contract's own verdict taken on it.

`TestP104DoorsAtTheBootSeam` — plant with stock `/usr/bin/sqlite3` from a separate OS process, live read,
`Close`, then `OpenSealed` → serve → seal → `OpenSealed` again:

| door | plant | live read | Close | boot3 | boot4 |
|---|---|---|---|---|---|
| 2 (`H-r73-1`) | a VIEW forged as `sqlite_stat1` | REFUSED (`H-b76-2`) | `<nil>` | **opens, serves, 3/3 chunks, record attests, `record_time` present** | same |
| 3 | `CREATE VIRTUAL TABLE "fts-p104-probe" USING fts5(text)` | served | `<nil>` | **opens, serves, 3/3** | same |
| 4 | `CREATE TRIGGER "tg-p104-probe" … ON corpus_chunk` | served | `<nil>` | **opens, serves, 3/3** | same |
| control | nothing | served | `<nil>` | opens, serves, 3/3 | same |

`--- PASS: TestP104DoorsAtTheBootSeam (32.71s)`. Door 2's forged view is **gone** from boot3's inventory; the
live-read refusal is `H-b76-2`'s schema-cookie no-op and it **ends at the next boot**, exactly as
`REPORT-24SPILL-P34-builder` §6.3 claims. **The claim is now measured at the seam that decides it, not
inferred from the custody's return value.**

---

## 1. `24SPILL-P36` (HIGH) — THE SEAL ENCODES A SCRATCH THE PRODUCT CAN NEVER RE-OPEN, AND ONE FORGED ROW BUYS A PERMANENT, AUTHENTIC BRICK

⭐ **`24SPILL-P34` ASKED WHETHER THIS APPLIANCE CAN ADDRESS EVERY OBJECT SQLITE CAN NAME. THE COMPLEMENT IS AN
OBJECT SQLITE ITSELF REFUSES TO NAME — AND THERE THE FAILURE HAPPENS BEFORE ANY APPLIANCE CODE RUNS, SO EVERY
CUSTODY THE LAST FIVE UNITS BUILT IS DOWNSTREAM OF IT.**

### Where

- `services/knowledge/seal_db.go:885` — `Seal()` is `os.ReadFile(s.workPath)` then encrypt. **It never asks
  sqlite to parse the image it is about to seal.** The comment above it is the whole of `24SPILL-P25`'s law
  and it is honoured for the *record's rows*; nothing extends it to whether the image is **openable at all**.
- `services/knowledge/store.go` — `knowledge.Open`'s schema read, which is where the reopen dies.
- `services/knowledge/seal_corpus.go:397` / `sealed_open.go:198` — the two custody seams, **never reached**.
- `cmd/scd/repair.go:46` — the only repair verb, which fires on `RepairableCommitment` and does not match.

### The property claimed

`gates/corpus-address/CONTRACT.md` §2 P2: *"AND THE MISSION MUST STILL OPEN. AT THE NEXT BOOT, AND AT THE ONE
AFTER"*, and its own headline law — ⭐ *A REFUSAL WITH NO ROUTE BACK IS A DESTRUCTION WITH BETTER MANNERS.*
`docs/00` §3: *"an unattended appliance that can destroy its own data on a misread signal is a worse failure
than capture"*; `docs/00` §5: *"no terminal, ever — not in an error message, not as a stack trace leaking
through a failure path."*

### The effect measured

**ONE forged `sqlite_schema` row.** No mission key, no DEK, no decryption, no `ANALYZE`, no statistics row, no
index. A writer on the live RAM scratch — the `24SPILL-P25` attacker this whole family is built against:

```sql
PRAGMA writable_schema=ON;
INSERT INTO sqlite_schema(type,name,tbl_name,rootpage,sql)
  VALUES('index','p104_m','corpus_chunk',0,'CREATE VIEW p104_m AS SELECT 1 AS x');
PRAGMA writable_schema=RESET;
```

The `type` cell and the `sql` cell disagree. `TestP104MalformedSchemaAtRest` at HEAD:

```
LIVE read: REFUSED: … a index over "corpus_chunk" that this appliance never defined is STILL declared …
Close:     <nil>   ← THE SEAL ENCODED IT, under the real mission key
boot3 OpenSealed REFUSED: knowledge: open working store: knowledge: schema ".../work.db":
                          database disk image is malformed: malformed database schema (p104_m) (11)
boot4 OpenSealed REFUSED: … same …
boot5 OpenSealed REFUSED: … same …
```

**The sealed mission is permanently unopenable.** The provisioned corpus and the authenticated record inside
it are unreachable through the product at every subsequent boot, forever.

**And the artefact is fully AUTHENTIC.** The record checkpoint (`24SPILL-P25`), the corpus attestation
(`24SPILL-P28`), the generation (`24SPILL-P27`) and the `.mission` commitment (`24SPILL-P24`) were all minted
correctly, from memory, exactly as designed, and wrapped around an image that can never be parsed again.
⭐ **THE SEAL LAUNDERS CORRUPTION INTO AUTHENTICITY.**

### Cross-checked at the sqlite layer, so the mechanism is not guessed

Stock `/usr/bin/sqlite3`, five forged types over one `CREATE VIEW` body, reopened in a fresh process:

```
type=view     reopen: table|corpus_chunk view|sqlite_stat1     ← accepted (this is b76's door 2)
type=banana   reopen: Error: malformed database schema (11)
type=table    reopen: Error: malformed database schema (11)
type=index    reopen: Error: malformed database schema (11)
type=trigger  reopen: Error: malformed database schema (11)
```

**sqlite enforces that `type` agrees with `sql`, and rejects the whole database when it does not.** Two
consequences, and they point in opposite directions:

1. ✅ **b76's `default:`-is-unreachable claim (§6.3) is CONFIRMED, and by a stronger argument than the one
   given.** b76 argued *"`sqlite_schema.type` is closed at table/index/view/trigger"*. That is a claim about
   what sqlite *writes*; the attacker writes the cell directly. What actually closes the branch is that a
   `type` outside the vocabulary makes the database **unopenable**, so `readInventory` never sees the row.
   The branch is unreachable — for a reason that is itself this finding.
2. 🚨 **The same enforcement is the denial.** The attacker does not need a fifth kind. Any of the four, paired
   with a body of a different kind, is one statement and a permanent brick.

### Why the gate and its mutant both miss it (`docs/06` §0)

1. 🚨 **THE FAILURE PRECEDES EVERY CHECK THE FAMILY BUILT.** `takeCorpusInventoryCustody`,
   `takeCorpusIndexCustody`, `checkSealedRecord`, `checkSealGeneration` and the corpus digest all run on an
   **open** store. `knowledge.Open` dies first. Five units' worth of arms are downstream of the thing that
   breaks, so no arm in `corpus-index`, `-schema`, `-inventory`, `-live` or `-address` can observe it.
2. 🚨 **`Seal()` NEVER PARSES.** It is `os.ReadFile` + encrypt, deliberately — `24SPILL-P25`'s fix took the
   record mark **from memory** precisely so the attacker's artefact could not supply it. That reasoning is
   right and it leaves this hole: nothing anywhere asks *"is the thing I am about to seal a database this
   product can open?"* The check is O(schema), the same order `24SPILL-P32` already pays.
3. **NO MUTANT CAN EXPRESS IT — the TENTH consecutive instance in this family.** The missing thing is a call
   that was never written, in a function whose every statement is individually correct. A statement absent
   cannot be deleted or inverted.
4. ⭐ **AND THE FAMILY'S ARMS ALL PLANT OBJECTS THAT PARSE.** `ix_cov`, `ix_sc_p32_cov`, `ix-p34-probe`, the
   forged VIEW — **every fixture in five units plants something sqlite will re-read.** The axis nobody varies
   is *whether the store survives its own reopen*, which is the axis `gates/corpus-address` was written to
   introduce and introduced only for objects the appliance chooses to refuse.

### Reachability / blast radius

**REACH:** the `24SPILL-P25` attacker — write access to the live mission's RAM scratch, one statement, no key
of any kind, no Go. **Availability and destruction, NOT confidentiality and NOT forgery**: the ciphertext
stays authentic and unreadable without the DEK; what is lost is the operator's whole mission.
**PRE-EXISTING, not a regression of b76's round** — this predates the corpus family and is orthogonal to it;
`24SPILL-P34`'s fix neither caused nor widened it. Two non-adversarial routes land in the same state:
**any partial write or bit-flip in the schema page of the scratch before a seal**, which is exactly the
corruption class `docs/01` §2.3 says blob verification exists to catch elsewhere.

⚠️ **AND THE OPERATOR IS HANDED A RAW ENGINE SENTENCE.** `database disk image is malformed: malformed
database schema (p104_m) (11)` names no act, and `docs/00` §5 forbids exactly this shape — *"not in an error
message, not as a stack trace leaking through a failure path"*. `24SPILL-P29` already froze the property that
a single-act corruption must have a named operator act that returns the mission **with its rows**; that
property is scoped to the companion file and does not reach here.

### The shape of the fix — a property for the reviewer, not code

- **(P-a) THE SEAL MUST NOT PRODUCE AN ARTEFACT THIS PRODUCT CANNOT OPEN.** For a mission sealed by the
  product's own `Close`, the next `OpenSealed` must succeed or the seal must have refused **naming what it
  found** — silence plus an authentic unopenable artefact is out of contract. The cheapest honest shape is a
  **schema parse of the image inside `Seal`, before it is encrypted**: O(schema), the same order
  `24SPILL-P32` already pays every boot, and it answers `H-b68-3`'s standing cost objection the same way
  `corpus-inventory` did. ⚠️ **It must NOT be a query against the live handle** — that handle parsed the
  schema before the act and will not re-parse (this is `H-b76-2`'s mechanic, and it is the trap here too:
  a check that asks the open connection greens the arm and closes nothing). The parse must be a **fresh
  connection over the bytes being sealed**.
- **(P-b) AND REFUSING TO SEAL IS NOT ON ITS OWN AN ANSWER.** `Seal`'s own comment already reasons that
  refusing *"would leave the mission's plaintext unsealed and unshredded on the scratch, which is a worse
  answer"* — that reasoning applies here with full force. The arm must assert what happens to the
  **plaintext** as well as to the artefact.
- **(P-c) FOR AN ARTEFACT ALREADY AT REST IN THIS STATE, THE BOX MUST NAME AN ACT.** `24SPILL-P29`'s frozen
  property, generalised past the companion: the corpus and record are *inside* that ciphertext and the box
  holds the key, so recovery is not physically foreclosed the way `24SPILL-P24`'s deletion was.
- **(P-d) THE OPERATOR MUST NEVER RECEIVE THE ENGINE'S SENTENCE** (`docs/00` §5).
- **(P-e) THE ARM MUST TAKE THE VERDICT AFTER TWO BOOTS**, `gates/corpus-address` §2 P2's shape, and must
  plant an object that **does not parse** — the axis five units have never varied.

---

## 2. `24INTENT-Q6` — §4b intent pass. A QUESTION FOR DAVE, not a defect and not a lane

**§4b self-check first, and it is the honest half.** I re-read `docs/00-PRODUCT.md` **from the file** before
judging anything. My working summary had drifted: I was carrying the project as *"an appliance whose corpus
custody must survive an attacker with write access to its live decrypted store"*. `docs/00` says the product
is **ANSWER / REPORT / COMPUTE**, and that everything else *"exists to make those three trustworthy"*. The
corpus family is real work in service of §3's *"grounding and citation are structural"* — but the attacker it
is built against is not in `docs/00` at all, and I had stopped noticing that. **Recording that as the first
finding of the pass, per §4b.**

### The chain, shown

Nine consecutive findings (`24SPILL-P30`…`P36`, plus `P25`), five gated units (`corpus-index`, `-schema`,
`-inventory`, `-live`, `-address`), each locally reasonable, each honestly gated, **all green**.

- The **artefact-reach half reaches `docs/00` directly** and I want to be fair about that:
  `gates/corpus-schema` §2 and `gates/corpus-inventory` §2 both carry a reach that needs **no live box and no
  scratch access** — a hostile provisioning artefact. `docs/00` §3, *"the corpus is untrusted text; a poisoned
  document is an attack, not a use case"*, requires that work by name. **Not drift.**
- The **live-scratch half is the question.** `gates/corpus-address`'s own `reachLive` constant states it:
  *"write access to the LIVE mission's RAM scratch … no mission key, no DEK, no decryption."* `24SPILL-P33`,
  `-P34`, `-P35` and `-P36` are scoped to that reach and only that reach.

And the frozen architecture already adjudicated that attacker, by name, in the opposite direction —
`docs/01-ARCHITECTURE.md`, the 2026-07-23 (H1) decision, verbatim:

> *"This is accepted because it presupposes filesystem write access to the Ollama store — **an attacker who
> has that can equally patch the `scd` binary, so the marginal defence is near zero**. … a continuous
> per-request blob hash would cost ~9 s per request to buy **a threat model that the binary itself does not
> survive**."*

An attacker who can write to a running mission's decrypted RAM scratch can equally patch `scd`. **The same
sentence, applied to the same adversary, was used to DECLINE a defence in `docs/01` and is the premise of
four consecutive gated units in `gates/`.**

### Why I am surfacing it rather than judging it

Two things make this a question and not a verdict, and both cut against me:

1. The contracts **do** cite `docs/00` (3–6 references each) — this is not scaffolding-justified work by
   §4b's own test, and several units carry a genuine artefact reach.
2. But the accretion pattern is the tell §4b names. `24SPILL-P32`'s remedy **created** `24SPILL-P34`'s
   permanent brick. `24SPILL-P33`'s read seam **widened its blast radius**. `24SPILL-P34`'s fix is sound and
   its complement (`24SPILL-P36`, above) was one statement away. ⭐ **Three of the last four findings in this
   family are availability failures the loop's own fixes introduced or exposed, against an adversary
   `docs/01` says the box does not survive anyway** — and `docs/00` §3's *"an unattended appliance that can
   destroy its own data … is a worse failure than capture"* is the sentence those failures breach.

**The question, in one sentence:** *the corpus family's artefact-reach half traces cleanly to `docs/00` §3 and
should continue; its live-scratch half rests on an adversary `docs/01`'s H1 decision explicitly declined to
defend against on marginal-defence grounds, and that half is the one now generating a finding per round and
two fix-induced permanent-denial surfaces — is the scratch reach a scope Dave has ratified, or did the loop
introduce it and I lost the thread?*

If the answer is *"ratified"*, `docs/01` §2.3's H1 reasoning should say so, or the two will keep disagreeing
silently. If the answer is *"drift"*, the family stops at the artefact reach and `24SPILL-P33`/`-P35`/`-P36`
change grade. **I am not qualified to decide which; that is the whole point of §4b.** `24INTENT-P1` already
asked the termination question about the `24SEC` generator and this is its sibling one family over.

---

## 3. Tripwires (`PROMPT-PROVE` §3) — all five EXECUTED this pass

| # | tripwire | verdict | evidence |
|---|---|---|---|
| T1 | **the seal fails closed** | ✅ **HELD** | one flipped byte in 57 597 B of ciphertext ⇒ `cannot decrypt sealed store (wrong or destroyed key): cipher: message authentication failed`. ABSENT store beside a present commitment ⇒ REFUSED, naming the state and the act (`24SPILL-P24`'s sentence, in full). |
| T2 | **the sandbox denies network, by enforcement** | ✅ **HELD** | real `sandbox.Run` with **real `Limits{Wall:20s, MaxRSSKB:512M, MaxOutput:64K}`** (a zero `Limits{}` passes vacuously — the loop has paid for that). **POSITIVE CONTROL FIRST:** an unsandboxed dial to a live loopback listener returned `"REACHED"`. Sandboxed, the same target and `1.1.1.1:53` both: `VERDICT=DENIED PermissionError [Errno 1] Operation not permitted`, `outcome="ok"` — **and the probe fatals rather than passes if no verdict line is produced.** |
| T3 | **provenance never launders** | 🚨 **STILL BROKEN** — `24SPILL-P35`, OPEN · REVIEWER, **NOT re-filed** | re-probed by execution rather than assumed: three rows appended `tier=T3`, one covering index + `writable_schema` rewrite + forged `sqlite_stat1` ⇒ `Store.Query` serves **`p104-row-0/1/2 = T1`** where `T3` was appended. Unchanged since pass 103; no fix has shipped. |
| T4 | **the record is append-only** | ✅ **HELD** | separate OS process, stock `sqlite3`: `UPDATE record SET data=…` and `DELETE FROM record` both ⇒ `Runtime error: record is append-only (docs/02 L2.2) (19)`. 3 rows before, 3 after, `VerifyRecord=<nil>`. |
| T5 | **no unauthenticated file read on the loopback API** | ✅ **HELD** | the real `cmd/scd` booted (`127.0.0.1:63079`). Unauthenticated: `/v1/wire`, `/v1/roster`, `/v1/library`, `/v1/transparency`, `/v1/worthalook` and four traversal shapes (`?tag=../../../../etc/passwd`, `?doc=…`, `?id=…`, percent-encoded) **all 401**. Only `/v1/status` is open and it returns `{"status":"never-fired"}` — no mission content. **Token control proves the routes are live** (`/v1/library` ⇒ `200 []`). |

**Staleness note discharged:** memory flagged §4b as not having run since before pass 103. It ran this pass
(§2). ⚠️ **New staleness to carry:** T3 has now been RED for two consecutive passes with no gate authored —
`24SPILL-P35` is the oldest un-gated tripwire breach in the queue.

---

## 4. CLEARED — what I could NOT break, so the next prover does not re-run it blind

- **C1 — b76's fix at the boot seam, doors 2, 3 and 4.** §0. All three open twice, serve 3/3 chunks with the
  ingested text, keep `record_time`, and the record attests. **The claim held at a seam stronger than the one
  it was made at.**
- **C2 — `removeForeignObject`'s `default:` branch.** Measured unreachable, and by a *different* mechanism
  than b76 argued (§1). A forged fifth kind does not reach the branch; it makes the database unopenable
  instead — which became `24SPILL-P36`. **Do not re-run the `default:` axis; run the malformed axis.**
- **C3 — the fts5 skip does not spill and does not silence.** `describeForeign`
  (`corpus_inventory.go:414`) composes an attacker-chosen name into **no** branch: its only name-bearing
  cases are the four statistics constants and appliance-authored names. b76's stated reason for skipping
  rather than addressing (`corpus_index.go:263`) is consistent with what the sibling path actually does.
  ⚠️ **Observed, not filed:** the operator's sentence for a foreign fts5 table is *"a table this appliance did
  not declare"* ×6 (the virtual table plus five shadow tables), nameless by design — legible-enough, and the
  contract chose it deliberately.
- **C4 — a foreign fts5 table cannot re-aim the citing path.** Boot4 inventory shows `fts-p104-probe` and its
  five shadow tables still standing, and the citing path still serves `chunk-g1-1` from `corpus_fts`, which
  `Retrieve` names literally. The skip is safe.
- **C5 — the corpus survives every door.** `corpus_chunk` intact and the library lists all 3 chunks after
  every plant, including the two that use `writable_schema`. `24SPILL-P34`'s worse-than-the-defect direction
  (a remote table-drop by the appliance's own remedy) is closed and stayed closed.
- **C6 — T1, T2, T4, T5.** §3. Executed, not inherited.

---

## 5. Probe classes run this pass (§2 — the guard on my own blind spot)

1. **VERDICT-AT-A-STRONGER-SEAM** — take the contract's own verdict at the seam it names, on the doors the
   builder measured one layer in. *(new this pass; produced C1)*
2. **THE COMPLEMENT OF THE FIX'S ENUMERATION** — b76 made the appliance able to address every name sqlite
   permits; ask what sqlite itself refuses. *(produced `24SPILL-P36`)*
3. **FALSIFY THE RESIDUAL, NOT ONLY THE FIX** — drive `REPORT-…-P34-builder` §6.3's "unreachable" row rather
   than reading it. *(produced C2, and `24SPILL-P36` came out of it)*
4. **CROSS-LAYER DIFFERENTIAL** — the same forgery against stock `sqlite3` and against the product, to
   separate "the appliance refuses" from "the engine refuses".
5. **TRIPWIRE BY EXECUTION WITH A POSITIVE CONTROL** — T2's unsandboxed dial before the sandboxed one; T5's
   token control after the 401s. *(the vacuity guard)*
6. **RE-PROBE THE KNOWN-BROKEN** — T3 re-measured rather than assumed still-broken.
7. **§4b INTENT, ANCHORED ON THE FILE** — `docs/00` re-read from disk, justification chains traced by
   grep across six contracts, self-check recorded first. *(produced `24INTENT-Q6`)*

⚠️ **What I did NOT run, said plainly:** I did not re-run `gates/corpus-address` 4/4 or any mutant — that is
the loop's evidence. I did not probe the artefact-reach direction of `24SPILL-P36` (a malformed schema
shipped **inside** a provisioning artefact); `gates/corpus-address` §2 P4 measured the artefact direction
CLEARED for `P34` and I did not assume it transfers. **That is the first probe for pass 105.**
