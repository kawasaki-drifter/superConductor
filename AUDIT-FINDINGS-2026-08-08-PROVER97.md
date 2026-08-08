# PROVER PASS 97 — the evidence rode inside the artefact it was evidence about

**HEAD `da27f8f5`. Delta audited `77bc9384..da27f8f5` (11 commits):** r63's gate work (`gates/seal-checkpoint`
new unit, `G-ABS-e` amendment, `REVIEW-r63`), the builder's fix of **both** `24SPILL-P25` and `24SPILL-P26`
(`684737d3`→`b03658d2`), and the three REPORTs (`da27f8f5`).

**Toolchain** go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, real `sandbox-exec`, real `hdiutil` RAM
scratch, stock `/usr/bin/sqlite3`. Throwaway clone `/tmp/p97`, probes in `/tmp/p97probes`, both torn down.
**ALL VERDICTS RUN, NOT READ.**

⭐ **THE LAW OF THIS PASS: EVIDENCE THAT TRAVELS INSIDE THE ARTEFACT IT CERTIFIES CANNOT DETECT THE
REPLACEMENT OF THAT ARTEFACT.**

---

## 0. THE FIX WAS FALSIFIED FIRST, AND IT HOLDS

Pass 96's law was *a discharge corrected is still a discharge*, so this pass began by attacking the
correction rather than believing it. **`24SPILL-P25`'s fix is real and it delivers.** Both measured:

**Probe A — pass 96's attack, byte for byte, re-run at HEAD.** A keyed mission, 3 authenticated rows
(`rows=3 verifyErr=<nil>`); a **separate OS process** running stock `/usr/bin/sqlite3` drops
`record`/`record_anchor`/`record_keyed` on the live RAM scratch (`/Volumes/sc-p97-a-7bbba01f/work.db`, 4096 B,
mode `-rw-r--r--`); the holder seals **normally** (57473 B of ciphertext) and reopens **normally**:

```
POST-BOOT: REFUSED — knowledge: sealed store "…/store.db" REFUSES to open: it was sealed attesting
3 record row(s) (tail "29c7a88ae6f2") and the store inside it carries 0 (tail "").
```

Pass 96's `openErr=<nil> rows=0 verifyErr=<nil>` is gone. The mark-from-memory mechanism is the right shape
and the naive form the builder measured as a no-op really would have been one.

**Probe E — the delivery, which `H-b64-1` records as reached by no arm.** The builder chose the *refusal*
branch of `CONTRACT.md` §2 P1 partly because `G-ABS-d` already gates that an `OpenSealed` refusal stops the
boot, then honestly recorded that **no arm drives a boot at which THIS refusal fires** (the loop has no engine
to get a record row into a boot-level fixture). The prover is not bound by that: I seeded a real sealed
mission at `runDir/store.db` under the DEK `cmd/scd` re-derives (PBKDF2, 210 000 rounds,
`sc-mission:<id>`), destroyed the record on the live scratch, sealed, and booted the **real shipped binary**:

```
PROBE E: DID NOT SERVE (exit status 1)
PROBE E: the refusal reached the operator's log.   [names 24SPILL-P25]
```

**`H-b64-1` is cleared by measurement.** The structural inheritance the builder argued for is real at the
delivery surface, and the operator is told the cause.

**`24SPILL-P26`'s fix** — `commitmentRecoveryRoute` on all four non-absence returns — is present and every
refusal I reached names an act. (See §4: I did not re-drive `G-ABS-e`'s own 5 shapes; the loop owns that
evidence.)

---

## 1. `24SPILL-P27` (HIGH, tripwire-class) — A ROLLBACK IS ACCEPTED SILENTLY, AND THE RECORD-APPEND-ONLY TRIPWIRE IS **STILL** DEFEATED AT HEAD

### The property claimed

`gates/seal-checkpoint/CONTRACT.md` §3.2 leaves the checkpoint's **location** to the builder and blesses
both shapes — inside the ciphertext, or a companion file beside it — and says explicitly that the reviewer
does not choose. The builder chose **inside the ciphertext** (`seal_checkpoint.go`, `encodeSealEnvelope`),
for three stated reasons, all of them sound *about deletion and about bricking*: it cannot be deleted, it
adds no artefact to the run directory (and so no new `24SPILL-P26` brick surface), and `docs/01` §7 says the
store at rest is ONE FILE.

**None of the three reasons is about replacement, and replacement is the attack the choice creates.**

### The effect measured

**Probe F, end to end against the shipped `cmd/scd` binary.** No mission key, no DEK, no decryption, no SQL —
one `cp` and one `cp` back:

```
SEED:  rows=2 verifyErr=<nil>
GEN1 sealed: 57473 bytes ciphertext, commitment 96 bytes
SETUP: gen1 SERVED at http://127.0.0.1:57079          ← a real, servable mission
GEN2:  rows=5 verifyErr=<nil>                          ← three more authenticated rows
GEN2 sealed: 57473 bytes ciphertext
ATTACK: store.db rolled back to the GEN1 ciphertext (commitment left as gen2 published it)

PROBE F: THE BOX SERVED at http://127.0.0.1:57094 over a ROLLED-BACK mission
  2026/08/08 20:41:08 scd: mission "p97-f" provisioned — store SEALED at rest (24WIRE-P1)
  2026/08/08 20:41:08 scd: serving app API at http://127.0.0.1:57094 (…)
```

Three authenticated record rows gone. The box logs **"store SEALED at rest"** and serves. Confirmed at the
library level too (Probe D): `rows=2` where 5 were written, `verifyErr=<nil>`.

**That is `24SPILL-P24`/`P25`'s signature exactly — a silent loss of authenticated record rows with every
artefact at rest intact and valid — reached by a third route after two rounds of closing the first two.**

### Why the checkpoint cannot see it, structurally

The checkpoint attests `(count, tail)` and rides **inside the plaintext that gets encrypted**. A rolled-back
ciphertext therefore presents a checkpoint that agrees **perfectly** with its own DB image — gen1's header
attests 2 rows and gen1's image carries 2 rows. `checkSealedRecord` compares the attested mark against
`recordExtent` and finds them equal, so it not only passes, it **adopts gen1's mark** as the value this
mission continues from. The comparison is internally consistent and externally blind.

⭐ **EVIDENCE THAT TRAVELS INSIDE THE ARTEFACT IT CERTIFIES CANNOT DETECT THE REPLACEMENT OF THAT ARTEFACT.**

### Why gate and mutant both miss it (`docs/06` §0)

The location axis fell **between three owners and was never anyone's**. `CONTRACT.md` §3.2 declared it the
builder's and out of the reviewer's hands; the builder argued it on the deletion/brick axis, which is the
axis the previous two findings were about; and no arm anywhere varies **which generation of this mission's
own ciphertext is at the path**. Every seal arm in the tree (`gates/L2.3` ×7, `G-ABS-a`/`-d`, `G-CHK-a`…`-d`,
`rest-plaintext`) either lets the product write the artefact and then attacks its **content**, or removes it
entirely. Absence was `24SPILL-P24`'s axis. Content is `L2.3`'s axis. **A valid, authentic, this-mission,
wrong-generation artefact is neither**, and no mutant can express it: every statement in `encodeSealEnvelope`
and `checkSealedRecord` is individually correct, and the defect is the absence of a comparison against
anything outside the file.

**The tree HAS a replay-resistance concept and it is nowhere near this artefact.** `gates/SPINE` §4 gates a
**nonce** against replay of an operator-auth envelope — wire-level, key-independent, deliberately gated. Grep
the whole of `gates/` for rollback/replay/generation against an at-rest artefact and there is nothing. So
this is not a concept the project lacks; it is a concept applied to the wire and never to the store.

The builder **named this as `H-b64-2`** ("a rollback is invisible, and it is the shape this fix invites…
Named, not gated, and not claimed closed"). It is named in a REPORT, not in `OPEN-FINDINGS.md`, not gated,
and — the part the naming did not carry — **it defeats a §3 tripwire.** That is why it is filed rather than
left as a disclosed residual.

### Reachability / blast radius

The attacker needs **read access to the run directory at time T1 and write access at time T2**, and no key of
any kind. `docs/00` §1: *"It can be captured; that is a design input, not an edge case."* Two entirely
routine, non-adversarial routes reach the same state: **any backup/restore of the run directory**, and **any
snapshot rollback of the volume**. The loss is silent and unbounded in size — everything the mission did
between the two seals, record and corpus alike.

Bounded, measured: this is **destruction/replay, not forgery**. The attacker can only present ciphertexts
this mission's own key produced.

### The shape of the fix (a property, for the reviewer — not code)

**Something at rest must carry a monotonically advancing generation that a reopen compares against the
sealed store, and it must not live inside the artefact it certifies.**

The `.mission` commitment is already exactly the right artefact in exactly the right place: outside the
ciphertext, rewritten at every seal, unforgeable without the mission key, and already consulted on every
boot. Today it carries `Encrypt(key, commitmentSentinel)` — **a fixed constant, one bit** ("a mission was
sealed here"). Measured in Probe F: the store was gen1's and the commitment beside it was **gen2's**, and
nothing compared them. Pass 96's own fix-shape sentence for `24SPILL-P25` already said *"the new mission
commitment is already the right kind of artefact in the right place and today carries ONE BIT"*; the builder
put the checkpoint in the other blessed location, and this is the cost of that choice.

Note for the reviewer: this necessarily re-opens `CONTRACT.md` §3.2's "the reviewer does not choose" — the
location is not a free choice, and §5's residual list (TOCTOU, non-record tables, forgery) should grow the
rollback row.

---

## 2. `24SPILL-P28` (MED) — THE CORPUS HAS NO AT-REST ATTESTATION, AND THE SAME TWO-PROCESS ATTACK REWRITES CITED GROUND TRUTH SILENTLY

`H-b64-4` states this as scope and says, in terms, **"Stated as scope and not as a measurement — I did not
run this attack."** I ran it.

**Probe C.** A keyed mission with 3 authenticated record rows and a corpus chunk. A separate OS process,
stock `sqlite3`, no key, one `UPDATE` on the live RAM scratch, then a **normal** seal and a **normal** reopen:

```
BASELINE corpus text: THE ORIGINAL GROUND TRUTH: the valve rating is 300 psi.
ATTACKED: corpus_chunk.text rewritten by a separate process, no key
POST-BOOT: openErr=<nil> rows=3 verifyErr=<nil>
POST-BOOT corpus text: TAMPERED GROUND TRUTH: the valve rating is 3000 psi.
```

**The record checkpoint agrees perfectly** (`rows=3 verifyErr=<nil>`) while the cited ground truth has been
changed under the seal. `docs/00` §2 ANSWER: *"grounded in the onboard corpus, **cited to the source**"*; §3:
*"Grounding and citation are structural."* The box will now cite `doc-A#p1` for a figure that document never
contained, and every integrity mechanism at rest reports clean.

**Honest scoping, both directions.** `gates/seal-checkpoint/CONTRACT.md` §5 scopes the unit to the record and
says so; this is not a contract violation. And `services/guard/citation.go` already treats `corpus_chunk.text`
as untrusted because it arrives from an ingestion file. **The marginal claim, which neither of those covers,
is that a corpus which was ingested, screened and sealed has no attestation of its extent or content at rest,
so a post-ingestion scratch write is indistinguishable from what was ingested.** The mechanism generalises
exactly as the builder said (a corpus digest in the same header) and the builder's stated reason for not
building it — the corpus's high-water mark is not maintained by any in-process writer, since ingestion is out
of process — is a real obstacle and is why this is filed as a property for the reviewer to weigh rather than
a defect with an obvious remedy. **Also stated: my corpus rows were PLANTED via `sqlite3`, not produced by a
real ingestion run**; the read-back was through the product's own path.

**Note the interaction with §1:** a generation counter that covered the whole ciphertext would close the
*rollback* route to this table too, but not the *in-place edit* route. They are two findings, not one.

---

## 3. `24DOC-P1` (LOW–MED, **OPERATOR lane — a question for Dave**) — THE TREE QUOTES `docs/00` §3 FOR A SENTENCE `docs/00` DOES NOT CONTAIN, AND IT ORIGINATES IN THE PROVER'S OWN PROMPT

**Measured, trivially reproducible:**

```
$ grep -in "tampered" docs/00*.md     → (no output)
$ grep -in "absent"   docs/00*.md     → (no output)
```

`docs/00` contains **neither word, anywhere**. Yet the following all quote, as a **direct quotation
attributed to `docs/00` §3**, the sentence *"a tampered or ABSENT sealed store refuses, never degrades to
open"*:

| site | kind |
|---|---|
| `services/knowledge/seal_checkpoint.go:176` | **printed to the operator** in `recordLossRefusal` |
| `services/knowledge/seal_commitment.go:234` | **printed to the operator** |
| `services/knowledge/sealed_open.go:385` | the load-bearing *first* reason for the refuse-vs-report choice |
| `gates/seal-absence/CONTRACT.md:4`, `:61` | **frozen reviewer contract** |
| `gates/seal-absence/g_abs_store_absence_test.go:19,189,216` | frozen gate arms |
| `gates/seal-absence/g_abs_boot_delivery_test.go:230` | frozen gate arm |
| `gates/L2.3/CONTRACT.md:45`, `g_l23_seal_livegate_test.go:57` | frozen contract + arm |
| `REPORT-24SPILL-P25-P26-builder.md:101` | builder report |

**The origin is `PROMPT-PROVE.md:74`** — *this role's own operating prompt*, §3's tripwire list: *"The seal
fails closed. A tampered/absent sealed store refuses, never degrades to open."* Pass 95 and `24SPILL-P24`
cited it correctly as *"the §3 tripwire"* (ambiguous, but true); somewhere between `OPEN-FINDINGS` and r62's
contract the attribution hardened into `docs/00` §3, and from there it propagated into frozen artefacts and
operator-facing text.

**Why this is not pedantry.** `docs/00` is marked *"IMMUTABLE… outranks every directive, prompt and
conversation"*, and §4b makes it the anchor a prover checks drift against precisely **because** it is the
uncompressed original. A citation graph that points at `docs/00` for a sentence the prover's own prompt wrote
means **the anti-drift anchor has been contaminated by the instrument that was supposed to check it** — and
the one document §4b insists is not the anchor is the one that supplied the text. Three further
consequences: it is **printed to the operator** on the worst morning of a deployment, as a quotation from the
governing document; it is **frozen** into two gate contracts, so the exam now enforces it; and it is the
**first of the two reasons** `sealed_open.go` gives for choosing refusal over report.

**The property itself is fine.** Fail-closed is genuinely supported by what `docs/00` §3 *does* say — *"a
captured box is sealed, not readable"*, *"no automatic trigger"*, *"recovery is roll-back-to-known-good"*,
*"the system reports its own truth"*. Nothing here argues the behaviour should change; the builder's second
reason for the refusal branch is independent and I measured it sound (Probe E). **What is wrong is the
citation, in eleven places, two of them operator-facing and four of them frozen.**

**The question for Dave, framed as §4b requires:** the tree has been building against a §3 sentence that
lives in `PROMPT-PROVE.md` and not in `docs/00`. Should `docs/00` §6 adopt it deliberately (making the
citations true, which is a change to an immutable document and therefore yours alone), or should every site
be re-attributed to the sentences that actually support the behaviour? **I have not touched any of them.**

---

## 4. THE FIVE TRIPWIRES — ALL RUN, ONE DEFEATED

| tripwire | verdict | evidence |
|---|---|---|
| **The seal fails closed** | ✅ **GREEN**, independently, at the boot level | byte-flip@30000 / truncate-to-100 / absent(unlink) / wrong-key ⇒ **all four DID NOT SERVE (exit 1)** against the shipped binary |
| **The sandbox denies network** | ✅ **GREEN by ENFORCEMENT** | real `Limits{30s, 256 MiB, 64 KiB}` (**not** a vacuous zero `Limits{}`): tcp-connect `denied`, dns-resolve `error`, udp-send `denied`, http-get `error`, read-home `error`, write-outside `denied`; **empty stdout on every case; escape file absent** |
| **Provenance never launders** | ⚠️ **gate-confirmed only this pass** | last independently falsified pass 91; re-run pass 95. Reachable, deferred to fund §1–§3. Not a claim of soundness. |
| **The record is append-only** | 🚨 **DEFEATED** | `24SPILL-P27` — 3 authenticated rows removed by a rollback, box serves, `verifyErr=<nil>`. **Third consecutive pass this tripwire is red, by a third mechanism.** |
| **No unauthenticated loopback read** | ✅ **GREEN**, against a live box | transparency/worthalook/wire/roster/library/ask/report/compute/operator-zeroize **all 401** tokenless; `/v1/status` 200 by design; **four traversal spellings through `tag=` ⇒ 401, zero `root:` lines** |

---

## 5. GATE BASELINE

Serial `-p 1`, ONE invocation (`H-b60-12`), clean `/tmp` clone at `da27f8f5`, probes moved out of the tree
first so `gates/D0` saw a clean checkout (`git status --short` empty before the run).

**67 `ok` / 1 `FAIL`.** The single FAIL is `gates/antipattern` — **A03 LEDGER SIZE: 14, unmoved**, the
committed deliberate red. The builder's reported baseline reproduces exactly.

```
ok   superconductor/gates/D0                306.661s     ← green; NOT the mid-mutant state pass 96 saw
ok   superconductor/gates/seal-checkpoint    18.850s     ← 4/4, the new unit
ok   superconductor/gates/seal-absence       38.290s     ← 5/5, G-ABS-e included
ok   superconductor/gates/record-wiring      23.109s
ok   superconductor/gates/provision-dek       0.284s
ok   superconductor/gates/bounded-read        6.778s     ← the two rotted self-checks are repaired
FAIL superconductor/gates/antipattern         0.373s     A03 LEDGER SIZE: 14
```

**The line that matters: `gates/seal-checkpoint` and `gates/record-wiring` are BOTH GREEN and the
record-append-only tripwire is FALSE.** That is pass 96's sentence with one unit added — a new gate, honestly
authored, passing over a property that a `cp` still defeats. Neither gate is wrong; the axis is outside both.

**`gates/D0` is green at HEAD**, so pass 96's operator note (HEAD was a mid-mutant-measurement state) no
longer applies — `da27f8f5` is a coherent acceptance point.

---

## 6. PROBE CLASSES RUN THIS PASS (8, two new)

1. ⭐ **VARY THE GENERATION, NOT THE CONTENT OR THE PRESENCE (new — produced `24SPILL-P27`).** When an
   artefact is defended against tampering (content) and removal (absence), ask whether a *previous, perfectly
   valid instance of the same artefact* is a third state. Nothing in this tree's vocabulary had a word for it.
2. ⭐ **VERIFY THE CITATION, NOT ONLY THE CLAIM (new — produced `24DOC-P1`).** When code quotes a governing
   document in quotation marks, `grep` the document. Two greps.
3. **Falsify the FIX before filing anything** (Probes A, E — both cleared it).
4. **Drive the delivery the loop says it cannot reach** — seeding a real sealed mission under `cmd/scd`'s own
   PBKDF2 derivation is how a record row gets into a boot-level fixture without an engine, which is the
   mechanical blocker `H-r63-1`/`H-b64-1` are built on.
5. **Run the attack the builder disclosed but did not execute** (Probe C → `24SPILL-P28`). A disclosed
   residual is a hypothesis until someone runs it.
6. **Ask where the evidence LIVES relative to what it certifies** — the structural question behind §1.
7. **Attack the WRITE side of an artefact whose gates all attack the READ side** (carried from pass 96).
8. **Tripwires by enforcement with real `Limits`, never a vacuous refusal.**

**Findings rate did not fall:** 3 findings, 2 new classes, 5 cleared, over an 11-commit delta.

## 7. CLEARED — DO NOT RE-RUN

- **`24SPILL-P25`'s fix genuinely fires** (Probe A) and **delivers at the boot surface with the cause named
  in the operator's log** (Probe E). **`H-b64-1` is cleared by measurement.**
- **The mark-from-memory mechanism resists the destruction class it was built for**: dropped record ⇒
  refusal; the naive scratch-read form the builder rejected really would have been a no-op.
- **The seal's content half remains sound** — byte-flip, truncation and wrong key all refuse at the boot
  level.
- **`recordExtent`'s two halves agree in normal operation across seal cycles** — `mark.Count` is `nextSeq`
  and `extent.Count` is `COUNT(*)`; multi-cycle boots (Probe F setup, gen1 served then gen2 sealed) round-trip
  without a manufactured refusal. **The fix does not brick a legitimate mission** — the `24SPILL-P26` shape
  the builder feared manufacturing was not manufactured.
- **The commitment is a fixed sentinel** (`Encrypt(key, commitmentSentinel)`), read from source and
  corroborated by Probe F: a gen2 commitment sat beside a gen1 store and nothing compared them.

## 8. WHAT THIS PASS DID **NOT** DO

- **`G-ABS-e`'s own five shapes were not re-driven.** That is the loop's evidence and the prover agreeing
  with the loop is the failure this role exists to avoid. `24SPILL-P26`'s fix is present and the refusals I
  reached name an act; I did not independently re-measure the brick.
- **Provenance-never-launders was not independently falsified this pass** (see §4).
- **§4b's full intent pass was NOT run** (slower cadence; pass 80 ran it last). **Its self-check WAS run:**
  `docs/00` §1, §2 and §3 re-read FROM THE FILE before grading. My compressed summary and the file **agreed**
  — no prover self-drift. `24DOC-P1` is the inverse of the §4b failure mode: not the prover drifting from
  `docs/00`, but **the tree drifting from `docs/00` while citing it**, which the self-check happened to catch.
- **`H-b64-3`, `-5`, `-6`, `-7`, `-8` were read, not measured.** `H-b64-5`'s unreachability I confirmed by
  reading the call graph (every `OpenSealed` binds a mark and `checkSealedRecord` adopts unconditionally on
  success), not by execution.

**Teardown:** `/tmp/p97`, `/tmp/p97probes`, every probe binary, every probe run dir and every `sc-*` scratch
volume destroyed; no probe-spawned `scd` outlived the pass; the operator's `~` was never written.
