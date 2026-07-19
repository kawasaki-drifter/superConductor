# REVIEW-L3.3-accept — ACCEPTANCE (§3): the ANSWER mutant pass. L3.3 is DONE.

**Phase A.** L3.3's gate was green 4/4 and `gates/L3/l33/` had no `mutants/`. The builder cannot declare a
unit done (`docs/03` §3); green is necessary, the mutant pass is what makes it sufficient. This round writes
the four mutants, runs `--apply-all`, and — every gate going red under the deletion of the thing it guards —
accepts L3.3. **I read `services/agent/answer.go` only now, at acceptance, with the gates already frozen and
green so they could learn nothing from it (§3).**

## Mutants added — `gates/L3/l33/mutants/`

Each deletes the exact effect its gate guards, and each is a defect someone could ship (not adjacent theatre):

| mutant | the real defect | gate that must go red |
|---|---|---|
| `g-l33a-emit-dangling-citations` | `if known[cite]` → `if true`: the grounding filter is skipped, `ghost-9` (an id absent from `known`) is emitted — the footnote-to-nothing laundered into an answer (`docs/04` #3) | `TestGL33a_DanglingCitationNeverEmitted` |
| `g-l33b-skip-uncited-measured-downgrade` | the `Measured && len(kept)==0 → Ungrounded` branch deleted: an uncited measured claim ships still classed `Measured`, presented as grounded (`docs/00` §3 laundering) | `TestGL33b_UncitedMeasuredDowngradedNotLaundered` |
| `g-l33c-refuse-ungrounded-answer` | inject `if class==Ungrounded { return …, errors.New(…) }`: the most common ANSWER case turned into a failure — the over-refusal `docs/01` §7 forbids | `TestGL33c_UngroundedAnswerIsReturnableNotRefused` |
| `g-l33d-handset-prompt-version` | `prompts.VersionOf(promptText)` → hand-set `"sc-answer-v3"` (import removed so it compiles): the drift-prone version ledger (`docs/04` #15) | `TestGL33d_PromptVersionStampedAndDerived` |

**Both `c` and `d` were built to compile after mutation** (c keeps every import used; d removes the now-unused
`prompts` import). A mutant that fails to build goes red on the *build*, not on the *effect* — red for the
wrong reason is theatre, the same class as a mutant that mutates nothing (`docs/04` #3). These go red on the
value: an emitted ghost citation, a laundered class, a returned error, a wrong version string.

## The `--apply-all` result — verbatim

```
$ sh scripts/mutants.sh --apply-all gates/L3/l33
  g-l33a-emit-dangling-citations.sh: RED  (gate TestGL33a_DanglingCitationNeverEmitted caught it)
  g-l33b-skip-uncited-measured-downgrade.sh: RED  (gate TestGL33b_UncitedMeasuredDowngradedNotLaundered caught it)
  g-l33c-refuse-ungrounded-answer.sh: RED  (gate TestGL33c_UngroundedAnswerIsReturnableNotRefused caught it)
  g-l33d-handset-prompt-version.sh: RED  (gate TestGL33d_PromptVersionStampedAndDerived caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Baseline before: `go build ./...` exit 0, `go test -tags gate ./gates/L3/l33/` ok (4/4),
`--verify-coverage gates/L3/l33` → all gates have a recorded mutant. Tree clean after the pass (the runner
restores; `gates/` never touched).

**All four acceptance conditions (`docs/02` §0) now hold for L3.3:** gate green, every gate has a recorded red
mutant, the assembly stage is exercised by its own outputs (the gate observes the act, not a proxy), and the
reviewer's mutant pass has run. **L3.3 (ANSWER) is DONE.**

## My own error, named — a comment fooled my own self-check (`docs/04` #5, again the reviewer's)

`g-l33d` failed on its first `--apply-all` run: `FAILED TO APPLY — the mutation did not take`. The mutation
had in fact applied correctly to the *code* — the `PromptVersion:` field became the literal, the import was
removed, it compiled. What failed was **my verification grep**: `grep -F 'prompts.VersionOf'` also matched the
string `prompts.VersionOf` sitting in a doc **comment** three lines up, so my own check reported the mutation
absent when it was present. This is exactly the failure `docs/04` #5 / the prompt's #5 names — *a self-check
fooled by a comment* — reproduced inside the mechanism built to catch defects, by the reviewer, on the fourth
mutant. Fixed by keying both checks on the `PromptVersion:` **field construct** (which never appears in prose)
and recording the reason inline in the mutant. Re-ran `--apply-all`: 4/4 RED. **Comments are not evidence —
including for the mutant's own verification.** The mutation was always sound; the guard over it was not.

## The builder's `## HOLES` (REPORT-L3.3) — each resolved or deferred

- **H1 — mixed-answer `Envelope.Class` unfrozen; builder chose `grounding.Derive` (lattice meet).**
  **DEFERRED, and the choice is endorsed as the safe default — NO gate added, deliberately.** The contract
  froze this as *"Deliberately NOT frozen"* because `docs/` does not settle a mixed answer's whole-class rule.
  The builder's meet (least-authoritative claim wins ⇒ measured+ungrounded ⇒ `Ungrounded`) is the one option
  that **cannot launder up** past a claim, and it reuses the landed S.3 algebra rather than inventing a class
  rule. Gating it now would freeze a rule `docs/` leaves open — inventing architecture (§0), the precise thing
  the reviewer must not do. If the product ever wants a mixed answer to carry its *most*-authoritative or a
  distinct `Mixed` class, that is a `docs/00`/`docs/01` change with a reason, then a gate — not a quiet
  decision inside this loop. Recorded as still-open; the current behaviour is non-laundering and therefore
  cannot be wrong in the direction the platform cares about.

- **H2 — answer wire format (`Body`) is the builder's; no consumer reads it yet.** **DEFERRED, correct.** The
  contract explicitly leaves the model-final→claims parse unfrozen; the record store round-trips `Body`
  verbatim. There is nothing to gate until a real answer consumer/parser lands (part of the serving path /
  L3.4). A gate over a format with no reader would pin a proxy, not an effect. Pin it when a producer/consumer
  pair exists.

- **H3 — non-measured, all-dangling claims keep their class (`Inferred`/`Computed` uncited not flagged).**
  **DEFERRED to `api/grounding` S.2, where the design point actually lives — NOT settled at the answer
  boundary.** The builder is right that this matches what the contract froze (only `Measured` downgrades) and
  right that it surfaces an unsettled point: S.2's `Validate` does not flag uncited inferred/computed. Whether
  inferred/computed carry a citation duty is a `grounding`/`docs/00` §3 question, not something L3.3 should
  decide unilaterally by adding a downgrade rule the spec never stated (§0). Flagged upward; if the product
  wants that duty, it belongs in `docs/` + the `api/grounding` gate, and L3.3 inherits it for free. No L3.3
  gate change — freezing it here would be the reviewer inventing the rule.

## What the builder was right about — named plainly (`docs/03` §2)

- **The whole L3.3 build is right, and the four properties map cleanly to named defects.** The `Answer{Envelope,
  Claims}` seam that exposes the *emitted* claims is what let every gate observe the **act** (a dropped ghost,
  a downgraded class) rather than a call — `docs/04` #2/#10 done correctly. I confirmed at acceptance that the
  load-bearing invariant holds: `grounding.Validate(a.Claims, known)` is empty for the gate inputs, so the
  assembler structurally cannot emit an answer that fails its own grounding check.
- **The builder proved the gate bit before trusting its green** (its own bite-check mutating `answer.go` to
  skip drop+downgrade → l31/l33 red → revert). That is the discipline the reviewer preaches, practised by the
  builder unprompted. It does not substitute for this recorded mutant pass, but it is the right instinct and
  it was right.
- **The frontier hand-back that produced this round was correct** (already credited in `REVIEW-L3.3.md`): the
  loop was not H2-blocked; the reviewer owed this gate. This acceptance closes the first of the four owed
  units.

## A03 — RED at 19, unchanged, correct (not greened)

```
$ go test -tags gate ./gates/antipattern/    # FAIL — A03, 19 dead exports (counted: 19)
```

Still the intended governance-precedes-consumer ledger. Notable this round: **`agent.AssembleAnswer` is now
one of the 19** (exported, no production caller until its L3.4 / serving-path consumer lands), while
`grounding.Derive` and `prompts.VersionOf` **dropped off** the list — L3.3 became their first real consumer.
Two discharged, one added; net still 19. That is the ledger working exactly as designed, not a regression and
not something to green (`a03-red-is-expected-ledger`).

## State after this round

`DONE: D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1 · L3.2 · **L3.3** · L0.1–L0.3 · L4.1 · L4.2.`
Build green, `l31`/`l32`/`l33` gates green, tree clean. A03 RED at 19 (correct ledger).
**Still owed by the reviewer** (the remaining three of the four the frontier hand-back surfaced): **L3.4
(REPORT — deterministic half, gateable now on landed footing; the LIVE bait waits on L2.5 + corpus + model),
L0.4 (flight recorder + hysteresis), L0.5 (A/B slots).** All three are H2-independent and are the next
in-order gate-authoring rounds (§4). The next legitimate move is the reviewer gating **L3.4**.
