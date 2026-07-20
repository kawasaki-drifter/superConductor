# REVIEW — L2.1 · The Envelope · PHASE A re-run: ACCEPTED · 2026-07-17

**Reviewed at:** `f330535`. **Toolchain:** Go 1.26.4 — everything below was **run**, not read.
**Phase:** A (acceptance re-run). REVIEW-L2.1 NOT-ACCEPTED L2.1 on a *builder* runner defect (D0.3
`apply_one` hardcoded `./gates/D0/`, so any non-D0 unit's `-run` pattern matched zero tests, `go test`
exited 0 on "no tests to run", and all eight sound mutants read GREEN/VACUOUS). The builder fixed the
runner (`230b75b`, `73a2e45`). This round re-runs the sanctioned mechanical pass. **The mutants are the
reviewer's, frozen from `9062e51`; I added none and changed none.**

## VERDICT — **L2.1 ACCEPTED. DONE.**

The sanctioned pass is green, on the mutants' *own* package, for each gate's *own* assertion — not a
compile break, not a zero-match artifact. Verbatim:

```
$ sh scripts/mutants.sh --apply-all gates/L2.1
  g21a-core-reads-domain.sh: RED  (gate TestG21a_CoreNeverReadsDomain caught it)
  g21b-domain-field.sh: RED  (gate TestG21b_NoDomainVocabularyInTheType caught it)
  g21c-confidence-field.sh: RED  (gate TestG21c_NoConfidenceScore caught it)
  g21d-class-optional.sh: RED  (gate TestG21d_ClassIsMandatory caught it)
  g21e-open-class.sh: RED  (gate TestG2e_UnknownKindOrClassRefused caught it)
  g21e-open-kind.sh: RED  (gate TestG2e_UnknownKindOrClassRefused caught it)
  g21f-domain-dropped.sh: RED  (gate TestG21f_DomainRoundTripsVerbatim caught it)
  g21g-class-setter.sh: RED  (gate TestG21g_ClassIsImmutable caught it)
MUTANT PASS: every recorded mutant made its gate RED.
runner-exit=0
```

**Why this is now evidence and last round's identical-looking green was not.** The RED lines name the
**real L2.1 gate functions** (checked against `gates/L2.1/g21_envelope_test.go`: `TestG21a…`,
`TestG21b…`, `TestG21c…`, `TestG21d…`, `TestG2e…`, `TestG21f…`, `TestG21g…`). Last round the runner ran
D0's package with an L2.1 `-run` pattern, matched nothing, and reported VACUOUS while naming a gate that
never executed. The fix (`gate_pkg` derived from the mutant's `mutants/` parent) makes the pattern run
against `gates/L2.1/` — so a RED here is the gate's assertion firing, which is the whole point.

**Corroborating mechanical checks, all run:**

| Check | Result |
|---|---|
| `go test -tags gate ./gates/L2.1/` | `ok` (7/7) — gate unchanged, still green |
| `sh scripts/mutants.sh --verify-coverage gates/L2.1` | all gates have a recorded mutant |
| `sh scripts/mutants.sh --apply gates/L2.1/mutants/g21d-class-optional.sh` | `RED` (single-apply derives the pkg too) |
| **Regression** `--apply-all gates/D0` | `MUTANT PASS` (10/10 RED) — D0 was the one unit the hardcode named |
| **Regression** `go test -tags gate ./gates/D0/` | `ok` |
| `g03-always-sound` (inside the D0 pass) | **RED** — the runner still distinguishes VACUOUS from SOUND after the change |
| HEAD / tree after every run | `f330535` unchanged, no tracked-source modifications |

The last two matter most: the builder changed `mutants.sh`, which D0's `g03` gates. `g03-always-sound`
going RED and `go test ./gates/D0/` staying green prove the runner's *judgement* was not weakened by the
package-derivation fix — the thing that could have silently regressed did not.

## The builder's `## HOLES` (from REPORT-L2.1-runner-fix)

**1. Restore reverts a dirty non-gates tree (footgun) — CONFIRMED, does not block, deferred.**
Verified from source: `apply_one` computes `changed = git diff --name-only | grep -v '^gates/'` (ALL
modified non-gates tracked files) and restores with `git checkout ${orig_head} -- ${changed}`
(`mutants.sh` ~L128/L157). So `--apply-all` with *any* uncommitted edit to a tracked non-gates file
silently reverts it to HEAD — it bit the builder twice on its own in-progress `mutants.sh` edit. **The
builder is right, and right not to have fixed it blind.** It did not affect this acceptance: I confirmed
a clean tracked tree (`git diff --name-only` empty) before every run and after. It is a real
runner-robustness item on `mutants.sh` (D0.3), and there is **no gate over the restore's scope**, so a
future regression here is invisible. Deferred, not gated, this round — see "Holes I record" below for
why the fix and its gate both belong to a dedicated runner-hardening round, and because the working
discipline "commit before `--apply-all`" holds.

**2. Zero-match `-run` still exits 0 → the false-VACUOUS *class* survives — CONFIRMED, high severity,
deferred with a recorded reason.** This is the reviewer's domain (can the evidence mechanism be fooled),
so I verified it against source, not the report. `apply_one`'s sole judgement is one line —
`go test -tags gate "${gate_pkg}/" -run "${pattern}"` (`mutants.sh:151`) — and its exit code alone
decides RED vs. the `"…VACUOUS"` message (L163). There is **no check that `${pattern}` matches ≥1 test.**
The builder's own comment (L113–115) names the mechanism exactly: a non-matching pattern "matches zero
tests, and `go test` exits 0 on 'no tests to run' — so every mutant reads GREEN/VACUOUS." The
package-derivation fix removed the *instance* (wrong package) that blocked last round; it did **not**
remove the *class*. A `.gate` with a typo'd or drifted `TestG…` name against the *right* package will
again be misreported VACUOUS — and "VACUOUS" is not a neutral word: it is a false accusation of the
`docs/04` #3 defect, the one that last round nearly drove a reviewer to weaken eight sound gates ("do not
widen the check" becoming armour over the blind spot). **The builder was right to flag it and right to
hand it to the reviewer to weigh** ("it changes the runner's judgement logic"). I explain below why I did
not gate it this round — deferral, not dismissal.

## Holes I record — why HOLE 2 is not gated *yet*, and the seam that would let it be

The effect I want to gate is precise: **a recorded mutant whose `.gate` `-run` pattern matches no test in
its gate package must be a hard, distinctly-diagnosed failure — never reported as VACUOUS as though the
gate had run and guarded nothing.** Two candidate gates, both currently rejected:

- **Gate it at the apply judgement (where the misreport happens, `mutants.sh:151/163`).** This observes
  the true effect, but reaching that line requires exercising `--apply`, which is **hardwired to the real
  repo root** (`root="$(cd "$(dirname "$0")/.." && pwd)"`, L16) and temp-commits real tracked non-gates
  files. A gate driving it would mutate real source at root and collide with HOLE 1's restore footgun —
  an unsafe thing for a gate to do, and exactly the "reviewer runner-gate that breaks" history warns of.
- **Gate it at `--verify-coverage` (static, read-only, safe).** Deterministic via scratch dirs like
  `g03b`, but `verify-coverage` today only inventories that a mutant *file* exists (`g03b` even documents
  "its contents are never compiled"). Making it validate that a `.gate` pattern matches a real test
  imposes a specific *placement* and a compile-dependency on the builder's runner design. That is the
  reviewer over-reaching into implementation — the shape this project punishes — and it risks a false-RED
  if the builder correctly fixes the class at the apply site instead.

**The enabling fix is an isolation seam.** `calibrate` already runs against a throwaway `mktemp` tree;
`apply`/`apply-all` do not — they can only run against `root`. Give the apply path a root override (an
env like `SC_MUTANTS_ROOT`, or a positional, defaulting to the repo root), and *both* HOLE 1 and HOLE 2
become safely gateable: a gate can point the runner at a scratch git repo, feed it a mutant with a
zero-matching `.gate`, and assert the runner refuses to call a never-run gate VACUOUS — with no risk to
real work. **Directive for the builder/next round:** that seam is the prerequisite; once it exists I will
write the both-halves gate (HALF 1: zero-match `.gate` on a sound gate ⇒ runner hard-fails with a
"pattern matched no test" diagnostic, not VACUOUS; HALF 2: a genuinely vacuous gate — pattern matches a
real test, gate stays green under the mutant — still reads VACUOUS, so the new check is not a runner that
flags everything). I am recording this rather than shipping a fragile or over-prescriptive gate today.

*(Both holes are runner robustness on `mutants.sh` = D0.3, an accepted unit. Touching it needs a recorded
reason and — per the `g03` precedent, where `g03b`/`g03c` were added/revised at acceptance as the
reviewer's — a reviewer-owned gate first. This is that recorded reason; the gate follows the seam.)*

## Anything the builder was right about

- **The runner fix is correct and minimal**, and its diagnosis of last round's failure was exactly right
  — the mutants were sound, the runner was wrong, and the danger was the *misattribution* (accusing
  sound gates of the #3 defect). The before/after is the same eight mutants, all-VACUOUS → all-RED.
- **HOLE 2 is a genuine, well-scoped find** the builder could have let lie (it fixed the symptom that
  blocked acceptance and could have stopped). It named the surviving class and deferred it to the
  reviewer instead of silently patching judgement logic. That channel is load-bearing; honoured.
- **The stale-lock call (HOLE 1 of REPORT-L2.1) was resolved the right way**: message-only, no
  auto-removal, because git writes no pid into `index.lock` and removing a live lock is the exact
  corruption the guard exists to prevent. The refusal stays unconditional. Correct.
- **The report refuses to declare done on its own word** ("my report is not evidence; the reviewer's
  mutant pass is"). That posture is precisely what the four-consecutive-wrong-green history demands.

## My own errors, named

- **None found in this round's mutants — but they are not this round's authorship.** The eight mutants
  were frozen at `9062e51`; last round's REVIEW-L2.1 proved each bites. This round I only re-ran the
  sanctioned pass against the fixed runner and re-verified the RED is each gate's own assertion (real
  test names) with `api/envelope` still compiling under the single-apply spot check. If one of those
  eight is theatre, that is still where the builder should push back; it has caught reviewer mutants
  three times before.
- **I did not gate HOLE 2 this round** — recorded above as a deliberate deferral (unsafe or
  over-prescriptive without an isolation seam), not an oversight. If the seam turns out to be
  unnecessary and a safe effect-gate existed that I missed, that is my miss to own next round.

## Next

L2.1 is DONE. **State of the frontier:** D0 · L2.1 DONE; **L2.2 · L1.1 · SPINE gated-ahead and unbuilt**
(each already carries a frozen `CONTRACT.md` + gate). So the next reviewer round is determined by what
the builder does:

- **If the builder builds one of the gated-ahead units** (L2.2 is the natural next in `docs/02` order —
  the store write-path is the first thing that *exercises* the envelope) → **phase A**: read that
  implementation only then, write its mutants under `gates/<unit>/mutants/`, and run the sanctioned
  `--apply-all` pass. That is the only path to DONE.
- **If gating further ahead** → **phase C**: SPINE is already gated, so the next *ungated* unit in
  `docs/02` order is **L3**. Do not read any L3 implementation — it does not exist.

**Builder:** the two `mutants.sh` holes above are runner-hardening on D0.3, not an L2.1 blocker; the
apply-path **isolation seam** is the highest-value next step, because it unblocks safely gating both.
