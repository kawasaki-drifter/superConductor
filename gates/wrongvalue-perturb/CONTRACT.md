# G-WVP — the widened wrong-value negative generator (`24RETR-P22`, D-22 Part A)

Authored by the reviewer lane under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19) —
**delegated**, not operator-reviewed. Row: `OPEN-FINDINGS` `24RETR-P22` (MED). Ruling: `ops/conductor/
DECISIONS-LOG.md` D-22 Part A ("reviewer lane — extend `perturb()` (or the harness that calls it) with a
decrease branch and at least one non-numeric substitution class, gate-first with a recorded RED mutant per
unit, and state in the gate's own CONTRACT which wrong-value classes Finding 2's '≤2%' bound is measured
over").

**The property, one sentence:** the wrong-value negative generator that feeds the `24RETR-P21` verifier
campaign's false-accept measurement can produce more than one *kind* of wrongness — not just "a regex-
matched bare number, incremented" — so a future sample drawn from it (the frozen-instrument-blocked
`HOLE-1` rebuild included) can actually test the breadth "wrong-value" implies, instead of re-sampling the
same two arithmetic-increment branches `24RETR-P22` measured the existing instrument at.

**Why a new unit, not an edit to `perturb()` itself.** `perturb()` exists six times, byte-identical, all
under `ops/24RETR-P20-evidence/judge-probe/*.py` and `ops/24RETR-P21-evidence/build_spotcheck_sample.py` —
every copy is frozen evidence (`guard-paths.sh` rule 1: `ops/*-evidence/` is frozen history, no session
edits it, any role, any mode, unconditionally). Those six copies are the historical record of what the
already-measured `24RETR-P22` result actually drew from and must stay exactly as they are. D-22 Part A's
"(or the harness that calls it)" is satisfied here by a new canonical module, `eval/wrongvalue_perturb/
perturb.py`, that future harnesses (a rebuilt `HOLE-1` instrument, a future spot-check) can import instead
of copy-pasting a seventh frozen-on-arrival version — widening the ancestor, not the six frozen
descendants.

**Written before the implementation, without reading it — frozen from here.**
`eval/wrongvalue_perturb/perturb.py` does not exist yet, so every gate below starts RED for the honest
reason (the module under test is missing), not a contrived one. The builder is free to implement however
it likes; departing from the CLI/return-shape frozen below is a gate change with a recorded reason.

## §0 How the exam observes the generator

Every gate imports the real module from the real repo root (`cmd.Dir = <repo root>`, the same
`from <package> import <fn>` pattern `gates/L2.4/g24i_deterministic_stages_test.go`'s `runStage` helper
already uses for this codebase's other pure-Python stages) and asserts on the returned **effect** — the
actual mutated text and its actual class — never on source text, docstrings, or a class label alone taken
on trust. **No gate reads or greps `perturb.py`'s source.**

**Frozen call surface:**

```python
from eval.wrongvalue_perturb.perturb import perturb_classes

perturb_classes(claim: str) -> list[dict]
```

Returns one dict per class **applicable to this specific `claim`** (a claim with no 4-digit year yields no
`numeric-decrease`-via-year member; one with no recognizable entity token yields no `entity-swap` member) —
never a single first-match pick. This is the actual defect `24RETR-P22` measured: the frozen `perturb()`
returns exactly one mutation, chosen by fixed regex-priority order, so a real corpus's own token
distribution (years and section numbers are common; the caller never gets to ask for a different class)
silently starved every other branch. Returning every applicable class, unpicked, is what lets a **future**
sampling harness balance its own negative-class distribution instead of inheriting regex priority's.

Each returned dict has exactly these keys:

| key | meaning |
|---|---|
| `class` | one of the frozen class names below. |
| `text` | the mutated claim — the ONLY thing an actual downstream harness would show a verifier as a negative. |
| `tag` | a short human-readable description of the specific substitution made (e.g. `"year 2013->2010"`, `"entity NCSC->GCHQ"`), for evidence/audit trails — never parsed by a gate for its effect, only logged. |

Determinism (required — this generator feeds reproducible evidence files, `docs/03` §6): for a fixed
`claim`, repeated calls to `perturb_classes(claim)` return the byte-identical list, same order, every time.
No random seed, no wall-clock, no environment dependence.

**Frozen class names, and what each must actually do to the claim:**

| class | requires | must produce |
|---|---|---|
| `numeric-increase` | a `section N`, a 4-digit year (`19\|20\d\d`), or a bare 2–3-digit number, matched in that priority order — the SAME three sub-patterns `perturb()` (`ops/24RETR-P21-evidence/build_spotcheck_sample.py:49-62`) already uses | the matched number strictly GREATER than the original, same three deltas (`+1` section, `+3` year, `+10` count) |
| `numeric-decrease` | the same three sub-patterns | the matched number strictly LESS than the original (same magnitude deltas, floored so a year/section/count never goes negative or below a sane minimum — the CONTRACT does not mandate a specific floor, only that the result stays a plausible-looking number, not garbage) |
| `entity-swap` | at least one recognizable entity token: an ALL-CAPS acronym of 2+ letters (`NCSC`, `GCHQ`, `MI5`) or a Title-Case multi-word span (`National Cyber Security Centre`) | that ONE token replaced by a DIFFERENT, deterministic decoy from a fixed table — every digit and every other word in the claim byte-identical to the input |

`numeric-increase` and `numeric-decrease` are independent members of the returned list — a claim with a
year present yields BOTH a `numeric-increase` and a `numeric-decrease` dict (different `text`), not a
choice between them. A claim satisfying none of the three requirements yields an empty list, not an error.

## §1 G-WVP-a — REACHABILITY: every frozen class is actually reachable, not merely named

Over a small fixed corpus of representative claims (a year-bearing sentence, a section-citing sentence, a
bare-count sentence, an acronym-bearing sentence, a Title-Case-entity-bearing sentence — this gate's own
fixture, not drawn from any real corpus or evidence file), the UNION of every `perturb_classes()` call's
returned `class` values must include all three frozen class names at least once. A generator that
implements `entity-swap` in name only, and never actually returns it for any claim in this fixture, fails
here — this is `24RETR-P22`'s own defect shape (a class that exists in prose/regex but never fires)
reproduced as the acceptance bar, not just described.

## §2 G-WVP-b — EFFECT, NUMERIC-DECREASE: the number actually goes down, not just the label

For a fixed claim containing a 4-digit year (e.g. `"In 2013, the report noted..."`), the `numeric-decrease`
member's `text` must contain a 4-digit number strictly less than the original year, and must NOT be
byte-identical to the `numeric-increase` member's `text` for the same claim. A generator that labels a
member `numeric-decrease` but reuses the increase branch's arithmetic (or leaves the number unchanged)
fails here — the proxy `docs/04` antipattern #2 warns against (a class NAME asserted, not the class's own
effect measured).

## §3 G-WVP-c — EFFECT, ENTITY-SWAP: the entity actually changes, the numbers don't

For a fixed claim containing both a 4-digit year AND an ALL-CAPS acronym (e.g. `"NCSC reported the figure
in 2013."`), the `entity-swap` member's `text` must (a) NOT contain the original acronym, (b) contain a
DIFFERENT token in its place, and (c) still contain the unchanged 4-digit year — a generator that
"swaps an entity" by deleting the acronym and inserting a plausible-looking new number, or that swaps the
entity but also drifts the year, fails here.

## §4 G-WVP-d — DETERMINISM: repeated calls agree

Two separate `perturb_classes(claim)` calls (fresh Python process each) for the same fixed claim return
byte-identical lists. A generator seeded from wall-clock or unseeded `random` fails here.

## §5 What this CONTRACT does NOT require (recorded, not silently assumed)

- Does not require `eval/wrongvalue_perturb/perturb.py` to be wired into any existing or future sampling
  harness — that wiring (updating a spot-check builder or a `HOLE-1` rebuild script to call
  `perturb_classes()` and choose classes deliberately) is separate follow-on work, named but not bound by
  D-22 Part A itself.
- Does not require the six frozen `perturb()` copies under `ops/*-evidence/` to be touched, replaced, or
  even referenced at runtime — they are historical record of what the already-measured `24RETR-P22` /
  `24RETR-P21` Phase-1 results actually drew from and stay exactly as they are.
- Does not mandate a specific decoy table for `entity-swap` or a specific floor for `numeric-decrease` —
  only the observable effect each class name promises.

## §6 Scope note for Finding 2's "≤2% false-accept" bound (D-22 Part A's own bind)

**Before this unit ships:** every false-accept measurement on record (`REPORT-24RETR-P21-phase1-cleanpair-
builder.md`'s 0/50, the historical 120-wall-control cohort) was drawn exclusively from the frozen
`perturb()`'s fixed-priority single pick — measured by `24RETR-P22` at 100% `numeric-increase`-class
(year+3 or section+1) across the one sample directly audited, with `numeric-decrease` and any non-numeric
class never exercised at all (0% reach, by construction — the frozen generator has no such branches).
**After this unit ships** (once wired into a harness, separate follow-on work per §5): Finding 2's "≤2%"
bound should be read, and any future report should state, as measured over the specific class(es) that
report's own sample actually drew from — `numeric-increase`, `numeric-decrease`, and `entity-swap` are
three DISTINCT classes this CONTRACT makes reachable, and clearing "≤2%" against a sample skewed toward
one of them (the same shape `24RETR-P22` found) is not the same claim as clearing it against a balanced
draw across all three. This CONTRACT does not itself rebalance any harness's sampling — it only makes the
three classes reachable and independently effect-checked, so a future report can name its own coverage
honestly instead of inheriting fixed-regex-priority's silent skew.

## §8 G-WVP-e — EFFECT, NUMERIC-DECREASE AT THE BOUNDARY: "strictly LESS" per sub-pattern, not per fixture

Added 2026-09-23 (`24RETR-P23`, prover pass 197) — recorded reason below (§7). `G-WVP-b`'s "strictly LESS
than the original" check (§2) is proven against exactly one of the three sub-patterns (`year`, via its one
fixture claim); this gate proves the SAME property independently for each sub-pattern, pinned at or near
that sub-pattern's own realistic minimum input value, not an interior value chosen for convenience.

For each of `section` (matched value `1`), `year`, and `count`: the `numeric-decrease` member's `text`
must (a) NOT be byte-identical to the original claim, (b) contain a number strictly less than the
original matched value, and (c) contain a number that is NOT negative — this CONTRACT's own §2 promise
("floored so a year/section/count never goes negative or below a sane minimum") is a distinct,
independently-gated property, not merely implied by (b). `year` and `count` are included as a CONTROL —
both are independently confirmed safe by construction (see Finding 1's control check,
`AUDIT-FINDINGS-2026-09-23-PROVER197.md`) and this gate must stay GREEN for those two rows even while
`section` was RED (pre-fix), so a future fix that widens the check without actually fixing `section`'s
floor collision is visible as a regression on the control rows, not silence.

**`section` at matched value `0` is deliberately NOT a row here (reviewer decision, this round).**
§2 requires BOTH "strictly less than the original" AND "never goes negative" — at value `0` those two
promises are jointly unsatisfiable by any implementation (no integer is simultaneously `< 0` and `>= 0`).
Per §5's own "sane minimum" framing, and the same reasoning already applied to `count` (whose
regex-minimum representable value, `10`, never actually reaches its own floor of `0`), `section`'s
realistic minimum input is redefined here as `1`, not `0` — this was named as option 3 in
`REPORT-24RETR-P23-builder-section-floor.md` and is adopted over the other two named options (parsing a
signed number so a negative "decrease" passes — rejected: it would make the gate certify an output
(`"section -1"`) that directly violates §2's own "never goes negative" text; or dropping the non-negative
requirement from §2 itself — rejected: relaxing a promise to fit an untested edge case is the wrong
direction when the tested edge (`section-at-floor-1`) is satisfiable without relaxing anything).

## §9 G-WVP-f — ABSENCE, NUMERIC-DECREASE WHEN THE DECREASE WOULD GO NEGATIVE

Added 2026-09-23 (`24RETR-P24`, prover pass 198) — recorded reason below (§7). §8's `section-at-floor-0`
exclusion correctly found that no row can demand BOTH "strictly less than the original" AND "never goes
negative" at that input — but that conclusion is about what the EXAM can check, not about what the module
may output. This gate closes that gap under a third, satisfiable property: at any input where a
sub-pattern's decrease would go negative, the `numeric-decrease` member must be **OMITTED** from
`perturb_classes()`'s returned list entirely — not present with a negative value, not present clamped to
a floor that makes it byte-identical to the original (which G-WVP-e's own boundary check would separately
reject at any input it does cover). This mirrors the pattern `_entity_members` already uses for
`entity-swap` (§0: "a claim with no recognizable entity token yields no `entity-swap` member" — omission
for an inapplicable class is already this CONTRACT's own established idiom, not a new concept).

For `section` at matched value `0` (`"Per section 0 of the appendix."`): `perturb_classes()` must still
return a `numeric-increase` member (unaffected), and must NOT return a `numeric-decrease` member at all.

For `section` at matched value `5` (`"See section 5 of the policy for details."`, CONTROL): the
`numeric-decrease` member must be PRESENT, strictly less than the original, and non-negative — pinning
that this gate does not degrade into "omit `numeric-decrease` unconditionally," which would trivially
pass an implementation that never emits the class at all.

**This gate is RED at HEAD for the honest reason.** `perturb.py`'s `_numeric_members` has no code path
that omits the decrease member for any sub-pattern at any input — new exam surface for the builder to
green, not a re-litigation of §8/`G-WVP-e`, which stays exactly as accepted (its own `section-at-floor-0`
exclusion is correct on its own terms and is not reopened by this section).

## §7 change-log

| date | change | reason |
|---|---|---|
| 2026-09-23 | created | `24RETR-P22` (prover pass 193, audit-independently reproduced), `D-22` Part A (delegated ruling). Reviewer lane, gate-first — implementation does not exist yet, all four gates RED for the honest reason. |
| 2026-09-23 | acceptance mutant pass, 4/4 | `eval/wrongvalue_perturb/perturb.py` landed (builder lane) and all four gates went GREEN. Reviewer lane: one real-bug mutant per gate (`gates/wrongvalue-perturb/mutants/g-wvp-{a,b,c,d}-*`) — drop the entity-swap union member (`G-WVP-a`), reuse the increase branch's arithmetic for the decrease member (`G-WVP-b`), let the entity-swap also drift an unrelated year (`G-WVP-c`), stamp `time.time()` into the tag field (`G-WVP-d`, the exact antipattern CONTRACT §4 names). Each verified GREEN-before/RED-after by hand (`git diff`-confirmed apply, `go test -tags gate -v`, `git diff`-confirmed clean restore) — not via `scripts/mutants.sh --apply-all`, which false-positived SELF-MUTATION and failed its own tree-restore check on this unit, because the unit's own CONTRACT/tests are themselves still uncommitted against HEAD (the standing `D-24` backlog), so `git diff HEAD` includes the whole unit as "changed" independent of any mutation. Recorded as a fresh observation, not silently routed around — see `REVIEW-r220`. |
| 2026-09-23 | added §8 / `G-WVP-e` | `24RETR-P23` (prover pass 197, OPEN, MED): the acceptance mutant pass could not have caught this — its four mutants each target a *labelled* defect the CONTRACT already named, none targets an *existing* implementation's untested boundary. `G-WVP-b`'s single year-fixture check does not generalize the "strictly LESS" property to `section`/`count`; `section`'s floor(1) collides with realistic minimum input (sections routinely start at 0 or 1), producing a `numeric-decrease` member byte-identical to the true claim, or numerically GREATER while still labelled "decrease". This is the legitimate exception to "gates are frozen once code exists" (docs/03 §4): the gate did not change, a genuine coverage hole the acceptance pass exposed is being closed. `G-WVP-e` is RED at HEAD for the honest reason (the underlying `perturb.py` defect is real and unfixed) — this is new exam surface for the builder to green, not a re-litigation of the existing four gates, which stay exactly as accepted. |
| 2026-09-23 | builder fix + reviewer follow-up on `G-WVP-e` | Builder (`REPORT-24RETR-P23-builder-section-floor.md`) removed `section`'s floor clamp entirely (unconditional subtraction, all three sub-patterns), fixing `section-at-floor-1` but leaving `section-at-floor-0` RED for an argued reason: the fix's mathematically-correct `-1` result satisfies "strictly less" but the gate's own extraction helper (`sectionOrGenericNumber`) could not parse a negative number, and separately `-1` violates §2's own "never goes negative" text — the row demanded two jointly-unsatisfiable properties at that one input. Reviewer this round: (1) confirmed live that `perturb.py`'s `-1` is mathematically correct but unrepresentable as a plausible "wrong value" without going negative; (2) rejected sign-parsing the extractor (would certify a §2-violating output as passing); (3) dropped the `section-at-floor-0` row per option 3 above, redefining `section`'s realistic minimum as `1`; (4) added an explicit non-negative check to `G-WVP-e` itself so §2's "never goes negative" promise is now independently gated, not merely assumed; (5) repaired `mutants/g-wvp-b-*`'s anchor (`dec_value = max(floor, value - delta)` no longer exists post-fix; re-anchored on the current unconditional line, same mutation intent) and re-verified it GREEN-before/RED-after by hand; (6) authored and hand-verified `mutants/g-wvp-e-section-floor-reintroduced` (reintroduces the exact historical defect). All 5 gates GREEN, all 5 mutants RED-verified by hand (the `scripts/mutants.sh --apply-all` staged-tree false-positive from the prior round still applies — see r220's note above, unchanged cause). Full reasoning: `REVIEW-r224.md`. |
| 2026-09-23 | added §9 / `G-WVP-f` | `24RETR-P24` (prover pass 198, OPEN, MED): falsified the very fix that closed `24RETR-P23` — `perturb_classes("Per section 0 of the appendix.")` measured live returning a `numeric-decrease` member reading `"section -1"`, a direct §2 violation on an input §1's own reachability prose calls ordinary. §8's `section-at-floor-0` exclusion was right that no row could pass demanding "strictly less" AND "non-negative" jointly at that input — but that only narrowed what the EXAM checks, not what the MODULE may emit, so the real defect kept shipping unnoticed. `G-WVP-f` gates a third property instead of re-litigating that pair: omission. RED at HEAD for the honest reason — no code path in `perturb.py` omits the member; new exam surface for the builder, `G-WVP-e`/§8 untouched and not reopened. |
| 2026-09-23 | builder fix + acceptance mutant pass, `G-WVP-f` | Builder (`REPORT-24RETR-P24-builder-decrease-omission.md`) restructured `_numeric_members` to omit `numeric-decrease` when `dec_value < 0`, the same omission idiom `_entity_members` already uses — `G-WVP-a` through `G-WVP-e` unaffected. Reviewer this round: (1) authored `mutants/g-wvp-f-decrease-guard-removed` (drops the new `>= 0` guard, reproducing `24RETR-P24`'s exact measured defect); (2) `mutants/g-wvp-d-nondeterministic-tag`'s anchor had rotted against the fix's restructured `return` (single literal list → `members = [...]` + conditional append) — repaired, same mutation intent, re-anchored on the current shape. All 6 gates GREEN; **all 6 mutants RED-verified via a clean `sh scripts/mutants.sh --apply-all gates/wrongvalue-perturb` run** — the first round for this unit where the automated sweep ran clean rather than hitting the SELF-MUTATION false-positive: committing the mutant files to HEAD before the sweep (rather than leaving them uncommitted behind the now-resolved `D-24` staging wall) meant `git diff HEAD` no longer saw the whole unit as dirty independent of the mutation. `24RETR-P24` closed. |
