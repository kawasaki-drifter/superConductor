# PROVER PASS 99 — out-of-loop falsifier

**HEAD audited:** `3cae32f4` · **delta since pass 98 (`ba64f0de`):** 25 commits = `r65` (`gates/seal-repair`
authored gate-first) + `b66` (`24SPILL-P29` — the operator repair act) + `r66` (acceptance mutants, `G-REP-e`,
the eleven-mutant rot repair, `gates/seal-corpus` authored gate-first) + `r67` (real mutants for
`gates/provision`, `H-b65-8` discharged) + `b68` (`24SPILL-P28` — the corpus attestation).

**Toolchain** go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, real `hdiutil` RAM scratch, stock
`/usr/bin/sqlite3`, real `sandbox-exec`. Throwaway clone `/tmp/p99`, probes `/tmp/p99probes` (a separate Go
module with a `replace`, so the clone was never dirtied). Both torn down. **ALL VERDICTS RUN, NOT READ.**

**1 FINDING: `24SPILL-P30` (MED, REVIEWER).** Both fixes in the delta were falsified FIRST and both hold.

---

## §0 FIRST: both fixes in this delta DELIVER, falsified before anything else was probed

### `24SPILL-P28`'s corpus attestation holds — pass 97's attack re-run, independently

Library level, keyed mission, corpus promoted through `ReopenCorpus` (the product's own and only promotion
route), 3 record rows, then **one `UPDATE` from a separate OS process running stock `/usr/bin/sqlite3` on the
live RAM scratch, holding no mission key, no DEK and no Go**. Normal seal, normal reopen:

```
boot2 BEFORE the attack, lexical arm: 3 chunk(s)   [anti-vacuity, checked before anything was touched]
ATTACK: one UPDATE of corpus_chunk.text at /Volumes/sc-p99chunktamper-a92317b7/work.db
boot3 REFUSES to open: it was sealed attesting 3 corpus chunk(s) (digest ffd7801aa071)
                       and the store inside it carries 3 (digest 763bf6508077)
```

Pass 97 measured `openErr=<nil> rows=3 verifyErr=<nil>` with the tampered sentence served. **Counts 3 and 3 —
caught by the DIGEST alone**, which is the builder's own §2.1 claim reproduced independently.

**And it delivers at the surface the arms do not reach.** `gates/seal-corpus`'s arms are library-level. I drove
it through the shipped `cmd/scd`, with the tamper landing while the box was **actually serving** (which is when
the mission's plaintext is on the scratch), followed by an ordinary `SIGTERM` seal:

```
boot1 (anti-vacuity)  served=true http://127.0.0.1:56327   record rows=5, VerifyRecord=<nil>, corpus chunks=3
ATTACK while serving  /usr/bin/sqlite3 UPDATE at /Volumes/sc-p99bcorpus-2faa2921/work.db
boot2                 served=true   (the tamper is sealed by a NORMAL shutdown)
boot3                 served=false  exit status 1   <- the refusal reaches the operator's log
```

### `24SPILL-P29`'s repair act works, and it survives a seam its own arms do not cover

`gates/seal-repair`'s arms seed a record and **no corpus**. A mission that now carries a corpus attestation as
well is a different artefact, and `RepairMissionCommitment` decrypts and parses an envelope that this round
nested a new frame inside. Driven end to end against the shipped binary on a mission carrying **both** halves:

```
boot1                 served=true                    record rows=5, VerifyRecord=<nil>, corpus chunks=3
ACT: rm store.db.mission (106 B)
boot2                 served=false, exit status 1
SC-REPAIR-ACT lines printed: 1        <- CONTRACT.md §3.5's "exactly one", satisfied
  '<bin>' -mission-key-file '<key>' -mission-id 'p99brepair' -repair-mission-commitment '<store.db>'
the act ran from a FOREIGN cwd, no stdin: err=<nil>, "republished at generation 3, taken from the sealed
                                          store's own header"
boot3                 served=true http://127.0.0.1:56326
AFTER THE REPAIR      record rows=5, VerifyRecord=<nil>, corpus chunks=3
```

**The verdict is what survived, not that the box opened** — all five canary rows, the attesting record **and**
all three corpus chunks. `24SPILL-P29` is closed on the route it was filed for.

### And the refusal that must NOT name an act does not name one

`gates/seal-repair` §3.5 freezes exactly one machine-readable act line, and `cmd/scd/repair.go`'s own law is
*"a refusal that names an act it should not take is worse than one that names none."* Measured on the corpus
refusal at the delivery surface: **`SC-REPAIR-ACT lines printed on the CORPUS refusal: 0`.** The discriminator
(`knowledge.RepairableCommitment`) correctly declines a refusal its act cannot fix.

---

## §1 `24SPILL-P30` — THE ATTESTATION COVERS THE TABLE AND NOT THE INDEX THE BOX ACTUALLY CITES THROUGH, SO AN ATTACKER WHO CHANGES NOT ONE ATTESTED BYTE CHOOSES WHICH GROUND TRUTH THE BOX FINDS

**Where.**
- `services/knowledge/seal_corpus.go:281-354` — `digestChunkTable` / `digestSourceTable`. The digest covers
  `corpus_chunk` (every column **and** the `rowid`) and `corpus_chunk_source`. It does not cover `corpus_fts`
  or its FTS5 shadow tables, which are in the same sealed image.
- `services/knowledge/store.go:302` — `CREATE VIRTUAL TABLE ... corpus_fts USING fts5(text,
  content='corpus_chunk', content_rowid='rowid')`.
- `services/knowledge/store.go:571-576` — **the citing path.** With query text, `Retrieve` selects
  `FROM corpus_fts f JOIN corpus_chunk c ON c.rowid = f.rowid WHERE corpus_fts MATCH ? ORDER BY bm25(...)`.
  Which chunks come back, and in what order, is decided by the unattested index.
- `gates/seal-corpus/CONTRACT.md:157-160` (§5) and `REPORT-24SPILL-P28-builder.md` `H-b68-4` — both name the
  residual. **Neither ran it, and both understate it.**

**The property claimed.** `gates/seal-corpus/CONTRACT.md` §1, one sentence: *the corpus a box CITES must be the
corpus it INGESTED*. §2 P2 makes extent a half of its own: *"a box that answers 'I have two chunks' over a
corpus it sealed with three, with no error anywhere, is `docs/00` §3's 'the system reports its own truth'
failing."* The residual is bounded in writing as an availability nuisance owned elsewhere — `H-b68-4`: *"An
FTS-only tamper cannot change the text `Retrieve` returns … but it can make a chunk **unfindable**"*, and §5:
*"`gates/L2.2` owns the funnel and this unit must not quietly become its second contract."*

**The effect measured.** Same fixture, same product routes, same attacker as §0 — a separate OS process with
stock `/usr/bin/sqlite3` and a path, holding no key. **Not one attested byte changes**; `corpus_chunk` and
`corpus_chunk_source` are never touched.

*Probe 1 — one `DELETE` from `corpus_fts` only:*

```
attacker's view of the ATTESTED table after the act: 3 chunks
boot3 OPENED: openErr=<nil>
  VerifyRecord: <nil> (the record attests)
  boot3 lexical arm (the citing path):              2 chunk(s)   <- g1-c1 is GONE
  boot3 lexical arm, the VICTIM's OWN sentence:     2 chunk(s)   <- and they are the WRONG two
      - id=g1-c0 text="... the valve rating is 300 psi"
      - id=g1-c2 text="... the valve rating is 302 psi"
  boot3 fallback arm (no query text):               3 chunk(s)   <- the store still HAS all three
```

The box asked for the 301 psi valve answers, with provenance, out of the 300 and 302 psi documents. **The two
retrieval arms of the same store disagree — 3 against 2 — and nothing in the product compares them.** The
corpus attestation counted 3, agreeing with the arm that never cites.

*Probe 2 — the same table, re-pointed rather than emptied:*

```
ATTACK: re-point corpus_fts ONLY (delete the victim's entry; index the victim's sentence at a DECOY's rowid)
boot3 OPENED: openErr=<nil>   VerifyRecord: <nil>
  boot3 lexical arm, the VICTIM's OWN sentence:
      - id=g1-c2 prov=doc-1-2#p1 ...302 psi     <- RANKED FIRST; the honest control ranks g1-c1 first
      - id=g1-c0 prov=doc-1-0#p1 ...300 psi
```

**This is the part `H-b68-4` does not say.** The attacker does not merely suppress: they **choose which
attested document tops the ranking for a chosen question**. Every chunk returned is genuine, attested and
correctly cited — the citation is honest and the *selection* is the attacker's. Nothing downstream can catch
it, because `guard/citation.go`, the provenance chain and the record are all about whether a chunk says what
it says, never about whether it is the chunk that answers the question.

**Silent on every mechanism at rest, simultaneously:** the corpus digest matches, the record checkpoint
(`24SPILL-P25`) matches, the mission generation (`24SPILL-P27`) matches, the commitment matches, and
`VerifyRecord` attests. The tamper is sealed under the mission's own key by an ordinary shutdown and survives
every subsequent boot. It is the exact harm `24SPILL-P28` was filed for, reached through the shadow of the
table the fix attests.

**Why the gate and its mutants both miss it (`docs/06` §0).** Three reasons, and the third is the structural
one:

1. **Every arm's attacker changes the attested table.** `G-COR-a` runs `UPDATE corpus_chunk … ; UPDATE
   corpus_fts …` and `G-COR-b` runs `DELETE FROM corpus_chunk … ; DELETE FROM corpus_fts …`
   (`g_cor_corpus_at_rest_test.go:352,422`) — the FTS write is there to keep the attacker's tamper *findable*,
   not as an axis. **No arm varies the index alone**, so the one act that leaves the digest true is the one
   act nobody performs.
2. **No mutant can express it.** The missing thing is not a deletable statement; it is a table absent from a
   digest that is individually correct about the tables it walks. Removing anything that exists makes
   `G-COR-a`/`-b` red for the right reason. ⭐ **RE-ASK "CAN A MUTANT EXPRESS THIS?" *AFTER* THE FIX** — the
   fifth consecutive finding in this family that no existing mutant could reach.
3. ⭐ **THE RESIDUAL WAS ROUTED TO AN OWNER WHO DOES NOT OWN IT, WHICH IS WHY NOBODY WILL PICK IT UP.**
   §5 hands `corpus_fts` to *"`gates/L2.2` … owns the funnel"*. **Measured, three greps:** `gates/L2.2`'s arms
   are `RecordIsAppendOnly`, `NoCorpusWritePathAtRuntime`, `QueriesAreBounded`, `AppendRefusesInvalid`,
   `OneFile`, `RecordRefusesRawDML`, four record-tamper arms and `NoChunkWithoutProvenance` — record integrity
   and citability, **nothing about retrieval**; its CONTRACT never uses the word *funnel*. The funnel is
   **`gates/L2.5`** — `store.go:300`'s own comment says so (*"the lexical half of L2.5's funnel"*) — and
   `gates/L2.5`'s four arms are RRF fusion mathematics (`FusionRewardsConsensus`, `FusionIgnoresScore`,
   `DeterministicTieBreakByID`, `KeepThreeToFiveBound`) over supplied inputs. **No unit in the tree holds the
   integrity of the index the box cites through, and the one named as holding it is not even the funnel's
   unit.** This is `24SPILL-P27`'s *"the axis fell between three owners and was never anyone's"* with the extra
   turn that here the axis was explicitly handed over — to the wrong hands, in a frozen contract.

**Reachability / blast radius.** Exactly the attacker the whole `seal-checkpoint`/`seal-corpus` family is built
against and the one `24SPILL-P25` established as real: **write access to the mission's RAM scratch while the
mission is live** — no mission key, no DEK, no decryption, no Go. It is strictly *cheaper* than the attacks
those units now refuse, because it needs no consistency work: one statement, and the box stays up.
- **Breaks:** `docs/00` §2 *"grounded in the onboard corpus, cited to the source"* — the grounding is
  attacker-selected; and `docs/00` §3 *"the system reports its own truth"* — the box holds three chunks, serves
  two, and says nothing.
- **Honest bound, and it is a real one:** the attacker **cannot** change any chunk's text, provenance or
  locator — those are read from the attested table through the join, and `24SPILL-P28`'s fix genuinely closed
  that. So this is **suppression and selection, never forgery**: the box cannot be made to quote a sentence
  nobody ingested. The field failure it produces is a confident, correctly-cited answer built on the wrong
  document, or a "not in the corpus" over a corpus that contains it.
- Fixable-by-nobody-noticing: an operator has no signal at all. There is no error, no log line, no verdict.

**The shape of the fix, as a property for the reviewer to gate — not code.**

- **P-a. The attestation must cover what the citing path consults, not only what it returns.** For a mission
  whose corpus was promoted through the product's own route and whose **index alone** is then edited by a
  process holding no mission key: after a normal seal and a normal reopen, either the reopen refuses, or the
  chunks the citing path serves are the chunks the attested corpus contains. The arm must attack `corpus_fts`
  **and nothing else** — that is the axis, and it is the one act none of `G-COR-a`…`-d` performs.
- **P-b. And the box's two retrieval arms must not be able to disagree in silence.** The measurement above is
  `3` from the fallback arm and `2` from the lexical arm in the same open store; whichever way a fix goes
  (attest the index, rebuild it from the attested table at promotion, or compare the arms), **a divergence
  between the attested extent and what the citing path can reach must reach an operator.** A verdict computed
  and not published is `24REC-P4`; a verdict never computed is this.
- **P-c. And the residual must be re-routed before it is re-stated.** `gates/L2.2` does not own the funnel and
  `gates/L2.5` has no at-rest arm. Whatever unit takes P-a, `gates/seal-corpus` §5's sentence naming `L2.2`
  should not survive unchanged into another round — it is the reason this went a full acceptance cycle with
  both the reviewer and the builder having written it down.
- **Note for whoever takes it:** a fix that rebuilds the FTS index from the attested table at open is the
  cheapest green and it is defensible here (unlike the seal-time digest §3.1 forbids, the attested table is
  itself checked before it would be used) — but it must not be assumed: `H-b68-3` already records the
  attestation as O(corpus) at every boot, and a rebuild is a second full pass.

---

## §2 What I could NOT break — recorded so the next prover does not re-run it blind

- **C1 — `24SPILL-P28`'s fix, on its own axis.** Attested-table `UPDATE`, library level and boot level. Refuses
  both ways. Caught by the digest with the count unmoved (3 vs 3).
- **C2 — `24SPILL-P29`'s repair, over a corpus-bearing mission** (the seam its own arms do not cover). Exactly
  one act line, self-contained, runs from a foreign cwd with no stdin, exits 0; record **and** corpus survive.
- **C3 — the corpus refusal names no repair act.** 0 `SC-REPAIR-ACT:` lines, which is correct: the act cannot
  fix that state. `RepairableCommitment` is the discriminator and it declines.
- **C4 — the digest's coverage of the attested tables is complete.** Read against the schema
  (`store.go:288-319`): every column of `corpus_chunk` and of `corpus_chunk_source`, plus the `rowid`, is
  folded, length-prefixed, with row and table delimiters, ordered by primary key. I looked for a column the
  citing path reads and the digest does not, and there is none. The rowid inclusion specifically defeats the
  permutation attack the builder called out in §1.
- **C5 — `H-b68-2` is real, and its consequence is stated CORRECTLY** (unlike `H-b65-10`, which pass 98 had to
  invert). Measured at the delivery surface: the corpus refusal's `RECOVERY` paragraph names removing the store
  and the commitment, and says in its own text that this *"also discards this mission's RECORD, which was not
  what was damaged"*. **Not filed as a finding** — it is disclosed with the right consequence and already
  handed to the REVIEWER lane in the builder's `HOLES`. This is prover confirmation, not a new row.
- **C6 — `TestG13m_GroundingIsNotASingleDraw` is RED and it is NOT a regression.** Found red in the clone
  under `-tags 'gate livegate'` (37.92s), and the differential in the **real repo** is red too (38.23s) — then
  found recorded in `AUDIT-LOG.md:2966` as the committed-RED gate `H-r38-4`. Checked before filing; not a
  finding.
- **C7 — the `A04` red is the builder's hand-back, not new.** `gates/antipattern` fails on A03 **and** A04;
  A03's ledger is **14, unmoved** (`TestA03Ledger_TheStandingSetIsFrozen` passes), and A04 is
  `scripts/mutants.sh:1914`, already handed back as `H-b68-7`.

---

## §3 TRIPWIRES — all five checked; none defeated this pass

| Tripwire | Verdict | How |
|---|---|---|
| **The seal fails closed** | ✅ **GREEN, independently** | Boot level, shipped binary, 4/4 single acts: byte-flip @30000, truncate to 100 B, unlink, wrong key ⇒ **all `DID NOT SERVE (exit status 1)`**. Plus the corpus tamper refusing (§0). `L2.3`, `seal-absence`, `seal-checkpoint`, `seal-generation`, `seal-repair`, `seal-corpus`, `rest-plaintext` all `ok`. |
| **The sandbox denies network** | ✅ **GREEN, BY ENFORCEMENT** | `TestG12a_NetworkDeniedByEnforcement` **PASS**, 10/10 `gates/L1.2` arms under `-tags 'gate livegate'`, real `sandbox-exec`. ⚠️ **See §4 — a plain sweep runs 1 of those 10.** |
| **Provenance never launders** | ⚠️ **gate-confirmed only** | `artefact-attestation ok 2.800s`, `artefact-binding ok 3.125s`. Last independently falsified pass 91, re-run pass 95. Reachable; deferred this pass to fund §1. |
| **The record is append-only** | ✅ **holds; second consecutive pass not defeated** | `record-wiring ok 19.726s`, `L2.2 ok`. `24SPILL-P27`'s rollback route closed at pass 98; `24SPILL-P28`'s corpus route measured closed here. `24SPILL-P30` is **not** an append-only defect — it touches no record and forges no chunk. Residual remains the coherent whole-directory rollback (`H-b65-2`, hardware-bound). |
| **No unauthenticated file read on the loopback API** | ✅ **GREEN, independently** | Live box, 8 surfaces tokenless: `/v1/ask`, `/v1/report`, `/v1/transparency`, `/v1/compute`, `/v1/operator/zeroize` ⇒ **401**; `/v1/status` ⇒ 200 by design; two traversal spellings through `tag=` (raw and `%2f`-encoded) ⇒ **401**, **zero `root:` lines in any body**. |

---

## §4 Gate baseline, and one operational hazard worth a line

**Serial, `-p 1`, ONE invocation (`H-b60-12`), clean `/tmp` clone, probes in a separate module so the tree was
never dirtied: 70 `ok` / 1 `FAIL`.** The FAIL is `gates/antipattern` and both of its reds are known (C7).
`gates/D0 ok 299.813s`. The units under acceptance: **`seal-corpus ok 31.223s`, `seal-repair ok 75.016s`,
`seal-generation ok 32.187s`, `seal-checkpoint ok 20.715s`, `seal-absence ok 40.426s`, `scan-destination ok
0.548s`, `record-wiring ok 19.726s`.** `sh scripts/mutants.sh --exam-residue` **rc=0 in the REAL repo**
(r67's gotcha observed) — `H-b65-1` is clear.

⚠️ **`gates/L2.3` FAILED in the first sweep and PASSES alone** (`ok 26.728s`, re-run serially with nothing else
in flight). The cause was mine: a prover probe that mounts a RAM scratch collided with the suite's `hdiutil`
use. ⭐ **`H-b60-12` IS NOT ONLY ABOUT TWO GATE RUNS — A PROBE THAT MOUNTS A SCRATCH IS TREE-MUTATING IN THE
SAME WAY.** Recorded so the next prover serialises probes against the baseline rather than reading a
manufactured red as a regression.

⚠️ **`gates/L1.2` runs ONE of its ten arms in a plain `-tags gate` sweep** — `ok 0.298s`, and `-v` shows only
`TestG12g`. The other nine, **including `G12a`, the sandbox-denies-network tripwire**, are behind
`livegate`. `operational-gotchas` records this for `gates/L1.3` and not for `L1.2`. A baseline line reading
`ok gates/L1.2` is not the network tripwire being proven, and this pass proved it separately.

---

## §5 Probe classes run this pass (8; one new)

⭐ **ATTACK THE SHADOW, NOT THE TABLE — when a fix attests a structure, ask what DERIVED structure the product
actually reads through, and attack only that** (new — produced `24SPILL-P30`). An index, a cache, a
materialised view and a shadow table are all evidence the attestation does not cover and the consumer does not
distinguish from the thing attested.
- **Verify the residual's ROUTING, not only the residual** (the §5-hands-it-to-`L2.2` measurement) — pass 97's
  *verify the citation, not only the claim*, turned on an ownership claim rather than a document quote.
- **Run the attack the builder disclosed but did not execute** (`H-b68-4`), and ask whether the disclosure's
  BOUND is right — here it was measured to understate the effect.
- **Falsify the FIX before filing anything** — both fixes in the delta, first (§0).
- **Drive the delivery surface the arms do not reach** — library-level gate, boot-level probe, tamper landing on
  a live serving box.
- **Probe the SEAM between two units accepted in the same window** (the repair act over a corpus-bearing
  mission).
- **Ask whether a refusal names an act it must not name** (0 lines, correct).
- **Tripwires by enforcement, with the tags that actually run the arms.**

Findings rate did not fall: 1 finding, 1 new class, 7 cleared items, 25-commit delta — and the delta's two
fixes were both confirmed real, which is the expected shape when the loop is working.

⚠️ **Coverage: §4b's full intent pass NOT run** (slower cadence; pass 80 ran it last). **Its self-check WAS
run** — `docs/00` §2, §3 and §5 re-read FROM THE FILE before grading `24SPILL-P30`. Compressed summary and file
agreed; no prover self-drift. Note `24DOC-P1` remains open and is the reason to keep reading §3's tripwire
sentence from `PROMPT-PROVE.md` and not from the eleven sites that attribute it to `docs/00`.

⚠️ **Deliberately NOT re-run:** `G-COR-a`…`-d` and `G-REP-a`…`-e` on their own axes. Those are the loop's own
evidence and the prover agreeing with the loop is the failure this role exists to avoid; what was re-run is the
prover's own prior attack (pass 97 §2) and the axes no arm varies.

**Teardown:** `/tmp/p99`, `/tmp/p99pre`, `/tmp/p99probes`, all probe binaries, all probe run directories and
every `sc-p99*` scratch volume destroyed; no probe-spawned `scd` outlived the pass; the operator's `~` was
never written; the real repo carries only this file, one `OPEN-FINDINGS` row and one `AUDIT-LOG` entry.
