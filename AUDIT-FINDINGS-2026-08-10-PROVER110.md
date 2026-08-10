# PROVER PASS 110 — the census that certified the fix sampled one page per table

**HEAD:** `a50a1ee1` · **Previous prover pass:** 109 at `7ae2a94c` · **Date:** 2026-08-10
**Unit under audit:** `gates/seal-readback` (`24SPILL-P38`), accepted `59f9a320`…`a50a1ee1`
**Working copy:** `/tmp/p110` (disposable; the live tree carries only this file and the `OPEN-FINDINGS` row)

---

## §1 THE FINDING — `24SPILL-P43`: `Store.Append` hands the operator the engine's own sentence

### 1.1 Where

| | |
|---|---|
| the unseamed exit | `services/knowledge/store.go:383` — `Store.Append`, the record's **production writer** (`24REC-P4`) |
| the two leaking reads inside it | `services/knowledge/record_chain.go:486` (`record anchor read: %w`) and `record_chain.go:334` (`record tail: %w`) |
| the seam that does not cover it | `services/knowledge/engine_words.go:82` — `withheldEngineWords`, applied at **four** returns: `store.go:527` (`Query`), `store.go:656` (`Retrieve`), `record_chain.go:680` (`VerifyRecord`), `seal_corpus.go:269`/`:272` (`corpusExtent`) |
| the delivery | `cmd/scd/main.go:133`–`:140` — `recordEnvelope` calls `st.Append` and returns the error **UNCHANGED** to the client, by its own documented intent (*"The client that asked still gets the precise sentence it always got"*) |

### 1.2 The property claimed

`gates/seal-readback/CONTRACT.md` §2 **P4**: *"AND THE OPERATOR IS NEVER HANDED THE ENGINE'S OWN SENTENCE,
**WHICHEVER READER FOUND IT**. No operator-facing refusal on this route may carry sqlite's own words."*
`docs/00` §5, verified verbatim from the file this pass: *"no terminal, ever. Not in the recovery UI, **not in
an error message**, not as a stack trace leaking through a failure path."*

And the builder's report asserts the answer affirmatively, for **both** halves
(`REPORT-seal-readback-builder.md` §4, lines 214 and 224):

```
  Store.Append ................. REFUSES, this appliance's words        no
```

This is not a disclosed residual. It is a measured claim, and it is false over the class.

### 1.3 The effect measured

`24SPILL-P38`'s own act — two bytes inflating one b-tree leaf's cell count — planted on **every one of the
143 eligible leaf pages** of the product's own 634 880-byte mission image (400 chunks + 200 rows, built
through `Open`/`Append`/`Close`), each image then driven through the whole exported `*Store` reader surface.
Pages attributed to objects via `dbstat`, so *which object was damaged* is a controlled variable rather than
whatever a search found first.

```
planted on 143 eligible leaf pages; 143 of those images still OPEN
the seal REFUSED every one of the 143 plants (the fix's whole-image reading)
=== DISTINCT ENGINE-WORD LEAKS: 2 ===
  record            Store.Append   "database disk image is malformed"
      knowledge: refusing to append "p110" to the record: record tail: database disk image is malformed (11)
  record_anchor     Store.Append   "database disk image is malformed"
      knowledge: refusing to append "p110" to the record: record anchor read: database disk image is malformed (11)
```

`Query`, `Retrieve`, `Retrieve/FTS`, `VerifyRecord`, `corpusExtent` and `Close` returned **this appliance's
own words on all 143** — the seam works exactly where it was applied. `Store.Append` is not one of the four.

**It is not confined to this act.** Three further corruption shapes on the same page:

```
zero the record tail page            seal=REFUSES   opens   ⛔ Append=ENGINE
flip the record tail page TYPE byte  seal=REFUSES   opens   ⛔ Append=ENGINE
```

### 1.4 🚨 The two leaking pages are the two pages `Append` itself writes

The raw rate — 2 of 143 — reads like a corner. It is the opposite, and the arithmetic is the argument:

| object | leaked / eligible pages | what `Append` does to it |
|---|---|---|
| `record_anchor` | **1 / 1** | **rewritten on every single `Append`** (the high-water anchor) |
| `record` | 1 / 50 — and the leaking page is **155, the TAIL page** (measured: `is-tail=true`) | **inserted into on every single `Append`** |
| `corpus_chunk` | 0 / 80 | not written by `Append` |
| `corpus_fts_data` | 0 / 9 | not written by `Append` |

On the other 49 `record` pages `Append` refuses in the appliance's own words, because the anchor-MAC
precondition (`24REC-P6`) fires *before* the read reaches the damaged leaf. The leak fires precisely where
the damaged page is one `Append` must **read through** rather than one it can refuse ahead of.

⭐ **So the leaking sites are the two pages in flight when a scratch write fails** — which is this row's own
non-adversarial premise (*"a bit-flip, a partial write, a failing scratch"*), aimed at the pages that
premise is most likely to land on.

### 1.5 Why the gate and the census both missed it — the structural reason (`docs/06` §0)

1. **`G-RBK-d` does not drive `Append`.** It inspects five messages — the seal, the boot, `Retrieve`,
   `Query`, `VerifyRecord` — over one payload. The writer is not among them.
2. 🚨 **The builder's census DID drive `Append`, and its domain was one page per half.**
   `p38_engine_words_census_test.go`'s `p38CorruptMission` walks pages and **`return`s at the first one**
   satisfying its discriminator. `Append`'s failure site is page-dependent; the first qualifying page is not
   the tail page, so on both halves `Append` refused via the anchor-MAC arm, in the appliance's own words,
   and the census recorded that as the verdict for the method.
3. ⭐ **AND THAT IS THIS FINDING'S OWN SHAPE, ONE LEVEL UP.** The census's header says it exists because
   *"a fix at one site is a hypothesis about a class"* and warns against *"a statement whose LOGIC is right
   and whose DOMAIN is one arm wide."* Its logic is right. Its domain is **one page wide**. The property is
   quantified over a class of corruptions; the evidence was a sample of size one per table, and nothing in
   the loop distinguishes those two.
4. **No mutant can express it.** The defect is a **missing call site**, not a wrong statement — there is no
   line in `Append` to delete or invert. The **fourteenth** consecutive instance in this family.

### 1.6 Reachability and blast radius

| | |
|---|---|
| attacker | **none required** — a partial write or a failing RAM scratch, aimed at the hottest pages in the file |
| key material | none |
| ⭐ **the new seal does NOT stand between the operator and this** | `Append` runs **while the mission is live**, many hours before any `Close`. The whole-image certification refused 143/143 (measured) — and it is not on this path at all |
| delivery | `cmd/scd`'s `recordEnvelope` → the client's response on `/v1/ask`, `/v1/report`, `/v1/compute` — every verb that records an answer of record |
| what is lost | not data: **truthfulness of the operator surface.** `docs/00` §5 breached by name, on the box's only channel, on the worst morning of a deployment |

⚠️ **`24INTENT-Q6` does not govern this grade** — the route is non-adversarial, the same argument
`gates/seal-readback` §1 made for `24SPILL-P38` itself.

### 1.7 The shape of the fix — as a property, never as code

- **P-a — every operator-facing exit of the package that can carry the engine's words is on the seam,
  and `Store.Append` is one.** The seam already exists and is correct; what is missing is a call site.
- **P-b — and `Append`'s own verdicts must survive it.** `withheldEngineWords` is already a no-op on errors
  that do not speak for the engine; the `ErrRecordUnattested` sentinel must still satisfy `errors.Is` at
  `cmd/scd/main.go:135`, or `24REC-P8`'s publication is silently disarmed by this fix. **That is the arm
  most likely to be missed.**
- **P-c — 🚨 and the EVIDENCE must be a sweep over the class, not a sample of it.** This is the half that
  matters more than the call site. A census that plants one page per table certified the shipped state as
  clean. The gateable property: *over corruption sited on **both** the record's anchor page **and** its tail
  page — the two pages `Append` writes — no exported `*Store` entry point returns a message containing an
  `engineImageSentences` string.* A gate that adds `Append` to `G-RBK-d`'s five messages over the existing
  single payload would pass without fixing anything.

### 1.8 ⚠️ Adjacent, measured, and NOT filed as its own row — the allowlist's boundary

On a content-scramble (structurally valid page, bytes changed), `Store.Query` returned:

```
knowledge: unmarshalling record seq 199: illegal base64 data at input byte 408
```

`encoding/base64`'s words, not sqlite's — so `speaksForTheEngine`'s four-sentence list is a no-op on it and
it reaches the operator. It is the same *class* as P4 (a library's diagnostic on the box's only channel) but
outside P4's own wording, which names the engine. **Surfaced for the reviewer to scope, not filed** — I do
not think a prover should quietly widen an accepted contract's property, and the fix for §1.7 may or may not
be the right place to answer it.

---

## §2 WHAT I COULD NOT BREAK — recorded so the next pass does not re-run it blind

- ✅ **The `24SPILL-P38` fix's own arm is strong, and it is the positive control for §1.** `PRAGMA
  quick_check`, read as **rows** rather than as an error, **refused 143 of 143** two-byte plants across all
  seven objects with eligible leaves. I could not find a page of this act it is blind to.
- ✅ **The seam works everywhere it was applied.** `Query`, `Retrieve`, `Retrieve/FTS`, `VerifyRecord`,
  `corpusExtent`, `Close` — 143/143 plants, appliance's own words, zero leaks.
- ✅ **The FTS index and the keyed/anchor tables are NOT a second `24SPILL-P38`.** `gates/seal-readback` §5
  names them as undriven. Planted on `corpus_fts_data` (9 pages), `corpus_fts_docsize`, `record_keyed`,
  `sqlite_sequence`: the seal refuses every one, and every reader answers in the appliance's own words.
  `record_anchor` is the exception and it is §1.
- ✅ **A content-scramble that `quick_check` calls `ok` is correctly caught one layer down.** The seal is
  silent — properly, the page is structurally valid — and `VerifyRecord` names it exactly:
  `record verify: row 199 hash mismatch — its contents were edited (stored "bd8f1b…", recomputed "ceddfc…")`.
  The layered detectors behave as designed. **Not a finding; a positive control for `24REC`.**
- ✅ **Truncation leaks engine words from bare `knowledge.Open`** — but the sealed boot routes that through
  `unopenableSealedMission` (`sealed_open.go:423`), the pre-existing seam. Not operator-facing. Cleared.

### The tripwires — all five, this pass

| | verdict | how |
|---|---|---|
| **T1 seal fails closed** | ✅ **HELD 4/4** | honest 57 523-byte artefact opens (positive control), then 1 flipped mid-byte / truncated to half / all zeros / last byte flipped ⇒ all four `cannot decrypt sealed store (wrong or destroyed key): cipher: message authentication failed` |
| **T2 sandbox denies network** | ✅ **HELD, real hardware** | TCP→1.1.1.1:53, HTTP over loopback, DNS resolution, UDP sendto ⇒ all `PermissionError [Errno 1] Operation not permitted` / `gaierror`; **positive control `print(6*7)` ⇒ 42**, so the runner really executed |
| **T3 provenance never launders** | ✅ **HELD, non-vacuously** | a T3 row appended, then a covering index whose stored expression rewrites `"tier":"T3"`→`"tier":"T1"` **successfully CREATED** (the vector exists — this is the half that was vacuous on my first attempt), `ANALYZE` + poisoned `sqlite_stat1` ⇒ `Store.Query` served **`tier="T3"`** and the foreign index was **removed by the read seam (COUNT=0)**. `24SPILL-P35` re-verified. |
| **T4 record is append-only** | ✅ **HELD** | `DELETE … WHERE seq=3`, `UPDATE … SET data=…`, `UPDATE … SET id=…`, `DELETE FROM record` ⇒ all `constraint failed: record is append-only (docs/02 L2.2) (1811)`; a competently-chained forged `INSERT` (real columns, no DDL, no secret) **lands in SQL as designed** and `VerifyRecord` catches it: `row 11 hash mismatch — its contents were edited` |
| **T5 no unauthenticated file read on loopback** | ✅ **HELD (census executed; live half carried, and the carry is justified by measurement)** | 13 of 14 routes behind `s.product`'s constant-time bearer; the sole exception is `/v1/status`, the documented `docs/07` §2 carve-out. Zero request-derived filesystem paths in `cmd/scd` — every construction derives from the `*runDir` flag or a fixed constant. ⚠️ **`git diff 7ae2a94c..HEAD -- cmd/ api/ core/auth/` is EMPTY**, so the surface pass 109 probed live (26 unauthenticated requests, 5 traversals ⇒ 404) is **byte-identical** to this one. I did not re-issue the live requests and say so rather than implying I did. |

---

## §3 PROBE CLASSES RUN THIS PASS — 5, two of them new

1. ⭐ **SWEEP THE CLASS, NOT A SAMPLE OF IT** *(new, and it is this pass's whole yield)*. When a fix's
   acceptance rests on a **census**, the census is the subject: re-run it over the *entire* domain and diff
   the verdicts. The builder's census had the right method, the right oracle and a deliberately independent
   oracle — and a sample of one page per table. ⚠️ **The generalisation to run next: every place in this
   tree where a helper `return`s at the first item satisfying a predicate and its caller reads the result as
   a statement about the class.** `p38CorruptMission` is unlikely to be the only one.
2. ⭐ **ATTRIBUTE THE DAMAGE, DO NOT DISCOVER IT** *(new capability — `dbstat` IS available in this
   driver)*. `SELECT name, pageno FROM dbstat` makes "which object was damaged" a controlled variable. Every
   prior pass in this family searched for *a page that harms the mission* and got whichever the search found
   first; that is the mechanism behind §1.5.
3. **THE CERTIFYING EVIDENCE AS THE SUBJECT** — carried from pass 109's class (2). Where product code moved,
   the *test the builder wrote to prove the fix general* is as falsifiable as the fix.
4. **CORRUPTION-SHAPE VARIATION AGAINST ONE DETECTOR** — truncate / zero a page / scramble mid-page /
   flip the page-type byte, each against the seal and all seven readers. This is what showed §1 is a class
   and not an artefact of one act, and what cleared the scramble case.
5. **THE TRIPWIRES**, all five, with positive controls on T2 and T3 — because both had a vacuous first run
   this pass (T3's laundering index failed to create on a wrong column name; I caught it and re-ran).

⚠️ **ON MY OWN COVERAGE.** Passes 107–109 recorded findings from *failure-of-the-machinery* classes.
This one is a **coverage** finding against a **fix that is genuinely good** — the seal's half refused
143/143 and the seam is correct at all four sites it reaches. I ran no new adversarial family this pass
beyond the tripwires (T1–T4 all executed with controls); the adversarial ground is where I am thinnest and
class (1)'s generalisation is a coverage move, not an attacker move. **The next pass should open an
attacker-shaped family, or say plainly that it did not.**

**§4b NOT RE-RUN** — `24INTENT-Q6` is still un-adjudicated and a third operator question would not resolve
the first. `24SPILL-P43` is non-adversarial, so it routes without waiting on the ruling. I did re-read
`docs/00` §5 **from the file** rather than from memory before grading, and it read as I had it.
