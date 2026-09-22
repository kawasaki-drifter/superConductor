# `gates/ask-dispatch` — H-L57-2, "Ask is one door": the frozen contract

*Reviewer-authored FIRST, against `docs/design/L5.7-unified-shell.md` P12 and
`OPEN-FINDINGS.md` row `H-L57-2`, **without reading any dispatcher implementation** — none exists.
`cmd/scd/verbs.go` today wires `handleAsk`→`streamAnswer` directly (confirmed at `verbs.go:245-283`);
there is no branch anywhere in the request path that can reach `streamReport` or the compute pipeline
from a POST to `/v1/ask`. That absence is the correct step-1 state (`docs/03-METHOD.md` §3): frozen
from here; the builder builds to it.*

Read `docs/design/L5.7-unified-shell.md` P12 first; this does not restate it. Read `TODO-L5.7-shell.md`
Step 1b (the builder directive that names this unit) and `OPEN-FINDINGS.md` H-L57-2 for the ruling this
unit executes: by `D-15`'s logic this is a **separate, additive** unit — L5.7 re-presents, it does not
re-decide a verb — so this CONTRACT does not touch `gates/L5.7`, `gates/L3` (report), `gates/L1.3`
(grounding), or `gates/compute-*` (whichever unit owns `/v1/compute`'s own behaviour).

---

## 0. What this unit owns, and what it does not

- **Owns:** the routing DECISION in front of `/v1/ask` — classifying a plain-language request as
  question / document / calculation, invoking the correct existing assembler, and stamping the chosen
  `kind` on the terminal result so the decision is auditable and visible.
- **Does not own:** `AssembleAnswer`'s, `AssembleReport`'s, or the compute pipeline's own internal
  correctness. Their grounding, citation, bait, and refusal properties are `gates/L1.3`'s, `gates/L3`'s,
  and the compute unit's respectively — this CONTRACT does not re-gate them, it only asserts that the
  NEW seam reaches them unmodified.
- **Does not own:** `/v1/report` or `/v1/compute` as directly-callable endpoints — they are unchanged by
  this unit (§1, G-DISP-e) and stay exactly as gated today.
- **Does not own:** the SwiftUI rendering of the result header naming the chosen kind ("read as a request
  for a document") — that is `docs/design/L5.7-unified-shell.md` P12's LIVE half, accepted on the deployed
  shell exactly like `gates/L5.7/CONTRACT.md` H-L57-0's other client-rendering holes. This CONTRACT gates
  only that the WIRE carries the stamped `kind` for the client to read.
- **Mechanism is the builder's.** Whether classification is a keyword rule, a small local model call, or
  something else is not specified here or in the design doc — only the DEFAULT-CONSERVATIVE-TO-ANSWER
  rule and the three observable outcomes are frozen. A gate that named a mechanism would be inventing
  implementation the builder has not written (`docs/07` header).

---

## 1. The gates

*Tier: `//go:build gate`, `SCD_BUILD_TAGS=gate`, same idiom and same reason as `gates/verbs-substance` and
`gates/compute`: `docs/08-MODEL-BOUNDARY.md` §3's fixture-tagged build swaps in a deterministic scripted
reason model (`cmd/scd/verbs_gate.go`) AND a deterministic scripted code model
(`cmd/scd/compute_gate.go`) at the composition root — both doors this dispatcher must route between are
live and fast with no real Ollama weights needed. **This is a WIRING property (which assembler gets
called), not a grounding-QUALITY property** — `gates/L1.3`'s and `gates/L5.7`'s `livegate` tier exists for
the different question of whether real semantic grounding holds, which this unit does not re-decide (§0).
A dispatch decision is observable from a fixed, deterministic fixture claim set exactly as well as from a
real one; paying the real-Ollama cost here would not make the routing assertion any more true. CI green
here is necessary and NOT sufficient (`docs/03-METHOD.md` §4) only in the sense that a hand-built dispatcher
tuned to these exact three fixture strings could still misroute real operator phrasing — recorded as a hole
below, not something a wiring-tier gate can see.*

| id | asserts |
|---|---|
| **G-DISP-a** | An unambiguous DOCUMENT-shaped request POSTed to `/v1/ask` ("Write a report describing what the corpus establishes about the appliance.") terminates with `kind=="report"`, and every emitted line carries a citation OR the literal `UNKNOWN` — never a bare uncited line (L3.4's bait-it property holding through the NEW door; the assembler's own bait mechanics stay `gates/L3`'s). |
| **G-DISP-b** | An unambiguous CALCULATION-shaped request POSTed to `/v1/ask` ("Calculate 47 times 12 plus the square root of 144.") terminates with `kind=="computation"`, carries `computed` class provenance, and a non-empty `Body` (the fixture code model's `COMPUTE_OK` output — proof the real sandboxed pipeline ran, not a stub). |
| **G-DISP-c** | An unambiguous QUESTION ("What is stated about how the appliance is provisioned?") POSTed to `/v1/ask` terminates with `kind=="answer"` — the default path, unchanged from today's only behaviour. |
| **G-DISP-d** | Across all three of the above, the terminal result's `kind` is present, non-empty, and in the closed set `{answer, report, computation}` (`api/envelope/envelope.go`'s `known()`) — the field this unit exists to make meaningful is actually on the wire every time, not just on the branches that happen to be exercised. |
| **G-DISP-e** | The two direct endpoints are unaffected: `POST /v1/report` with the SAME document-shaped fixture still terminates `kind=="report"` with the cited-or-`UNKNOWN` shape intact, and `POST /v1/compute` with the same calculation-shaped fixture still terminates `kind=="computation"` — i.e. the dispatcher is additive in front of `/v1/ask` and does not alter, wrap, or intercept the other two doors. (Exact byte-for-byte source equality is not machine-observable from outside the binary; this is the observable behavioural claim `H-L57-2`'s "byte-for-byte unchanged" cashes out to — the two endpoints keep doing exactly what they did before this unit existed.) |
| **G-DISP-f** | *(Added post-acceptance, `24DISP-P1` — see §1a; widened `2026-09-22` per `24DISP-P2` — see §4.)* A CENSUS of 21 realistic, non-adversarial plain questions (15 original + 6 from `24DISP-P2`) — none a genuine document or calculation request, all drawn from the ordinary vocabulary of an engineering/provenance corpus (hyphenated part/ticket/revision/sensor IDs, ISO dates, page/revision/build ranges spaced or bare, passive/intransitive "calculate"/"compute" usage, "compute"/"calculate" co-occurring with a hardware-ID digit, a question ABOUT a report) — each POSTed to `/v1/ask` terminates with `kind=="answer"`. Not a restatement of G-DISP-c: G-DISP-c pins one hand-picked unambiguous question; G-DISP-f pins a corpus-realistic REGRESSION set wide enough that a narrowing fix has more than one row to hold the line against, per the CONTRACT's own §2 hole and `24DISP-P1`'s recommendation — a property this unit's own history (§4) has now demonstrated twice. |

**RUN at authoring time against HEAD (`950358fde`), clean clone, `SCD_BUILD_TAGS=gate`
(`go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/`): 8.2s total.**
`G-DISP-a` and `G-DISP-b` **RED** — both requests returned `kind=="answer"` (today's only behaviour;
`handleAsk` calls `streamAnswer` unconditionally, `verbs.go:245-283`). `G-DISP-c`, `G-DISP-d`, `G-DISP-e`
**GREEN at authoring time, correctly** — they are floor/regression properties that already hold today
(today's `/v1/ask` always answers; `kind` is always stamped, just always `"answer"`; the direct doors were
never touched). This is the same shape `gates/L5.7/CONTRACT.md` §2 records for `G-L57-a/b/c/d`: only the
gates naming a GENUINE gap are red at authoring time, and the rest stay in the exam as regression
tripwires against this unit's own future mutants (§3).

### 1a. `G-DISP-f`, added `2026-09-22` against HEAD (`dbb71f3b7`) — post-acceptance, recorded reason

`gates/ask-dispatch` was accepted at `REVIEW-r188` (5/5 mutants RED, §3). This CONTRACT's own §2 named,
before any implementation existed, that "an implementation that is right on these three fixtures and wrong
on real, harder operator phrasing is a LIVE dogfood finding, not something this exam can see in advance."
`AUDIT-FINDINGS-2026-09-22-PROVER189.md` (`24DISP-P1`, HIGH, REVIEWER lane) supplied exactly that
measurement, RUN not read: a disposable in-package probe against `classifyAskKind` found 12/15 (80%) of
realistic plain questions misrouted off `answer` — dominated by one regex clause in `calculationSignal`
(`\d+\s*(times|plus|...|[+\-*/])\s*\d+`) matching any bare-hyphen digit pair (`"3-1"`, `"220-14"`, ISO date
fragments), plus `\bcalculate\b`/`\bcompute\b` firing on intransitive/passive use. The Report branch
(`verbs.go:288-291`) is reachable unconditionally whenever `/v1/ask` works at all — this is not a masked or
latent gap for that branch.

This is a genuine, recorded exception to "gates are frozen" (`gates/README.md`, `docs/03-METHOD.md` §3):
the CONTRACT's own text predicted exactly this measurement in advance, in writing, before it existed —
adding the gate that measurement calls for is closing the CONTRACT's own named hole, not learning the
implementation's shape after the fact. **`classifyAskKind` already exists**, which is why this gate does
NOT assert anything about the implementation's internal shape (no regex, no clause, no mechanism named) —
only the observable input→kind mapping the product spec (P12) already requires, exactly the same
discipline G-DISP-a/b/c/d/e already use. The fixture set is the prover's own realistic census, not
reviewer-invented cases tuned to the known bug — `24DISP-P1`'s 15 rows, reproduced verbatim in the test
file, each independently defensible as ordinary appliance-provenance phrasing regardless of what
`classifyAskKind` currently does with them.

**RUN at authoring time, same harness, same command:** `G-DISP-f` **RED**, 12/15 fixtures misrouted
(11 to `computation`, 1 to `report`) — reproducing `24DISP-P1`'s measurement exactly. `G-DISP-a` through
`G-DISP-e` unaffected (still their authoring-time values above; this is an additive subtest against the
same booted fixture binary, `TestAskDispatch/GDISPf_realistic_plain_questions_stay_on_answer`).

---

## 2. Holes (recorded)

- **Mechanism-blind by design.** These gates cannot and do not distinguish "classified correctly by a
  good heuristic" from "classified correctly by a model call that happened to agree" — only the observable
  routing outcome for unambiguous fixtures. An implementation that is right on these three fixtures and
  wrong on real, harder operator phrasing is a LIVE dogfood finding, not something this exam can see in
  advance; `docs/03-METHOD.md` names this limit rather than pretending a fixture set is exhaustive.
- **Genuinely ambiguous input's default-to-answer is not gated.** P12 requires "DEFAULT CONSERVATIVELY TO
  ANSWER when unsure," but there is no fixture that is honestly ambiguous to every reasonable classifier at
  once — an input built to be ambiguous to a keyword rule may be unambiguous to a model classifier and vice
  versa, so a fixture asserting this would be tuned to one implementation's blind spot, exactly the
  gate-learns-the-code failure `docs/03-METHOD.md` §0 exists to prevent. G-DISP-c instead pins the ONE
  outcome every implementation must agree on (an unambiguous question must not misroute); the conservative
  default for true edge cases is a LIVE/operator-observed property (the result header makes a wrong reading
  visible — P12), not a mechanical one.
- **The result-header text naming the chosen kind is a client (SwiftUI) concern**, not gated here — see §0.
- **`/v1/report`'s and `/v1/compute`'s OWN correctness (grounding, bait, sandbox attestation) stay their
  existing gates' property** — G-DISP-e only re-observes that they still answer at all and still stamp the
  right `kind`, not that their internals are unchanged (that is `gates/L3`'s and the compute unit's job,
  continuously).
- **G-DISP-f narrows but does not close the mechanism-blind hole above.** 15 rows constrain a narrowing fix
  far more than G-DISP-c's 1 did, but they remain a finite, named sample — a future implementation could in
  principle overfit these exact 15 strings and still misroute a 16th realistic phrasing this exam never
  tries. `24DISP-P1`'s structural finding (the specific regex clause) is not restated here as a rule this
  CONTRACT enforces; only the observable outcome is. Genuinely-ambiguous-input's default-to-answer is
  unchanged from above — still not, and still cannot be, gated.

---

## 3. Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty and that is correct (`gates/README.md`): a mutant patches an implementation, so it
cannot precede one. At acceptance, after the builder greens G-DISP-a..e, the reviewer writes — against the
now-frozen gate and the now-existing implementation — at minimum:

- **stuck-on-answer** — the dispatcher never routes anywhere but `AssembleAnswer` → `G-DISP-a`/`G-DISP-b` red.
- **kind not stamped** — the terminal result omits `kind` or leaves it empty on any branch → `G-DISP-d` red.
- **report door touched** — the dispatcher changes `/v1/report`'s own request/response shape (e.g. wraps it
  in a new field) → `G-DISP-e` red.
- **compute door touched** — same, for `/v1/compute` → `G-DISP-e` red.
- **bait leaks through the new door** — a document-shaped `/v1/ask` request emits an uncited, non-`UNKNOWN`
  line → `G-DISP-a` red.

**DONE — all five written and certified at acceptance (REVIEW-r188).** `sh scripts/mutants.sh --apply-all
gates/ask-dispatch`, clean working tree both before and after (each mutation applied via the runner's own
temp-commit/reset, never left dirty): `MUTANT PASS: every recorded mutant made its gate RED (each GREEN
before its mutation).` 5/5. See `mutants/*.sh`/`*.gate`.

**`census-narrowing-regresses` and `overfit-to-the-fifteen` — WRITTEN AND RUN, `2026-09-22` (against the
15-row census, builder-greened `2704336fd`).** `census-narrowing-regresses`: RED, certified —
`sh scripts/mutants.sh --apply gates/ask-dispatch/mutants/g-disp-f-census-narrowing-regresses.sh` → GREEN
before / RED after. `overfit-to-the-fifteen`: GREEN — the gate STAYED GREEN under a mutation that reverts
the general clause AND special-cases exactly the 15 fixture strings via a literal table. This is the
outcome this bullet's own text licensed in advance ("if this mutant is indistinguishable from a correct fix
... that is itself a recorded hole, not a false pass") — recorded, not papered over, and the exact shape
`24DISP-P2` (prover pass 190) then measured independently with fresh vocabulary. See §4's `2026-09-22`
widening row: `G-DISP-f`'s census is now 21 rows, which closes this specific blind spot going forward (an
implementation overfit to the original 15 now fails the 6 new rows by construction) — re-verified at the
NEXT acceptance pass once the builder greens the widened census.

**`G-DISP-f`'s census was 21 rows and RED after widening — see §1a and §4's `2026-09-22` widening row.
Builder greened it `81a1912c0` (`REPORT-24DISP-P2-ask-dispatch-builder.md`): `hasArithmeticHyphen`+
`rangeContextWords` for the spaced-hyphen-range cause, `hasArithmeticVerb`'s possessive/node guards for the
compute-as-hardware-ID cause. Reviewer acceptance mutant pass, `2026-09-22` (round r198):** the two
`24DISP-P1`-era mutants (`census-narrowing-regresses`, `overfit-to-the-fifteen`) had rotted against the
builder's restructuring (calculationSignal split into `calculationSignal`/`hyphenRangeSignal`/
`rangeContextWords`/`hasArithmeticHyphen`/`calcVerbSignal`/`digitAnywhere`/`hasArithmeticVerb` — the
exact-match BEFORE blocks no longer occurred in the tree) — repaired against the current shape, same
semantics, verified byte-exact (single occurrence) before running. Two new mutants added, one per residual
cause named above (not one blunt full-revert): `hyphen-range-context-emptied` (empties
`rangeContextWords`) and `node-possessive-exclusion-removed` (drops the two `continue` guards in
`hasArithmeticVerb`). `sh scripts/mutants.sh --apply-all gates/ask-dispatch`, foreground, to completion:
**9/9 RED** (`g-disp-a-b-stuck-on-answer`, `g-disp-a-bait-leaks-through-the-new-door`,
`g-disp-d-kind-not-stamped`, `g-disp-e-compute-door-touched`, `g-disp-e-report-door-touched`,
`g-disp-f-census-narrowing-regresses`, `g-disp-f-hyphen-range-context-emptied`,
`g-disp-f-node-possessive-exclusion-removed`, `g-disp-f-overfit-to-the-fifteen`), tree clean before and
after. `overfit-to-the-fifteen` turned RED this time (was VACUOUS at the 15-row census) exactly as
predicted below and in §4's widening row — the mutant's table still names only the original 15 strings, so
it now fails 24DISP-P2's 6 added rows by construction. **Unit ACCEPTED, `G-DISP-a` through `f`, 21-row
census.**

## 4. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-09-21 | Created. `gates/ask-dispatch` gate-authored against `docs/design/L5.7-unified-shell.md` P12 and `OPEN-FINDINGS.md` H-L57-2, before any dispatcher implementation exists — confirmed absent at `cmd/scd/verbs.go:245-283`. | H-L57-2 is on L5.7's critical path (operator-elevated, `TODO-L5.7-shell.md` Step 1b) and is the highest-severity ACTIONABLE reviewer-lane item this round: `L5.7-R2` (HIGH) is builder-lane work awaiting a SwiftUI round; `H-L57-1` (MED) is blocked on the operator applying `ops/conductor/prepared-diffs/D-15-docs07-l57-minimal-fields.md` (`ops/conductor/ADDENDUM.md` §4 work-selection rule). |
| 2026-09-21 | Acceptance: builder greened `f37a3b7f9` (`classifyAskKind` + the dispatch switch, `verbs.go:283-341`); reviewer wrote the five §3-named mutants and ran `--apply-all` foreground to completion — 5/5 RED. Unit DONE. | `docs/03-METHOD.md` §3: a gate is not accepted until a recorded mutant makes it fail, and the runner's word, not the reviewer's, is the pass. |
| 2026-09-22 | Added `G-DISP-f` — a 15-row realistic-phrasing census, all asserting `kind=="answer"` — RED at authoring (12/15 misrouted, reproducing `24DISP-P1` exactly). `mutants/` gains two more named-but-unwritten entries for the eventual acceptance pass (§3). Unit reopened: no longer fully accepted until G-DISP-f also greens and gets its own mutant pass. | `24DISP-P1` (prover pass 189, HIGH, REVIEWER lane): this CONTRACT's own §2 predicted exactly this LIVE dogfood gap before any implementation existed; the prover supplied the measurement (RUN, not read) this pass turns into a mechanical, re-runnable gate rather than leaving it as a one-time audit finding nobody re-checks. Legitimate exception to "gates are frozen" (`gates/README.md`) because the new property is the CONTRACT's own disclaimed hole, closed on the CONTRACT's own terms — not a gate reshaped around the implementation's known shape (no mechanism, clause, or regex is named in G-DISP-f itself). |
| 2026-09-22 | `G-DISP-f` acceptance mutant pass (against the 15-row census, builder-greened `2704336fd`): `census-narrowing-regresses` — RED (`sh scripts/mutants.sh --apply gates/ask-dispatch/mutants/g-disp-f-census-narrowing-regresses.sh`, GREEN before / RED after). `overfit-to-the-fifteen` — GREEN, i.e. the gate STAYED GREEN under the mutation (`sh scripts/mutants.sh --apply gates/ask-dispatch/mutants/g-disp-f-overfit-to-the-fifteen.sh`; VACUOUS by the runner's own classification). This is not a failed mutant: §3 pre-registered this exact outcome as licensed ("if this mutant is indistinguishable from a correct fix ... that is itself a recorded hole, not a false pass"). The runner's word is taken at face value, not argued around. | Scheduled acceptance step named in the `2026-09-22` `G-DISP-f` row above and in §3. |
| 2026-09-22 | Widened `G-DISP-f`'s census from 15 to 21 rows, adding `24DISP-P2`'s own 6 fresh, disjoint rows (spaced-hyphen page/revision/build ranges; `compute`/`calculate` co-occurring with a hardware-ID digit rather than governing it as an arithmetic object) verbatim from `AUDIT-FINDINGS-2026-09-22-PROVER190.md`. RUN at this widening, same harness, same command: **RED**, 6/21 misrouted (all 6 new rows; the original 15 stay green, unaffected) — reproducing `24DISP-P2`'s own measurement exactly. This also resolves the `overfit-to-the-fifteen` VACUOUS result above going forward: an implementation that special-cases only the original 15 (as that mutant does) now fails the widened census by construction, closing the exact blind spot that mutant demonstrated. `mutants/g-disp-f-census-narrowing-regresses.sh` and `g-disp-f-overfit-to-the-fifteen.sh` are NOT re-run against the widened census this round (the unit is honestly RED again, mid-round — a mutant pass against a RED gate is INCONCLUSIVE by the runner's own rule, §baseline); they will be re-run at the NEXT acceptance, once the builder greens the widened census, alongside whatever new mutant(s) that round adds for the two named residual causes. Widening the SAME gate (not a parallel `G-DISP-g`) follows this CONTRACT's own §2 recommendation verbatim ("widen G-DISP-f's fixture set... rather than expect one narrowing round to close an open-ended phrasing space in one pass") — a legitimate, recorded "gates frozen" exception, same shape as the `G-DISP-f` addition itself. | `24DISP-P2` (prover pass 190, MED, REVIEWER lane): `G-DISP-f`'s own narrowing fixed its own 15 rows, not the underlying shape, exactly as this CONTRACT's own §2 predicted before the narrowing was even written. |
| 2026-09-22 | Acceptance (round r198): builder greened the widened `G-DISP-f` `81a1912c0` (`rangeContextWords`/`hasArithmeticHyphen` for the spaced-hyphen-range cause, `hasArithmeticVerb`'s possessive/node guards for the compute-as-hardware-ID cause). Repaired the two `24DISP-P1`-era mutants (rotted by the restructuring — BEFORE blocks re-verified byte-exact, single occurrence, before running); added `g-disp-f-hyphen-range-context-emptied` and `g-disp-f-node-possessive-exclusion-removed`, one per residual cause. `--apply-all` foreground to completion: **9/9 RED**, tree clean before/after. `overfit-to-the-fifteen` (unchanged table, still only the original 15) turned RED as predicted, closing the VACUOUS result recorded above. Unit ACCEPTED. | Scheduled acceptance step named in the prior two rows and in §3; `REVIEW-r198.md`. |
