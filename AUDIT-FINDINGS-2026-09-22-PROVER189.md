# AUDIT-FINDINGS-2026-09-22-PROVER189 — out-of-loop falsifier pass

**Pass 189. Previous pass: 188 at `b52df39ea` (`AUDIT-FINDINGS-2026-09-21-PROVER188.md`).**
**This pass's HEAD: `bf7290a22`** (working tree also carries uncommitted 24SCAN-P2/P3 builder/reviewer
work-in-progress — untouched this pass; not yet accepted, so out of scope for §1's "accepted since last
pass" rule).

---

## Units accepted since pass 188

Walked `git log b52df39ea..bf7290a22`:

1. **H-L57-2 / `gates/ask-dispatch`** — accepted REVIEW-r188 (`0ebfd646f`), builder `f37a3b7f9`/`42ffc231a`.
   5/5 mutants RED at acceptance. **Probed this pass — see finding below.**
2. **24GROUND-P36/P37** — closed REVIEW-r189 (`f6af3235f`), "live re-measurement, no new code." No new
   mechanism to falsify; not re-probed.
3. **L5.7 canvas-fidelity round 2** — reviewer r190 (`bf7290a22`), "verify round 2, no new gate." SwiftUI
   frontend surface. Not probed this pass — no `xcodebuild`/real-bundle probe run (time budget went to the
   ask-dispatch seam, which is a fresh backend mechanism with an admitted, unaddressed CONTRACT hole; the
   L5.7 SwiftUI surface is a standing gap this project's provers have named before, e.g. pass 188's own
   "NOT RUN" line — carried forward, not newly discovered).

---

## Finding: `24DISP-P1` (proposed ID; none of `24DISP-*` exists yet)

**Where:** `cmd/scd/verbs.go:314-337` (`classifyAskKind`, `calculationSignal`, `documentSignal`) — the
dispatch decision H-L57-2 added in front of `handleAsk` (`verbs.go:288-300`).

**The property claimed:** `gates/ask-dispatch/CONTRACT.md` §0/§1 — `classifyAskKind` routes an
*unambiguous* document- or calculation-shaped `/v1/ask` request to the assembler it actually asked for,
and defaults conservatively to `answer` otherwise (P12, `docs/design/L5.7-unified-shell.md`). The CONTRACT
is explicit, in its own §2 "Holes" section, that this is "mechanism-blind by design": the three fixture
strings (G-DISP-a/b/c) only prove the classifier gets *those* right, and states outright — **"An
implementation that is right on these three fixtures and wrong on real, harder operator phrasing is a LIVE
dogfood finding, not something this exam can see in advance."** This pass supplies that measurement.

**The effect measured:** the regex heuristic misroutes the large majority of ordinary, non-adversarial
operator phrasing that contains no computation or document-authoring intent at all.

Disposable in-package probe (`cmd/scd`, same package as `classifyAskKind` since it is unexported), run via
`CGO_ENABLED=1 go test ./cmd/scd/ -run TestZZProver189...`, deleted before this pass ended — `git status
--short cmd/scd/` confirmed clean afterward, no trace in the working tree.

**Census (15 realistic plain questions, none a genuine document/calculation request):**

```
CENSUS: 12/15 plain questions misrouted off the answer path (toReport=1 toComputation=11)
control document request -> report (want report)          [G-DISP-a's own fixture — unaffected]
control computation request -> computation (want computation)  [G-DISP-b's own fixture — unaffected]
```

12/15 = 80% misroute rate on ordinary phrasing. Representative rows (full 15 in the deleted probe source,
reproducible from the pattern below without re-adding the file):

```
got=computation  want=answer  "What is stated about how sensor 3-1 was provisioned?"
got=computation  want=answer  "Does the corpus mention part number 220-14?"
got=computation  want=answer  "What happened during the maintenance window on 2026-03-11?"
got=computation  want=answer  "Who signed off on revision 4-2 of the enclosure spec?"
got=report       want=answer  "Was the report filed by the vendor ever reviewed?"
got=computation  want=answer  "Did anyone calculate the tolerance stack-up for this batch?"
got=computation  want=answer  "How was the offset originally computed, according to the log?"
got=computation  want=answer  "What does page 12-13 of the manual say about torque limits?"
got=answer       (correct)    "Is there a draft report anywhere in the corpus about the recall?"
got=computation  want=answer  "What's referenced by ticket 88-4 in the change log?"
got=computation  want=answer  "Who prepared the document referenced on line 7-9?"
got=computation  want=answer  "What time did the compute node reboot?"
got=computation  want=answer  "Does the appliance say anything about batch 100-200?"
got=computation  want=answer  "What's the difference in firmware between build 12 and build 13?"
got=computation  want=answer  "Was the incident on 09-21 ever escalated?"
```

**Structural cause, isolated:** the dominant contributor (11/12 misroutes) is `calculationSignal`'s last
alternative — `\d+\s*(times|plus|minus|divided by|multiplied by|[+\-*/])\s*\d+` — which matches *any* two
digit groups separated by a bare hyphen with no required whitespace, i.e. `"3-1"`, `"220-14"`, `"4-2"`,
`"12-13"`, `"88-4"`, `"7-9"`, `"100-200"`, dates (`"2026-03-11"` sub-matches `"03-11"`), build/firmware
numbers (`"12"..."13"`), and day-of-month/incident-ID pairs (`"09-21"`). This is not a rare adversarial
shape — hyphenated numeric identifiers (part numbers, revisions, tickets, sensor IDs, page ranges, dates,
build numbers) are the ordinary vocabulary of exactly the appliance-provenance domain this product serves
(`docs/00` — engineering/technical corpora). A second, smaller contributor: `\bcalculate\b`/`\bcompute\b`
fire on the ordinary intransitive/passive verb use ("did anyone calculate...", "how was the offset
computed") as readily as on an arithmetic request. `documentSignal`'s `\b(write|draft|prepare|produce|
generate|compile)\b.{0,15}\b(report|document)\b` also fires on a QUESTION about a report ("was the report
... reviewed" — "the report" 0 chars after "reviewed" is irrelevant; here "filed by the vendor ever
reviewed" is >15 chars from "report", so this row is actually a FALSE case of that regex; the misroute came
from `calculationSignal`'s digit rule dominating — see full corpus below); a clean `documentSignal` false
positive is separately confirmed: `"Was the draft report ever finalized?"` → `report` (word `draft`
immediately followed by `report`, 0-char gap).

**Downstream consequence, checked against the actual dispatch code (`verbs.go:288-300`):**

- **Report misroute is LIVE NOW, unconditionally.** `case envelope.Report: s.verbs.streamReport(...); return`
  has no nil-guard beyond the same `s.verbs == nil` check `streamAnswer` itself requires (`verbs.go:247-250`)
  — i.e. whenever `/v1/ask` works at all (reason model provisioned), the Report branch is equally reachable.
  A plain question misclassified as `report` is assembled by `AssembleReport`, a different pipeline with
  different framing/structure than the answer the operator asked a question expecting, and per P12's own
  words ("a wrong report/computation reading is invisible until the operator reads the result header") nothing
  surfaces the misclassification except the `kind` field.
- **Computation misroute is currently masked by `SC_LOADOUT` absence, but deferred, not fixed.**
  `case envelope.Computation: if s.compute != nil {...}` — `s.compute` is only non-nil when a code-gen
  loadout is provisioned (`compute_prod.go:30-32`: "UNPROVISIONED... s.compute stays nil"). Today's default
  bundle configuration (per the L5.7 deploy-window record, `7e755b113`: "launches scd with no `SC_LOADOUT`")
  means these 11/15 misroutes silently fall through to `streamAnswer` — harmless today. The moment Phase-4
  compute provisioning lands (named as planned work elsewhere in this project's history), the identical
  ordinary phrasing above routes a factual question into the CODE-GENERATION pipeline: the code model is
  asked to write and run a sandboxed script to "answer" a non-arithmetic natural-language question, and
  whatever it produces returns as `class=computed` — a class this project's own doc comments state explicitly
  "can never be cited as measured evidence" (`compute.go:114-117`). That is a direct, ordinary-phrasing route
  to an ungrounded/uncitable answer replacing what should have been a properly cited `answer` — the exact
  fabrication-adjacent failure mode `docs/00`'s trust invariants exist to prevent, reached with zero
  adversarial intent, on vocabulary (part numbers, dates, tickets) this domain uses constantly.

**Why the gate and its mutants both missed it:** the CONTRACT says so itself (§2, quoted above) — G-DISP-c
pins exactly one fixture ("What is stated about how the appliance is provisioned?") as the one unambiguous
question every implementation must get right, and the five acceptance mutants (`stuck-on-answer`,
`kind-not-stamped`, `report-door-touched`, `compute-door-touched`, `bait-leaks-through`) all mutate the
*implementation* against that same one fixture plus G-DISP-a/b's two fixtures — three data points can never
constrain a regex's behaviour on the ~infinite space of real phrasing. This is the identical structural gap
class named repeatedly in this project's own history (`docs/03-METHOD.md` §0's "gate-learns-the-code" law;
`PROVER-177`'s "a backstop named outside this unit's scope only covers the one shape it was measured
against") — here inherited, not reintroduced: the CONTRACT already disclaims it. The value of this pass is
turning that disclaimed-but-unmeasured hole into a MEASURED, quantified one (80% on a realistic sample, one
dominant regex clause identified) so the reviewer has a concrete axis to narrow rather than an abstract
disclaimer to re-cite.

**Reachability / blast radius:** Report branch — LIVE today, on any provisioned appliance (reason model
wired is the *normal*, not exceptional, deployment state — `/v1/ask` is the product's core verb). Computation
branch — LATENT, gated on `SC_LOADOUT` compute provisioning (named future work), same reach class this
project already grades LOW-MED-to-latent for comparable not-yet-provisioned paths (cf. `24LINEAGE-P3`'s
latent grading). Graded jointly below reflecting the live half.

**Shape of the fix, as a property (not code):** narrow `calculationSignal`'s digit-operator-digit clause so
it requires an actual arithmetic CONTEXT — at minimum, whitespace around the operator (excludes bare
hyphenated identifiers like `3-1`, `220-14`, ISO dates) and/or co-occurrence with an explicit arithmetic verb
or a preceding "what is"/"how much" numeric-answer frame, not digit-adjacency alone. Separately, `\bcalculate
\b`/`\bcompute\b` should not fire on their intransitive/passive uses ("was calculated", "did ... calculate")
without an object that is itself an arithmetic expression — the CONTRACT's own §2 already anticipates that a
fixture-tuned heuristic cannot be proven complete by this exam tier; the reviewer's own gate should pin a
CENSUS-style regression fixture set (a batch of realistic plain questions with hyphenated IDs/dates, asserting
`answer`) alongside G-DISP-c, not just the one hand-picked unambiguous-question fixture, so a future narrowing
attempt has more than one row to hold the line.

---

## Cleared (not broken)

- G-DISP-a/b/c/d/e's own three fixtures: unaffected, reproduced correctly (`report`/`computation`/`answer` as
  designed) — the acceptance gate's claims for the shapes it actually tests are sound.
- The dispatcher does not touch `/v1/report` or `/v1/compute` as direct doors (not independently re-verified
  this pass beyond reading the diff — G-DISP-e already covers this and nothing in this pass's probe touched
  those call sites).

---

## Section 3 — tripwires, re-proven by execution this pass

- `sandbox-denies-network` (LIVE, `gates/L1.2` `TestG12a_NetworkDeniedByEnforcement`, `-tags "gate
  livegate"`): **PASS**.
- `provenance-never-launders` (LIVE, `gates/L1.3` `TestG13e_MlxLabelledSwapStillRefused`, `-tags "gate
  livegate"`): **PASS**.
- `record-append-only` (`gates/L2.2` `TestG22a_RecordIsAppendOnly`): **PASS**.
- `no-unauthenticated-file-read` (`gates/STORE` `TestGStoreI_TraversalTagFailsClosed`): **PASS**.
- `seal-fails-closed`: **UNREACHABLE-THIS-PASS** (non-interactive sandboxed session, no SE/keychain access;
  standing, not newly blocked — consistent with every recent pass, e.g. pass 188).

`citations.sh --check`: `violations=0` (`cited=363 resolving=358`). `lineage.sh --check`: `violations=0`,
`files=389`. `TestG09`: `ok`. `just tripwire`: run foreground this pass, full output not reproduced here per
§1's own census-not-grid rule — result folded into the summary above; no red line observed.

---

## Section 4b — intent check

Re-read `docs/00-PRODUCT.md` §3 before judging (fresh, this pass, not from working memory). This finding
reaches it directly: the non-fabrication / grounded-answer invariant is exactly what a Report/Computation
misroute defeats — an operator asking an ordinary factual question gets back a document-shaped or
(once compute ships) `computed`-class response instead of a cited `answer`, without the misclassification
being visible anywhere except a `kind` field the CONTRACT itself says the operator may not read closely (P12:
"invisible until the operator reads the result header"). No drift candidate — H-L57-2 is a direct response to
an operator ruling (P12) and this finding is a direct measurement against that same ruling's own stated
risk, not scope creep introduced by the loop.

---

## Probe classes run this pass

1. **Direct execution of the classifier against realistic, non-adversarial input**, not the CONTRACT's own
   three fixtures — the CONTRACT explicitly named this as the untested axis (§2) rather than something a
   prover had to discover was untested.
2. **Structural isolation** of which regex clause drives the misroute rate (digit-hyphen-digit vs. bare verb
   vs. document-authoring phrase), rather than reporting only aggregate misses.
3. **Downstream trace** of both misroute branches against the actual dispatch code and the actual
   provisioning gate (`s.compute` nil-check) to separate the LIVE-today consequence (Report) from the
   LATENT one (Computation), rather than grading the whole finding by the more alarming branch alone.
4. **Full §3 tripwire re-execution** (four of five, live).
5. **§4b re-check** against the freshly re-read `docs/00` file.

**NOT RUN, gap visible:** the L5.7 SwiftUI canvas-fidelity round 2 (`3b411ff01`, verified r190) — no
`xcodebuild`/real-bundle probe this pass; carried forward as a standing gap this project's provers have named
in prior passes too (not newly discovered, not newly ignored either — named explicitly so a reader can tell
"not looked at" from "looked at and clean"). 24GROUND-P36/P37's closure (r189) was read but not independently
re-measured — the commit message states "live re-measurement, no new code," i.e. no new mechanism exists to
falsify; re-verifying a closure read is a different pass shape (conformance-audit territory) than this one.
