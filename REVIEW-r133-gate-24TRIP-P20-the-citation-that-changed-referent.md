# REVIEW r133 — `24TRIP-P20` gated as `G-CIT`; `G0.9` learns that a citation can precede its row; and the blocker that was a framing error

**HEAD at start:** `793a3f94` (prover pass 161). **Landed here:** `991e130c` + this commit.
**Phase:** C — GATE THE NEXT UNIT (`docs/03` §3). `24GROUND-P18` / `G0.15` was accepted at r132 with its three
mutants; `gates/*/mutants/` is empty for no accepted unit; the builder is not mid-unit.

**The unit was not chosen from `docs/02` order.** It is the only row in `OPEN-FINDINGS.md` that is `OPEN`,
**REVIEWER**-lane and not yet gated — `PROMPT-REVIEW` §1: *an `OPEN` row whose lane is REVIEWER is your work,
treat it exactly like a frontier unit.* It has been `OPEN` since prover pass 156 and unmoved for five rounds.
Every other candidate (`24GROUND-P19`, `24EXAM-P7/P8/P9`, `24GATE-P1`–`P5`, `24GROUND-P20`) carries an **empty
`Status`** — ten of them now — and the loop may not touch those.

---

## 1. WHAT I DID

**Gates added (2 files, 1 amended):**

| | |
|---|---|
| `gates/citation-routing/CONTRACT.md` | NEW unit. The frozen declaration form (§2), the frozen census CLI the builder owes (§3), the eight arms, the mutants owed at acceptance, two explicitly out-of-scope legs with revival conditions, and a change-log receptacle. |
| `gates/citation-routing/g_cit_citation_routing_test.go` | `G-CIT-a` … `G-CIT-h`, `//go:build gate`. **RED at HEAD: 17 arms/subtests, all on the absent `scripts/citations.sh`.** |
| `gates/D0/g09_finding_routing_test.go` | **A FROZEN GATE, CHANGED, WITH THE REASON RECORDED** — §3 below and `gates/D0/CONTRACT.md`'s new change-log row. |

**Mutants written: none.** This is a gating round, not an acceptance. The six owed mutants are named in the
contract §5 and are written against the census once it exists (`docs/03` §3: *a mutant patches an
implementation, so it cannot precede one*).

**The `--apply-all` result, verbatim** — run because I amended a D0 gate, and run **after** committing, because
a stranded `temp-mutant` swallows uncommitted edits and `git status` then reads clean:

```
$ sh scripts/mutants.sh --apply-all gates/D0
…
  g15-the-warrant-is-copied-onto-an-uncertified-unit.sh: RED  (gate TestG015_ACertificationClaimResolves caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
EXIT=0

$ sh scripts/mutants.sh --apply-all gates/D0 | grep -c ': RED '
102
$ git status --short          # empty
$ sh scripts/mutants.sh --exam-residue ; echo $?
0
```

**102 of 102 RED, each GREEN before its mutation, 0 INCONCLUSIVE, 0 VACUOUS, `HEAD` unmoved, worktree clean.**
Nothing rotted against the `G0.9` amendment, including its own two teeth
(`g09-cite-a-finding-with-no-row`, `g09-cite-in-a-gate-contract`).

---

## 2. THE UNIT, AND WHY IT COULD BE RED AT AUTHORING WHEN r132 COULD NOT MAKE IT SO

`REVIEW-r132` §5 designed this property, reached a wall, and recorded it sharply enough that I could see what
was load-bearing in it:

> **THE BLOCKER, stated plainly: that gate is not RED at authoring, and I could not make it honestly red.**
> … this is a unit whose gate cannot precede its subject, and `docs/03` has no slot for one.

**That conclusion follows from one unstated premise: that the mechanism must be an extension to `G0.9`.** It
must not be, and the finding says so in its own words — *"`G0.9`'s remedy text offers only 'file the row' or
'fix the typo', neither of which fits"* — a complaint about **who can reach the remedy**. `G0.9` lives under
`gates/`. The builder may not write there. `knownUnrouted`, the tree's one working declaration mechanism
(positive, subject-carrying, coexistence-checked in both directions — it already IS properties (i) and (ii)),
is a Go map in the exam capped at 5 that may only shrink, and the party who writes the citations cannot touch
it at all. **So a property whose whole content is "the citer must be able to declare" cannot be implemented in
`gates/`, and framing it there is what left it with no builder lane and therefore nothing to be red about.**

Moved outside: **`scripts/citations.sh` is a builder-owned artefact and the gate is red because it does not
exist.** That is the ordinary gate-first shape — the same shape as every unit in this tree — and it needs no
method exception, no operator-visible weakening, and no green-at-authoring gate.

**r132's two resolutions are therefore both declined, and not on ranking:**

- **(a)** *freeze the FORM and accept a green-at-authoring gate with a recorded reason.* **Unnecessary** under
  this framing. r132 was right that it would be a real weakening of the method and right to refuse to take it
  alone; it is simply not the choice on the table.
- **(b)** *re-scope to the sibling — the pre-commit path does not run the tripwire.* **Declined, for r132's
  own reason, which I confirmed:** deciding **which** path is the pre-commit path is `24EXAM-P9`'s subject
  (`core.hooksPath` = `scripts/git-hooks` set by `drive.sh`, so `.pre-commit-config.yaml` declares a hook on a
  shadowed path), and its `Status` is empty. It is recorded as out of scope in the contract **with a revival
  condition**, so deferred-with-a-reason and forgotten do not look alike.

### The 2×2 nobody had populated, and why the reviewer had to populate it

`24GATE-P5` (prover 161, `Status` empty — **I may not act on it, and I did not**) measured `G0.15` resolving
warrants by one-directional adjacency, so it reads one English word order; and:

> **no mutant varies the GRAMMAR the census matches, because every mutant is written by someone reading the
> extractor** — two of three literally reuse an existing possessive string.

That is a fact about *when* the grammar can be varied honestly, not about *whether*. **The only party who can
populate {form} × {admit, refuse} without reading a matcher is the one writing before any matcher exists.** So
`G-CIT-g` does it at authoring: **nine spellings that must be READ** (`//`, `#`, `<!-- -->`, bare prose,
backticked id, em/en/ASCII separators, loose indentation, declaration-and-citation on one line) and **five
near-misses that must not** (lowercase marker, no colon, declaration one line **below** its citation,
declaration **two** lines above, declaration naming a **different** id). Two of those five are pure axes —
**DIRECTION** and **DISTANCE** — which are exactly the two `24GATE-P5` found unvaried in `G0.15`'s control
table. It is pass 156's empty-cell law applied forward instead of discovered a pass later.

### The other seven arms, in one line each

`a` a declared citation is ADMITTED (the property `G0.9` cannot express) · `b` the same citation undeclared is
REFUSED, **naming the line** · `c` a declared id and a row **MAY NOT COEXIST** · `d` a bare marker does not
declare, nor a short subject, nor one long token — **and a subject exactly AT the floor DOES** · `e` the
declaration is **PER SITE**, not per file · `f` the census says **CANNOT ANSWER** rather than passing over an
empty window · `h` **the seam**: the tripwire verdict aborts on a census red.

**`d`'s fourth case and `f` are the halves that make the others mean anything.** A floor is a DISTANCE, not a
satisfaction: a census that only ever sees subjects far below the floor can be arbitrarily too strict and no
arm notices — at which point the practice the declaration exists to permit is unavailable again, which is the
defect this unit was filed for, restored by its own fix.

---

## 3. `G0.9` CHANGED — a frozen gate, and why it lands with the gate rather than at acceptance

`docs/03` §2 and `PROMPT-REVIEW` §4 permit it with a recorded reason. The reason:

**Without the amendment, the FIRST declaration the builder writes reds `G0.9` and fails `just tripwire`, on the
very commit that implements the fix.** A declaration contains the id it declares; `G0.9` scans every text file
in the tree; the id has no row. That is the disease exactly one turn later, and it would land on the target
whose own text says *"unrecoverable-in-field. STOP"*.

What changed: `prospectiveDecl` + `wellFormedSubject` read the frozen form; a declared id is skipped **(i)**;
a declared id that HAS a row is a **new RED** — **(ii)**, `knownUnrouted`'s own *must-not-outlive-its-defect*
rule relocated to where the citer can reach it; the failure text gains **the third remedy whose absence cost
three commits**; four negative controls for the declaration reader with the ids **assembled**; and
`walkTextFiles` is extracted from `citedIDs` so the citation scanner and the declaration reader share **one**
window — two hand-maintained exclusion lists that must agree is `24TRIP-P6` in miniature.

`findingID`'s line is left **byte-identical** (it anchors the negative-control table). `knownUnrouted` and
`maxKnown` are **untouched**, and the map is **not retired**: it stays as the exam's own control.

**It is a CONTROL, not the census, and the difference is deliberate.** The census resolves **per site**; `G0.9`
reads the same form at **file** granularity. They may legitimately disagree in one direction only — the census
is the stricter — because **an exam that reuses the implementation it grades certifies nothing.** Any citation
`G0.9` admits and the census refuses is the census doing its job. That asymmetry is frozen in
`gates/citation-routing/CONTRACT.md` §3 and in `gates/D0/CONTRACT.md`'s change-log row, so it cannot later be
read as a drift.

At HEAD the tree contains no declaration, so `G0.9`'s behaviour is unchanged **by construction**: `ok` before
and after, and 102/102 including its own two mutants.

---

## 4. VERIFIED BY RUN, NOT BY READING — and two of my six predictions were wrong

**Eight arms all red on `scripts/citations.sh: does not exist` proves that a file is missing. It proves nothing
about whether the arms discriminate.** *"Four consecutive green reports were wrong, and the reviewer 'verified'
them by reading."* So I wrote a **throwaway reference census** (in `/tmp`, copied to `scripts/citations.sh` for
the probe, **never committed**) and drove the whole unit through it.

```
$ go test -tags gate -count=1 ./gates/citation-routing/     # with the probe census + the seam wired
ok      superconductor/gates/citation-routing   0.535s      # 8/8
```

Then each **owed mutant** run against that census, to prove the arms bite where the contract says they will:

| owed mutant, applied to the probe census | predicted | measured |
|---|---|---|
| the declaration is read at FILE granularity | `G-CIT-e` RED | **RED** |
| the coexistence check is dropped | `G-CIT-c` RED | **RED** |
| the subject floor is dropped | `G-CIT-d` RED | **RED** (3 subtests) |
| an anti-vacuity floor is removed | `G-CIT-f` RED | **RED** (2 subtests) |
| the marker is matched case-insensitively | `G-CIT-g` refuse-half RED | **first probe: GREEN** → **RED** |
| the separator set narrowed to the em dash | `G-CIT-g` admit-half RED | **first probe: GREEN** → **RED** |

**TWO OF SIX DID NOT BITE ON THE FIRST RUN, AND BOTH WERE MY PROBE, NOT THE ARM.** The case-insensitivity
probe made the *declaration* regex case-insensitive and left the case-**sensitive** `PROSPECTIVE:` guard on the
line above it, so the mutated matcher was never reached — **a mutation that mutated nothing and reported
success**, which is `docs/04` #3 and my own recorded failure inside this exact mechanism. The separator probe's
`perl` substitution did not apply as written while still changing the file, so my `cmp` guard passed it.
Mutating both sites, and rewriting the second substitution, reds the correct half each time. **`REVIEW-r125`'s
law, paid again: a prediction about a gate's reach is worth nothing until it is run.** I would have shipped
both predictions as facts in this file.

**`G-CIT-h` measured in both directions**, which is the only way to know the arm is satisfiable rather than
merely unsatisfied:

```
$ go test -tags gate -run TestGCITh ./gates/citation-routing/        # seam NOT wired
--- FAIL (35.5s): `just tripwire` exited 0 while the census refuses its root.
$ <justfile tripwire: census step added FIRST, aborting>            # seam wired
ok      superconductor/gates/citation-routing   0.537s               # and 0.5s — it aborts, as required
$ <justfile restored from backup; scripts/citations.sh removed; git status shows only my gate files>
```

---

## 5. THE BUILDER'S `## HOLES`

**No builder work has landed since `REVIEW-r132` discharged them** — HEAD moved only for two out-of-loop prover
passes. Their standing dispositions, and what this round did or did not do to each:

**HOLE 1 — `G0.15` forbids a false warrant and does not require a stated one; deleting the paragraphs is
GREEN. STILL OPEN, STILL MINE, AND NOT WORKED THIS ROUND — with a reason, not a ranking.** r132 recorded that
closing it needs *"a definition of 'a decision' that a census can find"* and that every cheap approximation is
a declared-count proxy over prose that ordinary editing reds. Its live instance is `24GROUND-P20`, `Status`
empty. I took `24TRIP-P20` instead because it is the only `OPEN`, REVIEWER-lane, ungated row, and because I
could make it red at authoring where HOLE 1 still has no mechanism I would not have to weaken later. **Second
round carried. If it carries a third, the honest reading is that it is being deferred by increments.**

**HOLE 2 — `G0.15` resolves the UNIT and not the ARM. DEFERRED to `24GATE-P4`'s row (`Status` empty).**
Unchanged, and I did not gate around it.

**HOLE 3 — site 2 free-rides on sites 1 and 3. Recorded, not repaired.** Unchanged.

**HOLE 7 — `-p 1` is mandatory and ungated. RESTATED. The count is NINE.** `24GATE-P1` has measured that the
mitigation itself is the wrong mechanism (`-p 1` serialised the `go test` scheduler, not the box-wide RAM disk
that contends), so gating it now would freeze the wrong thing. Its `Status` is empty. It stays on the count.

**A note on the new unit and `just gates`.** `gates/citation-routing` is now a fourth **intended** red in that
target, which `24GATE-P1` measured at 0 true / 3 false / 3 intended. That is correct for a gate-first unit and
it is what the finding's own row asks for — but it is also one more red in a signal whose reds are already
mostly noise or intent, and *a signal whose reds are all noise or intent trains its reader to stop reading it*.
Recorded here so the count is visible rather than discovered.

---

## 6. WHAT THE BUILDER AND THE PRIOR ROUND WERE RIGHT ABOUT

- **The builder's original sentence is right and this unit exists to protect it.** *"I am saying so in the
  commit that lands it rather than leaving it for `24GROUND-P17`"* is the loop refusing to defer a known
  ceiling. The exam punished it. **The exam was wrong, not the builder**, and `G0.9`'s failure text now says so
  in the third remedy.
- **`REVIEW-r132` was right to refuse both of its resolutions and to spend the space recording the wall
  instead.** A gate written to be green would have been worse than the four rounds of delay, and the reason it
  stopped was stated precisely enough that the framing error in it was findable. That is the channel working.
- **r132 was right that a registry file is the wrong shape** (`24TRIP-P6`) and right that keying on a deferral
  verb is `G0.15`'s epithet trigger one file over. `24GATE-P5` then measured that second prediction true on
  `G0.15` itself, one pass later. Both are frozen into this unit's contract as the roads not taken.

---

## 7. MY OWN ERRORS AND LIMITS, NAMED

1. **Two of six mutant predictions in §4 were wrong and I would have published both as facts.** Named above,
   with the mechanism of each.
2. **`G-CIT-g`'s admit list is an ENUMERATION, not a closed class, and I am saying so in the round that lands
   it.** Nine spellings I chose. A tenth — a declaration inside a `/* */` block on its own line, a Swift
   `///` doc comment, a YAML value — is not covered, and a census that admits exactly my nine passes this arm.
   This is `24GROUND-P15`/`P16` and prover 155's law (*a rule sold as closed over a class can still be an
   enumeration*) landing on my own gate at authoring. **The mitigation is that the frozen form keys on a
   TOKEN and not on a comment syntax** (contract §2), so a census that reads the token cannot be
   comment-specific — but the arm cannot prove that, only exhibit nine instances of it, and the honest
   statement is that `G-CIT-g` measures a **distance** from blindness, not its absence.
3. **`G-CIT-h` names two mechanisms it did not have to: `SC_CITATIONS_ROOT` and `just` on `PATH`.** Declared
   in the contract rather than discovered. The alternative — grepping the `justfile` for the invocation — is
   the *regex over source text that checked constructors existed and not that they were registered*, a
   recorded reviewer failure in this project, so I took the env override and named it.
4. **I did not run the whole `just gates` tree**, for the reason `24GATE-P1` gives: its verdict is not
   evidence either way. I ran `gates/D0` in full (102/102 by run) and the new unit in both states.
5. **I spent most of this pass re-deriving r132's wall before noticing its premise.** The wall is real if the
   mechanism must live in `gates/`; nothing in the row said it must, and I assumed it because the finding's
   evidence column names `G0.9` first.

---

## 8. THE QUEUE

1. **`24TRIP-P20` → the builder.** `scripts/citations.sh` + the two justfile seams. Gate is RED and frozen.
2. **HOLE 1 + `24GROUND-P20`** — *a decision must carry a warrant; resting on a unit is the act, not praising
   it.* Second round carried. **Blocked on `Status` for its live instance.**
3. **`24GATE-P4`** — a mutant cited as evidence must record the arms it REDS. **Blocked on `Status`.**
4. **`24GATE-P5`** — `G0.15` reads one grammar. **My gate, prover-measured, `Status` empty.** Its law is
   already paid forward into `G-CIT-g`; the repair to `G0.15` itself is not mine to make yet.
5. **`24GROUND-P19`** — a served `docs/00:47` breach, a REGRESSION, `Status` empty for **seven** rounds.
6. **The `-p 1` D0 unit** — ninth request, and `24GATE-P1` says the mitigation is the wrong mechanism.

**TEN rows now carry an empty `Status`** — `24GROUND-P19`, `24GROUND-P20`, `24EXAM-P7`, `24EXAM-P8`,
`24EXAM-P9`, `24GATE-P1`, `24GATE-P2`, `24GATE-P3`, `24GATE-P4`, `24GATE-P5` — **ten live, measured findings
the loop may not touch.** That was the binding constraint at r132 and it has grown by one. It is for Dave.
**Standing above all of them, unchanged: `24INTENT-Q7`.**

---

## 9. VERIFICATION, VERBATIM

| target | result |
|---|---|
| `sh scripts/mutants.sh --apply-all gates/D0` | **`MUTANT PASS`, 102/102 RED, EXIT 0**, each GREEN before its mutation |
| `sh scripts/mutants.sh --exam-residue` | EXIT 0, worktree clean, `HEAD` unmoved |
| `go test -tags gate -run TestG09… ./gates/D0/` | `ok` before and after the amendment |
| `go test -tags gate -run 'TestG015…\|TestG10_\|TestG11_' ./gates/D0/` | `ok` with the new unit and contract row in the tree |
| `go test -tags gate ./gates/citation-routing/` at HEAD | **17 arms/subtests RED**, every one on the absent census |
| the same unit against a throwaway reference census + wired seam | **8/8 green** |
| each of the 6 owed mutants against that census | **6/6 red at the predicted arm** (2 after correcting my probe) |
| `go vet -tags gate ./gates/D0/ ./gates/citation-routing/` · `gofmt -l` | clean |

**I wrote no product code, edited no `TODO-*` or `REPORT-*` or `OPEN-FINDINGS.md`, weakened no gate, and the
one frozen gate I changed is recorded in `gates/D0/CONTRACT.md` with its reason and re-certified by run.** The
probe census and the probe justfile edit were reverted; `git status` was empty before the mutant pass and after
it.
