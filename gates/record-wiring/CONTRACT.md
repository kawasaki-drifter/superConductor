# `gates/record-wiring` — the record has a PRODUCTION WRITER and a PRODUCTION VERIFIER: the frozen contract

*Reviewer-authored FIRST, against `OPEN-FINDINGS.md:220` (`24REC-P4`, HIGH) and `:221` (`24REC-P5`, HIGH),
before any producer or any verify call exists. The row itself routes fix properties 2–4 (`24REC-P4`) and
fix property 2 (`24REC-P5`) to the REVIEWER lane; this is that work.*

*This unit is not a `docs/02` deliverable and is not a `BUILD-QUEUE` unit. It is a findings-driven gate over
already-built units (`docs/02` L2.2 the record, L5.4 the transparency log, L5.2 the verbs), authored because
two HIGH rows say in their own text that the gate is the reviewer's half. `PROMPT-REVIEW.md` §1: an `OPEN`
row whose lane is REVIEWER is treated exactly like a frontier unit.*

---

## 0. WHY THIS UNIT EXISTS AND WHY IT IS NOT IN `gates/L2.2`

`gates/L2.2` owns the record's MECHANISM and it is accepted and mutant-certified. Nothing in it is wrong.
Both findings are about the same thing and it is not the mechanism:

> **Every observer of the record's properties is also the record's only writer, and the verifier's only
> caller.** Eight `.Append(` sites across seven gate files in four units seed the rows whose tamper-evidence
> they then prove; `G-L2.2h`/`G-L2.2i`/`G-REOPEN-e`/`G-REOPEN-g` construct a `Store` and call
> `s.VerifyRecord(ctx)` themselves. Every one of those gates proves the mechanism's LOGIC and is
> **structurally incapable** of seeing whether the PRODUCT ever invokes it.

Putting these assertions inside `gates/L2.2` would put them in the same package as the harness that supplies
the effect, which is the shape being gated against. **This unit may not construct a `knowledge.Store`, may
not call `Append`, and may not call `VerifyRecord`.** It observes the shipped product only: the binary the
linker produced, and the two authenticated operator surfaces `docs/07` §3 defines. That prohibition is the
contract's first frozen clause and it is what makes the rest mean anything.

## 2. What the docs require (quoted, not restated)

- `docs/01` §"The record": *"**The record** — what the system has done — Every question, answer, citation
  set, computation and report — timestamped, provenanced, carrying the model + tier + prompt version that
  produced it. **Append-only.**"* and *"**The record is the memory and the audit trail at once.**"*
- `docs/07` §3: `GET /v1/transparency` → *"ordered array of envelopes (§4 shape). Read-only."*
- `docs/01` §2.4 / `docs/02` L5.2: `GET /v1/worthalook` is the pulled Tier-2 attention list, drawn from the
  record.
- `services/knowledge/store.go` schema comment (frozen at L2.2 acceptance): *"raw DML (UPDATE/DELETE) is
  refused; **raw DDL is DETECTED by `VerifyRecord`** — the hash chain (middle edits) + the out-of-table
  anchor (wipe/tail-truncation) … not prevented."* **`DETECTED` is a claim about the product, not about a
  function.** Nothing in the tree executes it as one.

## 3. The frozen assertions

| id | assertion |
|---|---|
| **G-REC-a** | **The PRODUCT writes the record.** Drive N completed operations through the real binary over the wire; `GET /v1/transparency` then carries exactly N more rows than before, and the row set is CONTENT-CORRELATED to what was served — the answer that carried a distinguishing claim is the one row that carries it. `GET /v1/worthalook` is non-empty and every surfaced entry carries a non-empty `id` and `why`. The row-shape assertion of `docs/07` §3 is REACHED, on rows the product wrote. |
| **G-REC-b** | **The shipped PRODUCTION binaries contain the writer and the verifier.** Built from a clean clone with **no** `gate` tag and `-gcflags='all=-l'` (inlining off, so absence means unreachable-from-`main`), `go tool nm` finds `knowledge.(*Store).Append` and `knowledge.(*Store).VerifyRecord` in at least one shipped binary. Anti-vacuity: a KNOWN-ALIVE control symbol in the same package must be found first, or the gate is INCONCLUSIVE and never passes. |
| **G-REC-c** | **The PRODUCT verifies the record.** Two verbs are driven and served, so the record is one the PRODUCT wrote; the appliance is stopped and a raw-SQL FORGERY is inserted into `record` — a plausible answer envelope, **competently chained onto the product's own tail** (valid `prev_hash`, valid `row_hash`; `chainRow` is unkeyed, so this needs no product secret). On the next boot the forged entry is **not served** by `/v1/transparency` or `/v1/worthalook` — the appliance either refuses to serve at all (naming the record in its own log) or serves without it. Both halves: an untampered stop/start of the same store must first serve back **the same rows the product wrote**, so a red can only mean the forgery survived — and that arm is itself the writer→verifier seam (`Append`'s anchor read by `VerifyRecord` on a later boot). |
| **G-REC-e** | **A tamper the PRODUCT HAS ALREADY DETECTED is PUBLISHED, not handed back to one client.** Same competently-chained forgery, inserted while the appliance is RUNNING; one ordinary `/v1/ask` then meets it and the write path refuses. **Without rebooting**: the two record-serving surfaces do not serve the forgery as fact, and the operator's log (`.run/scd.log`, the only channel on a box with no terminal) carries the verdict. Plus the half that makes those mean something: on an UNTAMPERED appliance a client that hangs up mid-stream must fault nothing — not the surfaces, not the verbs, not the log. G-REC-d and G-REC-e differ in exactly one axis: whether the box reboots before the read. Authored RED against a live defect (`24REC-P8`), measured RED at `7d5b4737` with arm 1 green. |
| **G-REC-d** | **The PRODUCT'S OWN WRITER does not launder a forgery the verifier would have caught.** Same competently-chained forgery, inserted **while the appliance is RUNNING**, and then **one ordinary `/v1/ask` is served between the tamper and the read**. On the next boot the forged entry is still not served as fact. G-REC-c and G-REC-d differ in exactly one axis — whether a verb ran in between — and G-REC-c is therefore G-REC-d's control. Authored RED against a live defect (`24REC-P6`), satisfiability proven against a candidate fix before landing. |
| **G-REC-f** | **The set of tampers the WRITE PATH publishes must not be a proper subset of the set the BOOT-TIME VERIFIER detects.** Same live scenario as G-REC-e — running box, no reboot, one ordinary answer served between the tamper and the read — with exactly ONE axis changed: the tamper is an **in-place edit of a NON-TAIL row's answer text**, not an appended forgery. The row keeps its authentic id, time, kind, class, producer, tier and `prompt_version`; only what the appliance is recorded as having SAID changes. Three arms: (1) the CONTROL, the target row's own answer text is served by `/v1/transparency` BEFORE the edit, so "the marker is not served" cannot be satisfied by a surface that never served that row's body; (2) after the edit and one served answer, WITHOUT REBOOTING, neither record-serving surface serves the edited answer as fact and the operator's log carries the verdict; (3) the PREMISE, measured not assumed — after a restart the appliance DOES refuse, which is what makes arm 2 a SUBSET failure rather than a blind spot in both detectors. The helper asserts the record's count, tail `row_hash` and `MAX(seq)` are UNCHANGED by the edit: those three ARE `anchorAgreementTx`'s comparison, and an edit that moved one would be G-REC-e's class wearing this gate's clothes. Authored RED against a live defect (`24REC-P9`, HIGH); measured RED at `2224ab8b` with arm 1 and arm 3 both green (running box: `/v1/transparency` 200 serving the edited answer, log delta names no verdict; after restart: both surfaces 503). |

### 3.1 What each assertion CANNOT see — stated here, not discovered later

- **G-REC-b cannot see whether the symbol is CALLED**, only that it is reachable from `main`. A dead
  reference satisfies it. That is deliberate and it is why it is not alone: G-REC-a and G-REC-c are the
  behavioural halves. G-REC-b's job is the one thing they cannot do — they run against
  `SCD_BUILD_TAGS=gate`, so a writer or verifier wired **only** into the fixture build would pass both.
  Presence in the *production* link is what refuses that.
- **G-REC-a's content correlation is content-identity, not id-identity.** Two byte-identical answers in one
  session stay indistinguishable (`H-p75-1`(ii)). The gate chooses questions for which that does not arise;
  it is NOT a general field correlator. `Query` returns **NEWEST-FIRST**, so the gate matches on content and
  never on order — the prover scored 0/2 pairing positionally and said so.
- **G-REC-c cannot distinguish WHICH production path refused** (store-open, boot, per-read, an operator
  verb). It is deliberately silent on that: `24REC-P5` names it a design fork and *"not the prover's"* — nor
  the reviewer's. It observes only the effect the fork exists to produce.
- ~~**G-REC-d says nothing about what the RUNNING box serves between a forgery and its next attestation.**
  `recordFault` was published before the forged row existed, and catching it inside that window needs
  per-read verification — one of `24REC-P5`'s four open forks, and one the builder rejected on a measured
  cost argument. G-REC-d asserts only that the forgery is never **attested**: that the NEXT BOOT still
  refuses it. Gating the window would pin a fork the docs do not pin, which is the reviewer writing the
  product.~~ **NARROWED at acceptance — the exemption above was TRUE WHEN WRITTEN AND FALSE BY THE TIME IT
  WAS READ, and it is the reviewer's error** (`24REC-P8`, HIGH). Its load-bearing clause was *"catching it
  inside that window needs per-read verification"*. The `24REC-P6` fix landed in the same round and made
  that false: `anchorAgreementTx` performs a cheap structural tamper detection on **every** append, at a
  cost already shipped, so the window closes with **no chain walk, no per-read verification and no design
  fork** — the verdict is already computed and already in a variable. The prover then measured exactly that:
  the write path refuses, names the tamper in one precise sentence, and both surfaces answer **200 with the
  forgery** until the next reboot. **G-REC-d's limit is now only this**: it does not say which *mechanism*
  publishes, and it does not read the running box at all — that is G-REC-e's arm 2, and G-REC-e's arm 3
  reads the log. **A gate's non-assertion rests on a justification, and nothing in this loop re-examined
  that justification after a fix changed its premise.** The cost is measurable and is not hypothetical: the
  builder CONSIDERED building this (`H-b46-3`), and its first stated reason for not building it was this
  paragraph.
- **G-REC-e does not pin WHERE the verdict is published**, nor what the surfaces do instead (503 and
  200-without-the-forgery are both accepted, as in G-REC-c/d), nor whether `/v1/status` moves — `24REC-Q1`
  asks the operator what a record fault's intended blast radius is, and closing that by writing an assertion
  is the reviewer deciding an operator question.
- **G-REC-e's arm 1 establishes that a hang-up does not fault the box; it does NOT establish that a hang-up
  reaches the writer at all.** It is a control in the *green* direction — it can only ever red — so a fix
  that publishes on every write-path error reds it, but a fix that happens never to see a cancelled context
  on this path leaves it green without having been tested. The stronger form is `H-b46-1`'s (the builder's):
  a sentinel error, so that ONLY the disagreement refusal publishes. Recorded as a hole, not claimed as
  coverage.
- **None of the four says anything about the BLOCKED or ERRORED paths** (§5 F1/F2). They drive only
  operations that completed and were served.
- **G-REC-a1 permits a `question` row and requires none.** Its equality is over the kinds the driven
  operations produce; F5 stays a fork (see §5, amended).

- ~~**G-REC-f cannot see `/v1/worthalook` at all for this class, and that is a real narrowing.** Its
  discriminator is the edited answer TEXT, because the row's id, time and producer are AUTHENTIC — the
  attack is what the appliance is recorded as having SAID, so there is no fabricated identifier to look
  for. `/v1/worthalook` was measured answering 200 without the marker in its body while
  `/v1/transparency` served it, so the arm reds on `/v1/transparency` alone.~~ **CORRECTED at acceptance
  (`H-b48-2`, the builder's, and it is right): this describes the PRE-FIX world in the GREEN direction.**
  The RED direction is unchanged and the narrowing was true when written — a surface that answers 200
  without the marker cannot fail the `edited` test. What changed is that the fix routes both surfaces
  through one refusal, so under it `/v1/worthalook` answers **503 in the same run** and the arm reads
  **both** surfaces, which the acceptance run measured (`REPORT-24REC-P9` §4, and again in this round's
  three mutant applications). So the honest statement is: *the arm's RED can only ever come from
  `/v1/transparency`; its GREEN now covers both.* **This is the r45 law paid a second time in two rounds —
  a gate's non-assertion rests on a justification, and nothing re-examines that justification after a fix
  changes its premise.** It was caught here only because the builder read its own fix against this
  paragraph and said so. Whether worthalook LISTS the tampered entry by its genuine id is still not asked;
  a gate for that needs a per-surface identity the reviewer does not have without pinning the surface's
  shape.
- **G-REC-f does not pin the MECHANISM, and `24REC-P9` is explicit that the cost argument is NOT
  falsified here.** Unlike `24REC-P8`, this verdict is genuinely not already computed: making the writer
  call `VerifyRecord` is a full chain walk per append — the fork `b45` rejected on measured cost — and it
  gives cancellation many more places to land, re-opening the false-positive risk `G-REC-e` arm 1 and
  `gates/L2.2` `G-L2.2j` exist to catch. A background attestation, a cheaper structural test and a
  per-read check are equally admissible. **The fix must not narrow to "also check row hashes on append":
  that is the same mistake one class further along.** The property is the RELATION between the two
  detectors.
- ~~**G-REC-f has NO MUTANT, and that is a rule rather than an omission: a mutant cannot be written against
  a RED gate** (r38, `H-r38-4`). It becomes writable the moment the gate is green.~~ **DISCHARGED at
  acceptance (r47): three, all certified RED.** `the-write-path-stops-asking-the-chain-question` (the
  finding restored), `the-verified-prefix-is-trusted-unconditionally` (the amortisation's BOUND, not the
  check — the builder asked for exactly this one and was right that it is the one that decides whether the
  `PRAGMA data_version` dependency is gated or merely correct today, `H-b48-4`), and
  `the-writer-gets-its-own-cheaper-walk` (the two detectors forked apart again, both present and both
  looking fine — the RELATION, which is the property this gate states).
- **THE AXIS THE UNIT HAD NEVER VARIED, recorded here so it is not lost.** `G-REC-c`, `-d` and `-e` all
  call the same `forge()` helper: the unit shipped ONE tamper class, and no arm anywhere edited a row in
  place. Three gates and six certified mutants were blind to `24REC-P9` for that reason alone, and **no
  mutant could have found it** — the comparison that would have to change is one `anchorAgreementTx` does
  not contain. `G-REC-f` deliberately does NOT reuse or extend `forge()`; one shared tamper helper behind
  every arm is how the class question stopped being asked.

## 4. Fixture requirement (frozen; the gate asserts this premise rather than assuming it)

G-REC-a needs two answers that are IDENTICAL in `kind`, `class` and `producer` and DIFFERENT in content,
because those three fields are the only correlation `H-b44-1` believed was available and they cannot tell two
answers apart. The committed `//go:build gate` fixture already provides exactly that and no fixture change is
needed:

- `cmd/scd/verbs_gate.go`'s `scriptedModel.Turn` proposes a further claim **only when the question mentions
  `convoy`** (`gateAskedAbout`, frozen for `gates/verb-cite` G-GO-cite-b). Its text is
  **`The unit moved north early and stopped short of the crossing.`**
- MEASURED by the reviewer at `93db1454` against the real binary from a clean clone: a `convoy` ask returns
  5 claims including that sentence; an ordinary ask returns 4 and does not. Both carry
  `kind:"answer" class:"ungrounded" producer:{model:"fixture-reason",tier:"T1",prompt_version:"prompt-v1-sha256:42d33e53…"}`
  — identical.

**The gate ASSERTS this premise against the served stream before it uses it**, and fails as INCONCLUSIVE (not
as a pass, and not as a record failure) if the discriminator is absent. A fixture that stops discriminating
must red loudly, not quietly turn the correlation into a row count. *(A guard model that could not see its
own input sat unobserved for two rounds for exactly the want of this — `gates/verb-cite/CONTRACT.md` §4.)*

## 5. THE DESIGN FORKS THIS UNIT DELIBERATELY DOES NOT DECIDE

`TODO-24REC-P4-builder.md` §4 names five, and asks the gate to decide them. **Three of them are not the
gate's to decide and the reviewer says so here rather than deciding them by writing an assertion.** A gate
that pins a fork the docs do not pin is the reviewer writing the product.

| # | fork | this unit's position |
|---|---|---|
| F1 | does a screen-BLOCKED answer get a row? | **NOT GATED.** The gate drives only served operations (T1, default guard) so no assertion here constrains it. `docs/01` (*"every question, answer …"*, *"the audit trail"*) pulls toward yes; `24REDACT-P2` pulls toward not re-serving withheld content on a channel the screen never saw. It is a product decision with a safety edge: **the builder must record which way it went and why, and the reviewer gates it at acceptance.** Landing it silently is the thing this row is against. |
| F2 | does an `error` event get a row? | **NOT GATED**, same reason. |
| F3 | fail-closed or best-effort on an `Append` failure after the stream? | **NOT GATED here**, but note G-REC-a's *exactly N* is an equality: a best-effort writer that silently drops a row on failure reds it whenever the failure occurs. Neither shape is pinned. |
| F4 | writer in the verb engine or a `services/` recorder? | **NOT GATED.** No assertion above can distinguish them, which is the correct amount of freedom. |
| F5 | is the QUESTION in the row? | **NOT GATED — AND AS FIRST WRITTEN THAT WAS FALSE, WHICH IS THE REVIEWER'S ERROR AND IT COST THE FORK A ROUND** (`H-b45-2`, the builder's; resolved at acceptance). `docs/01` names *"every **question**, answer, citation set…"* and *"have I asked this before"*. The original exemption said *"the gate cannot invent a wire/envelope field"* — **and no field needs inventing: `envelope.Kind`'s closed set already reserves `Question` (`api/envelope/envelope.go:31`), with zero production constructors today.** Worse, `G-REC-a1`'s bare-total equality *did* gate it, in the negative: an ask recording its question AND its answer would have RED-ed the gate for complying with `docs/01`, and the builder declined to build F5 for exactly that reason. `G-REC-a1` is amended to scope its equality to the kinds the driven operations produce, permitting a `question` row and requiring none. **The fork is now genuinely open, and it was not before.** |

## 6. `24REC-P4` fix property 3 — the empty-array escape clause

The row asks that *"an empty-array escape clause in a shape gate must distinguish 'legitimately cold' from
'no producer exists'."* `gates/wire`'s `G-WIRE-d` has that clause and is **100% vacuous and green** (3 of 3
cases skip, re-measured by the builder at `f6b5bd68`).

**`G-WIRE-d` IS NOT AMENDED, AND THAT IS A DECISION WITH A REASON.** It is a Phase-1 TRANSPORT FLOOR gate
that boots a cold appliance and may legitimately find an empty library and an empty roster; making its skip
fatal would red it for a state that is honestly cold. The distinguisher a shape gate needs is not a cleverer
escape clause — it is **having caused the rows to exist before asking about their shape**, which is a
different gate, and it is G-REC-a's last clause. Amending an accepted, mutant-certified gate to add a
property that belongs in a new one is how mutants rot for reasons that are not defects (`b42`).

**What is still owed**: `G-WIRE-d`'s skip is silent about being the whole of its run. That is the general
class (*a gate whose every case skipped certified nothing*), it is bigger than this finding, and it is
recorded as a reviewer-lane hole rather than half-fixed here.

## 7. `24REC-P4` fix property 4 — `A03` should see METHODS

**NOT DONE THIS ROUND, deliberately, and this is the reason.** `gates/antipattern`'s `A03` filters
`fn.Recv == nil`, so exported methods are invisible (`a03-method-blindspot`; `H-b44-3`; first measured
PRODUCT-invariant miss is `24REC-P4` itself). It is reviewer-lane and it is real. It is not bundled here
because `A03`'s committed-RED ledger is **exactly 14** and is read as a number by this loop every pass;
pass 75's linker census measured **34** exported methods hidden behind packages `A03` reports green. Landing
a predicate change that moves a governance ledger from 14 to ~48 **inside** a HIGH finding's gate round would
make one number's movement unattributable to either change. It is the head of the reviewer's queue after this
unit is accepted.

## 8. Holes (recorded)

- **The gates are not compile-coupled to a Go signature.** They observe the wire and the linker, so a
  signature drift does not red them by compilation (`gates/README.md`'s usual mechanism). Deliberate: the
  contract here is a PRODUCT contract, and the whole finding is that a Go-signature-level gate could not see
  it. `gates/L2.2` keeps the signature coupling.
- **G-REC-c relaunches the built product binary directly** (`.run/scd --run-dir .run`, the exact invocation
  `scripts/run.sh:151` makes) rather than re-running `just run`. **Reason, measured:** `scripts/run-stop.sh`
  removes `.run/`, which destroys `store.db`, and `run.sh` itself `rm -rf`s a stale `.run` on start — so a
  tamper cannot survive a `just run-stop`/`just run` cycle, and a tamper that cannot survive a restart cannot
  test a boot-time verifier. The control arm exists precisely so a broken relaunch cannot be read as a
  finding.
- **The forgery is an INSERT, not an UPDATE.** The append-only triggers refuse raw UPDATE/DELETE and do
  not refuse INSERT — so the forgery needs no DDL at all, which makes it a *cheaper* attack than the one the
  chain was built for, not a contrived one.
- **WHAT CATCHES IT IS THE ANCHOR, NOT THE CHAIN — corrected at acceptance** (`24REC-P6` fix property 3).
  This contract's first draft, and G-REC-c's prose, said the chain catches a forged row. It does not:
  `chainRow` is an UNKEYED SHA-256 over public columns, so a forger computes a valid `prev_hash` and
  `row_hash` with no key. The out-of-table anchor's `count` is the **sole** custodian — measured, and the
  reason `Store.Append` re-issuing that anchor (`24REC-P6`) went unnoticed for a round. **Reasoning from the
  wrong mechanism is how the sole custodian's sole custodianship stayed invisible.**
- **The gate reproduces the record's row hash in `harness_test.go` (`chainRowAsAnAttackerWould`).** That is
  the attacker's arithmetic, not a product call, so §0's prohibition holds — but it *is* a duplication of a
  product format, and a drift would silently make every forgery INCOMPETENT (caught by the chain walk) and
  turn G-REC-d green over a live defect. **Guarded**: the helper recomputes a row the PRODUCT wrote and
  requires a match before it forges, reporting INCONCLUSIVE otherwise.

## Change log

| date | change | reason |
|---|---|---|
| 2026-08-13 (r124) | **§4's DISCRIMINATOR SENTENCE IS UNCHANGED AND STILL DISCRIMINATES — but the claim now carries it `Class: ungrounded` and UNCITED, where it was `measured` and cited.** Since `24GROUND-P12`'s fix (`gates/grounding-veto-coverage`, `VCV-1`) the support veto governs every served `measured` citation, and that claim is a pure PARAPHRASE of its chunk — a `24GROUND-Q1` Wall-B case the shipped lexical veto refuses — so its citation no longer survives and its class downgrades. **`G-REC-a2` correlates on the row's TEXT, and a vetoed claim keeps its text**, so nothing in this unit moves; §4's own statement that the ANSWER envelope is `class ungrounded` was already true for a different reason. Recorded because the per-claim class inside the recorded `body` changed, and a discriminator whose surrounding fields silently change is one nobody can audit. | Builder `## HOLES` 3 (`REPORT-grounding-veto-coverage-builder.md`), **and it was right to refuse the cheaper route**: `gates/grounding-veto-coverage/CONTRACT.md` §5 resolution 2 told it to edit this sentence, which reds `G-REC-a` INCONCLUSIVE — measured that way round first. **One fixture claim was frozen by two units for two different properties, and neither contract could see the other.** The claim was SPLIT instead; no frozen text was edited. |
| 2026-08-01 | unit created; G-REC-a, G-REC-b, G-REC-c frozen | `OPEN-FINDINGS` `24REC-P4` (fix properties 2–4) and `24REC-P5` (fix property 2), both HIGH, both routing their gate half to the REVIEWER lane. Authored before any producer or verify call exists; RED at `93db1454` and measured RED — see `REVIEW-24REC-P4-24REC-P5-gate.md`. |
| 2026-08-01 (acceptance) | **G-REC-a1 amended**: its equality is scoped to the kinds the driven operations produce, and every row's kind must fall in a closed set | `H-b45-2` (builder). §5 said F5 was NOT GATED; the bare-total equality gated it in the negative and is measurably what stopped F5 being built. `docs/01` outranks this contract and this gate. **Not a weakening** — an equality still, plus a closed-set check that did not exist before. |
| 2026-08-01 (acceptance) | **G-REC-c amended**: two verbs are driven before the tamper; the untampered restart now asserts the rows come back; the forgery is competently chained onto the product's own tail | `H-b45-4` + `H-b45-5` (builder, right on both). The old form forged onto an EMPTY record, so the only branch it ever exercised was *chain break at seq 1* — green against a verifier that checked nothing else — and no gate in the unit ever read back an anchor the WRITER wrote, so a disagreeing writer/verifier pair would brick every USED appliance with all three gates green. Re-measured green; the refusal now reads `anchor attests 2 row(s) but only 3 present`, a different branch than before. |
| 2026-08-01 (acceptance) | **G-REC-c prose corrected**: the chain does not catch a competently-chained INSERT; the anchor's count does | `24REC-P6` fix property 3. A gate's prose is load-bearing (r40) and this one was wrong in the direction that hid the finding. |
| 2026-08-01 (acceptance) | **G-REC-e added, RED; §3.1's G-REC-d exemption struck and narrowed** | `24REC-P8` (HIGH) — reviewer lane by its own text, and the reviewer's own error before that: the exemption's premise (*per-read verification would be needed*) was falsified by the `24REC-P6` fix in the same round, and the builder's `H-b46-3` cites the exemption as its first reason for not building the publish. Measured RED at `7d5b4737`: `/v1/transparency` and `/v1/worthalook` both serve the forgery 200 on the running box, and the log delta carries guard lines and no verdict. Arm 1 (the `24REC-P7` guard) green in the same run. |
| 2026-08-01 (acceptance) | **G-REC-d's mutant added; `--apply-all` 6/6 RED** | `a mutant cannot be written against a RED gate` (r38) held it back at `159e5ae6`; `e80ff0da` made the gate green and it is now writable. Unit DONE. |
| 2026-08-01 (acceptance) | **G-REC-d added, RED** | `24REC-P6` (HIGH) fix property 2, reviewer-lane by its own text. Satisfiability proven in a throwaway clone against a candidate monotonicity fix (**4/4 green there**) before landing; RED at `b03fdbc8` for the measured reason. **No mutant, and that is a rule not an omission: a mutant cannot be written against a RED gate** (r38, `H-r38-4`). |
| 2026-08-01 (r46) | **G-REC-e's three mutants added; `--apply-all` 9/9 RED — the unit is DONE.** A FOURTH was written, measured and WITHDRAWN: widening `cmd/scd`'s publish to `err != nil` (the cheapest thing that satisfies arms 2 and 3, and exactly what arm 1 names) left the gate GREEN — VACUOUS. §3.1's *"arm 1 can only ever red"* is therefore MEASURED, not noted: the aborted client's cancellation never produces a failing `Append` on that path. `H-b47-1` is discharged by `gates/L2.2` `G-L2.2j` (both directions, against `VerifyRecord` as the oracle), which is where the builder said it belonged and where a `Store` may be constructed. **AND TWO OF THIS UNIT'S OWN MUTANTS HAD ROTTED SILENTLY**, both by the `24REC-P8` fix (`112712a1`) that landed after they were certified 6/6 at `dcd491df`: `grec-b` anchored on `return st.Append(ctx, e)`, which the fix split; `grec-c` deleted two lines out of `attestRecord` that the fix lifted into `publishRecordFault`. G-REC-b and G-REC-c had been certified by NOTHING at HEAD. Both re-authored and RED. |
| 2026-08-01 (r46) | **G-REC-f added, RED; §3.1 gains four entries** | `24REC-P9` (HIGH), reviewer-lane by its own text, which states the property and instructs *"gate the PROPERTY and leave the mechanism to the builder"*. Measured RED at `2224ab8b` for the measured reason, with the control arm and the premise arm both GREEN in the same run — the same box refuses after a restart and serves 200 before one. **No mutant, and that is a rule not an omission** (r38). The reviewer had read `cmd/scd`'s publish at this round's G-REC-e acceptance before authoring this gate; the mitigation is that it names no product symbol and asserts no mechanism, and the limitation is recorded in `REVIEW-24REC-P9-gate.md` rather than left implicit. |
| 2026-08-01 (r47 acceptance) | **G-REC-f's three mutants added; `--apply-all` 14/14 RED — the unit is DONE.** One of them, `the-verified-prefix-is-trusted-unconditionally`, exists to certify the fix's BOUND rather than its check: it deletes the `PRAGMA data_version` comparison and leaves `if prefix.valid {`, which is a one-line simplification that reads as a tautology, leaves every other gate in the tree green, and re-installs `24REC-P9` exactly. It reds. **That is `H-b48-4` (`data_version` is a driver behaviour the fix depends on and nothing in `gates/` names it) substantially discharged** — the dependency is now named in a file whose whole job is to fail when it is removed. **§3.1's `/v1/worthalook` narrowing CORRECTED** (`H-b48-2`, the builder's): true in the RED direction, stale in the GREEN one after the fix routed both surfaces through one refusal. |
