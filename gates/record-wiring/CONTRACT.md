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
| **G-REC-c** | **The PRODUCT verifies the record.** With the appliance stopped, a raw-SQL FORGERY is inserted into `record` (a plausible answer envelope with a chain that does not chain). On the next boot of the real binary the forged entry is **not served** by `/v1/transparency` or `/v1/worthalook` — the appliance either refuses to serve at all (naming the record in its own log) or serves without it. Both halves: an untampered stop/start of the same store must serve normally first, so a red can only mean the forgery survived. |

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
- **None of the three says anything about the BLOCKED or ERRORED paths** (§5 F1/F2). They drive only
  operations that completed and were served.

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
| F5 | is the QUESTION in the row? | **NOT GATED, AND IT IS THE ONE I WOULD FLAG HARDEST TOO** (`H-b44-4`). `docs/01` names *"every **question**, answer, citation set…"* and *"have I asked this before"*; `envelope.Envelope` has no question field. Closing `24REC-P4` by appending only the answer envelope leaves that half exactly as dead as it is today while the HIGH row reads closed. **It is not gated because the gate cannot invent a wire/envelope field — that is a `docs/02`/`docs/07` contract decision and it is the operator's.** Recorded as a REVIEWER-lane hole, surfaced in `REVIEW-24REC-P4-24REC-P5-gate.md`. |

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
- **G-REC-c's forgery is an INSERT, not an UPDATE.** The append-only triggers refuse raw UPDATE/DELETE and do
  not refuse INSERT — so the forgery needs no DDL at all, which makes it a *cheaper* attack than the one the
  chain was built for, not a contrived one.

## Change log

| date | change | reason |
|---|---|---|
| 2026-08-01 | unit created; G-REC-a, G-REC-b, G-REC-c frozen | `OPEN-FINDINGS` `24REC-P4` (fix properties 2–4) and `24REC-P5` (fix property 2), both HIGH, both routing their gate half to the REVIEWER lane. Authored before any producer or verify call exists; RED at `93db1454` and measured RED — see `REVIEW-24REC-P4-24REC-P5-gate.md`. |
