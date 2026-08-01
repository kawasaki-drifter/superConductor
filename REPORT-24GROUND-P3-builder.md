# REPORT — `24GROUND-P3`: resolution is injective over the admitted id space, or it refuses

*Builder round b39. HEAD at start `c222ab1e`; fix landed at `d7d712a6`.*

---

## 0. RESULT, stated first

| | |
|---|---|
| **`G-L3.3f`** | **GREEN, all 4 arms** (was RED on 3 of 4). |
| **`G-L3.3g`** | **STILL GREEN, all 4 arms.** That pair was the whole difficulty and the reviewer said so. |
| **Tree-wide** | **52 ok / 1 FAIL.** The 1 is `gates/antipattern` A03, the permanent ledger, **still =14**. Prior round was 51 ok / 2 FAIL; the delta is exactly `gates/L3/l33` going green. |
| **Non-gate product suite** | `./api/... ./services/... ./cmd/...` all ok. |
| **Mutant rot I caused** | **TWO**, both in `gates/L3/l33`, measured with per-unit `--verify-applies`, reported and **not repaired** — §4. |
| **Mutant rot I did NOT cause** | **ONE**, `gates/verb-cite`, **pre-existing at `c222ab1e`, measured differentially** — §4. |
| **An operational incident** | **The tree-wide gate suite makes real commits on `main` and swept my uncommitted work into one.** §6. This is the most important thing in this report. |

**The row is not mine to close.** Green + the reviewer's mutant pass is what makes it done, and two of the
mutants that pass has to use do not currently apply.

---

## 1. WHAT I BUILT — one function, and the shape of it is the fix

`api/grounding.ResolveCitation`. The obligation is frozen on the RESOLUTION (contract amendment 2), and both
assembly sites already *share* the predicate rather than re-deciding it, so one function fixes the class.
**No frozen signature changed. `services/agent/answer.go` and `report.go` are untouched.**

**The old function was a PREFERENCE ORDER** — trim, try it, else unwrap, try that, return the first hit.
That is what made it non-injective. The forms it accepts are NORMALISATIONS, and because this package
deliberately polices no id FORM (`CitableID`, amendment 1, still the right call), two of them can land on
two *different* known chunks at once. On that input the old code did not fail — **it chose, silently.**

**The new function builds a candidate SET** and refuses unless the set has exactly one member:

| candidate | why it is a form a real producer emits |
|---|---|
| the citation **verbatim** | the id the model actually wrote — **new, and it is what fixes the whitespace half** |
| `TrimSpace(cite)` | the model emits the citation inside prose; a trailing newline is not a different citation |
| the label unwrapped | the product accepting its own rendering back (`24GROUND-P2`) |
| the unwrapped label trimmed | the same in-prose tolerance inside the delimiters |

Each is filtered through `Citable`, so the codomain is still exactly `known` — nothing was widened. Zero
candidates ⇒ refuse (dangling, exactly as before). More than one ⇒ **refuse**, which is L3.3-6.

### The candidate that was missing, and why its absence was the regression

`TrimSpace` used to run **first and unconditionally**, so a cited id that was *itself* admitted was never
asked about — it was answered with its trimmed neighbour. Adding the verbatim citation as a candidate is
what makes `known{" 4f1a ", "4f1a"}` ambiguous instead of silently resolved.

### The one-liner I did not ship, and I checked before writing anything

**"Prefer the exact match"** greens arm 2 and is wrong. In arm 1 the exact match **is the impostor**: the
raw citation `[<victim>]` is the plant's bare id and is in `known`, so exact-wins emits the plant — the
finding, unfixed. There is no ranking of these forms under which the winner is always the chunk the model
meant, because the model emitted one string and that string genuinely denotes two sources. **The shape had
to change, not the order.** I recorded this in the code, because the next round will think of it too.

### The comment correction the contract records as owed — LANDED

Amendment 2, *"A CORRECTION THE PRODUCT OWES"*. The old comment asserted the round trip unconditionally and,
two paragraphs later, that no match may let a citation designate a chunk the model never named — the second
naming exactly the failure the first permitted. It now states the precondition and the refusal, and the code
**enforces** what the comment claims instead of asserting it. `docs/04` #14.

---

## 2. THE COMMANDS, exactly as run

```sh
# BASELINE, in the LIVE tree, before any edit — reproduced the contract's table exactly
go test -tags gate -count=1 -p 1 -run 'TestGL33f|TestGL33g' ./gates/L3/l33/ -v
#   --- FAIL TestGL33f (arms 1,2,3 FAIL; arm 4 PASS)   --- PASS TestGL33g

# AFTER
go test -tags gate -count=1 -p 1 -run 'TestGL33f|TestGL33g' ./gates/L3/l33/ -v
#   --- PASS TestGL33f (4/4)   --- PASS TestGL33g (4/4)

# arm 4 re-read, not inherited: guard still ADMITS the plant
go test -tags gate -count=1 -p 1 -run 'TestGL33f/the_known_set' ./gates/L3/l33/ -v

go test -count=1 -run TestResolveCitation ./api/grounding/ -v     # builder's own, 6 tests / 4 subtests
go test -count=1 -p 1 ./api/... ./services/... ./cmd/...          # all ok
go test -tags gate -count=1 -p 1 ./gates/...                      # 52 ok / 1 FAIL (A03, =14)

./scripts/mutants.sh --verify-applies gates/L3/l33                # 2 ROTTED
./scripts/mutants.sh --verify-applies gates/L3/l34                # all 4 apply
./scripts/mutants.sh --verify-applies gates/verbs-substance       # all 9 apply
./scripts/mutants.sh --verify-applies gates/SPINE/s2              # all 5 apply
./scripts/mutants.sh --verify-applies gates/verb-cite             # 1 ROTTED — pre-existing, see §4
./scripts/mutants.sh --verify-applies gates/guard-output          # all 14 apply
./scripts/mutants.sh --verify-applies gates/L2.3                  # all 19 apply
./scripts/mutants.sh --verify-applies gates/verb-injection        # all 4 apply
./scripts/mutants.sh --verify-applies gates/superd-resolve        # all 10 apply
```

---

## 3. I PROVED THE FIX BITES BEFORE I TRUSTED ITS GREEN

My own tests are not a gate and do not count. They exist to do the thing a green cannot: show the fix bites,
and cover the classes `G-L3.3f` does not enumerate — *a fix at one site is a hypothesis about a CLASS*, and
the gate names two instances while the property is about all normalisations at once.

`TestResolveCitation_RefusesWhenTheCitationDesignatesTwoChunks`, four classes:

| class | in a gate? |
|---|---|
| the label of one chunk is the bare id of another | yes — `G-L3.3f` arm 1 |
| trimming collapses one admitted id onto another | yes — `G-L3.3f` arm 2 |
| **trimming collides INSIDE the label** (`[ x ]` vs `x`) | **no gate names it** |
| **a short human-authored id corpus** (`a1` / `[a1]`) — the shape, not the fixture | **no gate names it** |

**All four measured RED against the pre-fix resolver**, in an `rsync -a` copy with `api/grounding/grounding.go`
reverted to `c222ab1e` and my tests kept; copy destroyed after. And each case carries a **control** that
counts how many of the two single-id subsets the citation resolves against, requiring **2** — so a refusal
only counts as evidence of injectivity if each id is independently reachable. Without it the test would pass
just as well against a fix that deleted the unwrap, which is `24GROUND-P2` re-broken.

`TestResolveCitation_AgreementIsNotAmbiguity` is the other direction and it **passes on both sides of the
fix** — correct for an anti-vacuity control. Several accepted forms landing on ONE chunk is agreement; if the
dedupe were dropped, every ordinary citation in the product would count twice and dangle.

**Arm 4 of `G-L3.3f` re-measured, not inherited:** `guard.CorpusChunkForContext` still returns
`admitted=true` for the plant. So arms 1–3 are green because the **resolver** changed, not because the
known-set builder quietly started refusing the collision. That distinction is the difference between fixing
the frozen obligation and greening the gate by the route the reviewer declined to freeze.

---

## 4. MUTANT ROT — measured per-unit, reported, NOT repaired

`gates/` is not mine in its entirety, mutants included. The instrument says so itself in its own output
(*"this is the reviewer's file (docs/03-METHOD.md §3); the builder reports it and does not repair it"*). Here
are the anchors, so the re-authoring is mechanical.

**MINE — two, both `gates/L3/l33/mutants/`:**

| mutant | anchor that no longer exists | why it is intrinsic, not gratuitous |
|---|---|---|
| `g-l33e-blank-is-only-the-empty-string.sh` | `id := strings.TrimSpace(cite)` | **That line IS the defect.** Trimming unconditionally-and-first is what the fix removes; no rewrite could keep it. |
| `g-l33g-unwrap-with-its-own-delimiters.sh` | the inline `strings.HasPrefix(id, citeOpen) && …` and `inner := strings.TrimSpace(id[len(citeOpen) : len(id)-len(citeClose)])` | the unwrap moved into `unwrapCiteLabel`. Its **mutation is still exactly expressible** — arguably more cleanly, against one function whose whole job is the delimiters. |

**I did not shape the product code to preserve mutant anchor strings**, and I want that decision visible: a
fix written to keep an exam's `grep` happy is the exam learning the implementation's shape, backwards.

**NOT MINE — one, and I measured it rather than claiming it:** `gates/verb-cite/mutants/`
`g-cite-a-the-id-is-trusted-system-text.sh`, *"over-applied — the rendered citation line was disturbed"*.
**It rots identically at `c222ab1e`**, measured in a throwaway `rsync -a` copy detached at the parent, copy
destroyed. **So it has been standing uncertified since before this round and nothing found it**, because
r38's sweep covered the three units it believed the change touched. That is `H-r38-3` with a sixth instance
attached, and it argues the sweep's scope should be *every* unit with a `mutants/` dir, not the ones a round
predicts.

**`g-l33g-drop-the-resolver` survives** — it anchors on `answer.go`, which I did not touch, and its
self-check requires `func ResolveCitation(cite string, known KnownSet) (string, bool) {`, which I kept
character-exact.

---

## 5. AN INTERPRETATION I MADE, stated because it is a real choice

`OPEN-FINDINGS`'s suggested gate property reads *"for any known-set holding two distinct ids where one is
the normalisation of the other, **no citation resolves to either**."* I did **not** build that. I built the
frozen obligation, **L3.3-6**: *a citation that has more than one candidate resolution in `known` resolves to
nothing*. The difference is real — with `known{x, [x]}`, a citation of the bare `x` has exactly one candidate
and **still resolves**, where the row's looser phrasing would have it refuse too.

**I think the contract is right and the row's phrasing is the loose one.** `x` unambiguously names chunk `x`;
refusing it would deny grounding to a citation that was never ambiguous, which is `docs/01` §7's over-refusal.
`G-L3.3f` encodes the contract's version and is green. Flagging it because if the reviewer meant the stronger
reading, this is the line where the fix would be wrong, and it should not be found by accident.

---

## 6. THE INCIDENT — the tree-wide gate suite commits to `main`, and it took my working tree

**This cost me the round's only real scare and it is a hazard for every future pass.**

I ran `go test -tags gate -count=1 -p 1 ./gates/...` — the tree-wide sweep, which reads as a verification
step. It is **not read-only**. The `G0.3` exam self-gates drive `scripts/mutants.sh`, which **`git commit`s
the entire working tree as a `temp-mutant` commit and then `git reset`s back**, in a loop. The reflog shows
six such cycles.

While it was running I tried to commit. What I found:

- `git status` reported **`M scripts/mutants.sh`** — a tracked file I had never touched, carrying two
  injected `# MUTANT g03…` lines.
- **`.git/index.lock` was held** by the suite, so my commit failed.
- After I stopped the run, **`git status` was CLEAN and `git log --oneline -1` was
  `84e08ce6 temp-mutant g03i3-a-covered-gate-is-flagged.sh`** — `main` parked on a mutant commit, with **my
  entire uncommitted fix, my tests and my TODO swept inside it.**

**A clean `git status` was actively misleading here** — this is the recorded law (*a "clean tree" check MUST
include `git log --oneline -1`*) and it is the second time this shape has bitten. Recovery was
`git reset --mixed c222ab1e`, then `git checkout -- scripts/mutants.sh` to drop the mutant residue, then a
re-verified rebuild before committing. Nothing was lost, and only because the failure was loud enough to
notice.

**What I want the reviewer to take from it, since `scripts/` is not my file:**

1. **The tree-wide gate run is an exam-applying target.** `docs/03`'s "never run two exam-applying targets at
   once" should name it, because nothing about `go test ./gates/...` looks like one.
2. **It commits a builder's uncommitted work.** The instrument's protection rule reasons about `gates/`
   paths; it does not consider that the tree it snapshots may contain in-progress product code that no one
   has reviewed. A `temp-mutant` commit containing a builder's half-finished fix is a provenance hazard for
   the exam's own root of trust, which is the `24EXAM`/`24RUN` arc's whole subject.
3. **An interrupted run leaves `main` on a mutant commit with a clean status** — recorded before, unmitigated
  still. Recorded as `H-b39-5`.

---

## HOLES

- **`H-b39-1` — the fix makes a REAL citation refusable, and no doc says which way that should fall.** An
  operator whose corpus contains both `x` and `[x]` loses the citation to `x`: the claim downgrades to
  `ungrounded` (ANSWER) or the line becomes `UNKNOWN` (REPORT). That is what L3.3-6 mandates and I think it is
  right — a dangling citation is VISIBLE and a wrong one is not — but it is a **denial-of-grounding**
  reachable by one planted row: plant `CiteLabel(v)` for every chunk you want silenced and the appliance goes
  quiet about them while reporting nothing wrong. `24GROUND-P3` is stated as an integrity row; **this is its
  availability shadow, and it is the same one planted row.** The only cure is route (2), which the reviewer
  has explicitly sited elsewhere (`H-r38-2`).
- **`H-b39-2` — `Validate` is a third site and it is now provably behind the other two.** It asks `Citable`
  — membership plus identifier — and it is the check the record is judged by. It cannot see ambiguity,
  because by the time it runs the citation is already resolved. Prover pass 69 cleared it as "NOT a drift"
  and I agree **at HEAD** — but the reason it is not a drift is that nothing calls `Validate` on UNRESOLVED
  citations, and *nothing enforces that*. A future caller validating model output directly gets the old,
  non-injective semantics with no warning. **A guardrail whose safety depends on its callers' order of
  operations is one refactor from being wrong.**
- **`H-b39-3` — I did not take route (2), deliberately.** `guard.CorpusChunkForContext` admits the plant
  (`G-L3.3f` arm 4, re-measured this round). Refusing it there is "welcome and not sufficient" per the
  contract, and `H-r38-2` records that no gate observes it — but the reviewer also wrote that siting it is a
  `verb-cite`/`L2.2` question and **not this row's**. Taking it here would be me choosing the site the
  reviewer declined to choose.
- **`H-b39-4` — the whitespace tolerance has no gate for its NON-collision case.** Every `G-L3.3g` arm uses
  `known{victim}` and cites the bare or labelled form; nothing asserts that `" <victim> "` — the ordinary
  trailing-newline case, no collision — still resolves. That tolerance is the stated reason `TrimSpace` is in
  the function at all. A future fix could delete it entirely, green every gate in the tree, and silently
  re-break the prose-quoting case. My own test covers it; a gate does not. **Owed as a `G-L3.3g` arm.**
- **`H-b39-5` — the tree-wide gate run is an exam-applying target that commits to `main`.** §6, in full.
- **`H-b39-6` — `--verify-applies` is per-unit and nothing knows the unit list.** I chose nine units by
  grepping the mutant corpus for `grounding.go` symbols. That found my two rots — **and it found a third that
  a symbol-grep would have missed if `verb-cite` had not happened to mention `CitableID`.** There is no
  target that sweeps every unit with a `mutants/` dir, so the sweep's completeness is currently a function of
  how well a builder guesses. Extends `H-r38-3` from "nothing requires the sweep" to "nothing scopes it either".
- **`H-b39-7` — five untracked `drive-unmanned-*.log` at the repo root, still.** Unchanged from `H-b38-8` /
  `H-r37-7`, Q7 datum. Not mine to sweep; re-measured, still five.

---

## 7. WHAT I THINK IS WRONG — nothing in `GATES.md` or `CONTRACT.md`

`G-L3.3f` is the best gate that has been handed to me. Specifically: **arm 4 is an observation that reports
rather than requires**, so it cannot become the thing that blocks a future route-(2) fix; and **the plant is
derived from `grounding.CiteLabel` rather than written as a bracket literal**, so the gate follows the
product's delimiters instead of becoming a second author of them. Both are the kind of care that would have
prevented the defect being gated. Amendment 2's decision to put the precondition **inside** L3.3-7's
statement is the reason `G-L3.3g` is a gate and not a restatement of the implementation.

The one thing I will name, and it is §5 rather than an error: **`OPEN-FINDINGS`'s phrasing of the gate
property is stronger than the frozen obligation it became.** I built the obligation. If the row meant the
stronger reading, my fix is wrong at exactly one point and §5 is where to look.
