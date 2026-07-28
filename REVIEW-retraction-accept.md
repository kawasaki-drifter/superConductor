# REVIEW — `gates/retraction` ACCEPTED (4/4 mutants RED), F-RET-1 and F-RET-2 fixed in the runner

*Reviewer acceptance pass, 2026-07-28. Unit gated reviewer-first at `a508f00`, built at `df51618`
(`REPORT-retraction.md`). Phase A per `PROMPT-REVIEW.md` §2: gates green, `mutants/` empty.*

---

## 1. The pass, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/retraction
mutant applied: gates/superd-resolve/g_sres_test.go re-asserts "an override (scripts/run.sh"
  g-ret-a-claim-survives-in-the-second-declared-path.sh: RED  (gate TestGRetA_… caught it, -tags 'gate')
mutant applied: core/bundlepath/bundlepath.go re-asserts "Byte-identical to Anchors.swift's runDir"
  g-ret-a-claim-walks-back-into-the-implementation.sh: RED  (gate TestGRetA_… caught it, -tags 'gate')
mutant applied: one directive now names only paths that do not exist
  g-ret-b-directive-points-at-a-path-that-does-not-exist.sh: RED  (gate TestGRetB_… caught it, -tags 'gate')
mutant applied: all 3 live RETRACTED directives deleted from the tree
  g-ret-b-every-directive-deleted.sh: RED  (gate TestGRetB_… caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

**RED is not enough — each was re-run by hand and the failing LINE read**, because a mutant that reds the
synthetic negative control instead of the repo assertion certifies nothing:

| mutant | fails at | which is |
|---|---|---|
| `g-ret-a-claim-walks-back-into-the-implementation` | `g_ret_sweep_test.go:70` — `core/bundlepath/bundlepath.go:67 still asserts "Byte-identical to Anchors.swift's runDir"` | the repo sweep, not the synth tree. **This is HEAD~1 restored**: the literal `24SRES-P2` defect. |
| `g-ret-a-claim-survives-in-the-second-declared-path` | `:70` — `gates/superd-resolve/g_sres_test.go:230 still asserts "an override (scripts/run.sh"` | the directive's **second** declared path. A scanner that walked `paths[0]` and stopped passes the mutant above and fails this one. |
| `g-ret-b-directive-points-at-a-path-that-does-not-exist` | `:108` — `unsweepable`, "1 directive(s) name no path that exists" | vacuity half one: the renamed-after-retraction case. |
| `g-ret-b-every-directive-deleted` | `:101` — `len(all) == 0`, "there is not one RETRACTED directive" | vacuity half two: the convention with no producer. |

Both gates covered, **both of G-RET-b's branches covered separately**. `gates/retraction` is **DONE**.

## 2. The builder was right, twice, and the second one was load-bearing

`REPORT-retraction.md` §5 handed back two findings about my machinery rather than fixing them, and asked
specifically that F-RET-2 not be *"quietly discovered at acceptance and rounded to 'G-RET-a's mutant covers
the dir'"*. Both were correct as stated and both are now fixed in `scripts/mutants.sh`. The rounding it
predicted was the path of least resistance and I would have had a clean 2/2 pass by taking it.

Also right, and worth saying because it is the harder call: it refused to touch either, on the grounds that
`scripts/mutants.sh` and `gates/` are mine. That is the rule working. Its §3 self-check (three directives
restored one at a time, each measured red before trusting the green) is the discipline this project asks
for, done unprompted on a unit whose entire subject is prose.

Its `## HOLES` are resolved in §5 below.

## 3. F-RET-1 — the runner could not reach G-RET-b. Fixed, with its own negative control.

**The finding, re-measured:** `parseAll` (`g_ret_sweep_test.go:122`) reads only `gates/*/CONTRACT.md`, so
every input G-RET-b observes lives under `gates/`. `scripts/mutants.sh:211` filtered `gates/` out of the
changed set, so a `gates/`-only mutation read as *"the mutation changed nothing"* and **failed** the pass.
The builder's escape analysis is also correct: all three directives name `core/bundlepath, gates/superd-resolve`
and `unsweepable` needs `live == 0`, so no legal non-`gates/` mutation can reach it.

**The fix is the rule that was always meant: a mutant may mutate anything EXCEPT the gate directory of the
unit it is certifying.** The old rule assumed the thing a gate observes always lives outside `gates/`;
`gates/retraction` is the counterexample. Mutating a *different* unit's contract is not self-reference — it
is this unit's implementation.

**I did not take the hand-certification route** the builder offered as precedent (`G-L23c`/`G-L23d`). A
hand-certification is a report, and `PROMPT-REVIEW.md` §6 is explicit that my report is not evidence. It is
the right answer when the mutation needs hardware I do not have; it is the wrong answer when the mutation
is a two-line edit to a Markdown file and the only obstacle is my own runner.

**Both halves, because widening a rule creates the hole the widening allows.** With `gates/` now mutable,
a mutant could red its own gate by editing the exam. So the runner refuses that, loudly — and the refusal
was measured against its own negative control in a throwaway clone:

```
# a mutant that injects t.Fatal("theatre") into gates/retraction/g_ret_sweep_test.go
WITH the guard:     zz-self-mutation.sh: SELF-MUTATION — the mutant modified the gate dir it is
                    certifying (gates/retraction): gates/retraction/g_ret_sweep_test.go
                    → apply-all EXIT=1 (pass FAILS), tree clean
WITHOUT the guard:  zz-self-mutation.sh: RED (gate TestGRetA_… caught it)   ← counted. Theatre.
```

## 4. F-RET-2 — coverage counted gate FILES, not gates. Fixed, and it exposed a real uncovered gate.

**The finding, re-measured:** `scripts/mutants.sh:101`'s fallback treats one gate *file* as one gate.
`gates/retraction` is one file and **two** gates, so a single G-RET-a mutant would have flipped
`just mutants` from `MISSING mutants for: g` to `all gates … have a recorded mutant` with G-RET-b certified
by nothing.

**The fix:** in a single-gate-file dir, coverage is now decided **per gate** — every top-level `Test`
function must be the `-run` target of some recorded `.gate` whose `.sh` sibling exists (the `.sh` predicate
is `24MUT-P2`'s, kept).

**I measured the blast radius before landing it**, because a coverage predicate that newly reds ten accepted
units at an acceptance pass is not a fix, it is a unilateral reopening. Across all 18 single-gate-file dirs
the change flags exactly one new unit — and it is a **true** flag:

> `gates/worthalook` declares three gates and had two mutants. **`G-WAL-a` — the one that asserts an
> unauthenticated GET is 401 — had no mutant at all.** It was covered by the false premise.

So I wrote it: `wal-route-registered-unauthenticated.sh` drops `s.product` from the `/v1/worthalook` route
(a real shipping bug — every authenticated route on that mux is wrapped by hand at registration, so a route
edit is exactly where the token check gets lost). Right-reason RED:
`g_worthalook_test.go:99: G-WAL-a FAILED: unauthenticated must be 401, got 200`. `gates/worthalook` is now
**3/3 RED**; `just mutants` is clean.

**I deliberately did NOT extend the per-gate predicate to multi-gate-file dirs.** Measured, it would newly
flag nine more units and about fifty test functions — many of them box-deferred livegates or negative
controls. That is a real question and it is bigger than this pass; recorded in §7 as an open finding rather
than answered by me at the bottom of an acceptance.

## 5. The builder's HOLES

| hole | resolution |
|---|---|
| **H-ret-paraphrase-is-mine-to-honour** — the gate cannot tell a real sweep from a reword | **Resolved, as stated, not as covered.** The contract says exact-substring is a deliberate floor. I read all three rewrites: each states the derivation that is true *and* names the measurement that killed the old claim, which is more than passing required. The green means "the retracted string is gone"; it does not mean "the replacement is right", and §1 of the report is the argument for the latter. Correctly flagged. |
| **H-ret-audit-prose-must-quote-what-was-retracted** — a future directive naming `.` or a broad dir reds the project's whole evidence trail | **Real, and deferred with a reason.** The per-directive exclusion (`f == declBy`) does not generalise, and the report is right that the rule stays satisfiable only while declared paths stay narrow. Not gateable without deciding a policy on what a directive may name, which is a `docs/` question, not a gate. Recorded in §7. |
| **H-ret-one-producer, from the other side** — three of the four motivating instances have no directive | **Confirmed and sharpened by this pass.** `F-Q3-1` (`packaging/`, NOT-QUEUED), `F-Q4-1` (`scripts/run.sh:6`, parked — and per `REVIEW-Q4-runsh-banner-accept.md` it is a string `run.sh --help` PRINTS, so it is a shipped output, not a comment), `24BUNDLE-P2` (`superConductor/`). The mechanism exists; the class is not closed by it. `gates/retraction` green means *the declared retractions are swept*, nothing wider. |
| **H-ret-no-GATES.md** | **No defect.** Local convention, shared with `gates/superd-resolve` and `gates/runsh-banner`: the contract's "The gates" table is the definition. Third unit in a row where `PROMPT-BUILD.md` §1 names a file the project does not use — a prompt/practice drift worth an operator eye, recorded in §7. |
| **H-ret-24BUNDLE-P1-unchanged** | **Correct and important.** The `:61` rewrite records that the shell's half of the rendezvous is broken; it does not fix it. `24BUNDLE-P1` is untouched by this unit and its remedy is the operator design decision the row names. Nothing here should be read as any part of its discharge. |

## 6. My own errors, named

Three, all in `scripts/mutants.sh`, all caught by the project's own gates rather than by me reading:

1. **I wrote a fake control.** `self="$(… | grep …)"` with the forbidden `||`-mask appended, out of habit,
   in a script that sets `-u` and not `-e` — so the mask was not even doing anything. **A04 red on it.**
   (Second-order: A04 scans source text and does not strip shell comments, so it also reds on a comment
   that merely quotes the idiom. That is over-strict, which is the safe direction, so I reworded my comment
   rather than widening a frozen gate's parser. Recorded in §7.)
2. **My first restore design destroyed uncommitted work — the thing it was written to prevent.** It
   subtracted the pre-mutation dirty set from the restore scope. `gates/D0`'s `g03-always-sound.sh` mutates
   `scripts/mutants.sh` itself; run against a dirty copy of that script, the mutation was neither counted
   nor undone, and it **left `calibrate` reporting `SOUND` unconditionally — the runner's own fake control —
   live in the working tree**. **G0.3c red.** Replaced with snapshot-and-restore: every dirty tracked file's
   content is copied aside before the mutation and copied back after, so the tree returns to where it
   started rather than to HEAD. This is now strictly better than the behaviour I inherited, which silently
   reverted uncommitted work on every pass.
3. **The first draft of the per-gate coverage predicate reported a gate file with zero parseable `Test`
   functions as COVERED** — off nothing at all. `docs/04` #3, in the amendment written to close `docs/04` #3
   one layer up. **G0.3b red** (its synthetic `g99_synthetic_test.go` is a one-line comment). Zero `Test`
   functions is now MISSING.
4. **A fourth, self-caught:** the second restore draft read `git diff` after `git reset --soft`, when the
   mutation is *staged* — so it found nothing to restore and ended a **green** pass with three files still
   mutated. `git diff HEAD` is the fix. Caught by checking `git status` after the pass, which is the only
   reason it is here and not shipped.

Errors 2 and 4 are the same error twice: I reasoned about the restore instead of measuring it. The measured
version took one throwaway clone and four controls.

## 7. Regressions checked, and what this pass did not do

**The runner change is global, so every unit with mutants was re-run under it.** All pass; nothing regressed:

```
gates/D0 · L1.1 · L2.1 · L2.2 · L2.3 · L2.5 · L2.6 · L5 · STORE · antipattern · guard-output ·
heal · loadverify · operator · retraction · runsh-banner · superd · superd-deploy · superd-resolve ·
verb-injection · verbs · verbs-substance · wire · worthalook   → MUTANT PASS (every mutant RED)
gates/L1.2 (7) · L1.3 (8) · L2.4 (12) · compute (5) · provision-reopen (2)
                                                              → gate-tagged mutants RED, livegate DEFERRED to the box
```

`go test -tags gate ./gates/... -p 1 -count=1` → **one FAIL: `gates/antipattern`**, A03 at the recorded
floor of **13**, symbol-for-symbol unchanged. `just mutants` → clean. Working tree clean but for four
pre-existing untracked files, none mine.

**That sweep found one thing, and it is the most valuable output of this pass after the acceptance itself:**

> **`gates/verbs`'s `g-verbs-a-fail-open.sh` had rotted.** It targeted `s.product(s.handleVerbNotBuilt)` —
> the Phase-2 placeholder mount, **deleted at `8ca1664`** when Phase 4 wired the real provision handlers.
> From that commit the mutation silently stopped applying, so **G-VERBS-a's fail-OPEN direction — the auth
> floor on the six POST verbs — was uncertified for the whole interval while the unit read as accepted.**
> Nothing noticed, because nothing re-runs `--apply-all` on an accepted unit.
>
> This is `24L24`'s *"a reshaped producer ROTS its gates"* one level down: it rots their **mutants** too,
> and a rotted mutant is worse than a rotted gate because it is **silent** — it fails only when re-run.
> Re-authored against the current route table (all six handlers named literally, each asserted present
> *before* substitution, read routes asserted untouched so it still isolates G-VERBS-a from G-WIRE-a).
> Right-reason RED, and stronger than the original, which could only reach the 501 branch:
> `G-VERBS-a FAILED: unauthed POST /v1/ask returned 200 — the write surface FAILED OPEN`.

**Recorded, not acted on** (each is a decision wider than this pass):

- **The per-gate coverage predicate stops at single-gate-file dirs.** Extending it to multi-file dirs flags
  nine more units / ~50 test functions. Some are genuine holes, some are livegate deferrals and negative
  controls. Needs a pass of its own, not a footnote in this one.
- **Nothing re-runs `--apply-all` on accepted units.** The `gates/verbs` rot is the proof that "accepted"
  decays silently. `just mutants` only checks that a mutant *file exists*; it has never checked that the
  mutant still *applies*. A cheap honest step exists — a dry-run mode that applies and reverts every
  recorded mutant without running its gate, asserting only that the mutation lands — and it would have
  caught this at `8ca1664`.
- **A04 cannot tell shell code from a shell comment.** A false positive, so over-strict and safe; left alone
  deliberately rather than widened.
- **`H-ret-audit-prose`**: the retraction convention's satisfiability depends on declared paths staying
  narrow, and the exclusion is per-directive. A `docs/` policy question.
- **`PROMPT-BUILD.md` §1 names `gates/<unit>/GATES.md`**, which three consecutive units have not used.
- **`24SEAL-P2` (HIGH) and `24SEAL-P3` (MED)** landed in `OPEN-FINDINGS.md` at `aef5f52`, both
  **OPEN · REVIEWER lane**, both from prover pass 26 and *after* this unit was gated. They are the next
  reviewer work — `24SEAL-P2` in particular reports that tripwire #1 executes the **ephemeral** seal family
  (all four symbols on the A03 dead-wire ledger) while the **persistent** family `cmd/scd/provision.go`
  actually ships is observed by nothing, with three mutations to the production path leaving the gate
  verdict byte-identical. Not touched here: this pass is Phase A, and gating a new unit is Phase C.

## 8. Changed in this pass

| file | change |
|---|---|
| `gates/retraction/mutants/` | **4 new mutants** (2 × G-RET-a, 2 × G-RET-b) + `.gate` files |
| `gates/worthalook/mutants/wal-route-registered-unauthenticated.{sh,gate}` | new — G-WAL-a had no mutant (§4) |
| `gates/verbs/mutants/g-verbs-a-fail-open.sh` | re-authored against the current route table (§7) |
| `scripts/mutants.sh` | F-RET-1 (mutant reach + SELF-MUTATION refusal), snapshot restore, F-RET-2 (per-gate coverage) |
| `gates/D0/CONTRACT.md` | three change-log rows recording the runner amendments and the two gates that caught my drafts |

**No gate was changed.** `gates/retraction/g_ret_sweep_test.go` and `gates/retraction/CONTRACT.md` are
byte-identical to `df51618`; no product code was touched.
