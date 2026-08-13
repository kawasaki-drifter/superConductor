# PROVER PASS 154 — out-of-loop falsifier

**Delta audited:** `35df2176..9b90b649` — reviewer `r125` (`db6e8181`, ACCEPTED `G-PCC` 7/7 + gated
`24GROUND-P14` as `G-PRJ`) and the builder's three-commit landing of `G-PRJ`
(`b509d9f0` plan → `ce0964a0` fixture-only stage-2 red → `9b90b649` the fix).

**Box:** go1.26.4 darwin/arm64, `just 1.55.1`, codesign identity `Apple Development: dave@davehill.org
(DUQ6HW6GK5)` present, `/usr/bin/sandbox-exec` present. Throwaway copy `/tmp/p154`, probes torn down,
live tree touched only to append this file and the `OPEN-FINDINGS.md` rows.

**ALL VERDICTS RUN, NOT READ. TWO NEW OPEN FINDINGS.**

---

## §1 — `24EXAM-P5` (HIGH, REVIEWER lane, gate first)

### THE LIVE TREE IS CARRYING AN UN-REVERTED MUTANT IN PRODUCT CODE, IT IS RED AT HEAD RIGHT NOW, AND EVERY FAST CHANNEL THE LOOP HAS REPORTS CLEAN

**This is not a reconstruction of a past incident. It is the state of the working tree at `9b90b649`
as I found it, before I touched anything.** `git status` at the start of this pass:

```
 M TODO-24GROUND-P14-builder.md
 M core/capability/capability.go      ← THIS
?? REPORT-24GROUND-P14-builder.md
```

**Where.** `core/capability/capability.go:138-141`. The diff in the tree is *exactly* the mutation
`gates/D0/mutants/g05-zero-registers.sh` applies — `Register`'s nil-handler refusal, deleted:

```diff
 func (r *Registry) Register(c Capability) error {
-	if c.h == nil {
-		return fmt.Errorf("capability: refusing a capability with no handler — construct it with New")
-	}
 	r.mu.Lock()
```

It is not the builder's work. `REPORT-24GROUND-P14-builder.md` states the landing changed nothing
outside `api/grounding/support.go`, and `TODO-24GROUND-P14-builder.md` records the unit DONE 9/9.
The mutation is **residue from a mutant run that was never restored.**

**The property claimed.** `docs/04` #3 — a capability may not exist as a name with nothing behind it.
The doc comment two lines above the deleted code still asserts it, in the present tense:

> `// Register takes a Capability — never a name. The zero value (nil handler) is refused: unexported`
> `// fields make New the only door, and a registerable zero value would be a second entrance.`

That comment is now **antipattern #5 in shipped product code** — a comment asserting behaviour the
code does not have. The irony is on the record already: `g05-accept-nil.sh`'s own header is a long
note about #5 defeating the reviewer's verification *"inside the mechanism built to enforce #5's
siblings."*

### The effect, measured

**(a) The tree is RED at HEAD.**

```
$ go test -tags gate -run 'TestG05' -p 1 ./gates/D0/
--- FAIL: TestG05c_ZeroValueCannotRegister (0.00s)
    g05_registration_test.go:77: G0.5c FAILED: the zero-value Capability registered.
FAIL	superconductor/gates/D0	0.437s
```

**(b) The blast radius is the exact historical failure the guard was written for.** My probe
(`gates/D0/zz_prover_p154_probe_test.go`, run then deleted):

```
PROBE: Register ACCEPTED a zero-value Capability. Names()=[""] len=1
PROBE: Invoke PANICKED: runtime error: invalid memory address or nil pointer dereference
```

`Names()` is what advertises capabilities to the operator, and it now lists a phantom under the empty
name; `Invoke` (`capability.go:171`, `c.h(ctx, in)`, unguarded) nil-derefs. `G0.5a`'s own comment
names the precedent: *"A previous build's ReconcileToolCatalogue was a STARTUP check; seven phantoms
shipped and were advertised to the operator anyway."*

**(c) THE RESIDUE DETECTOR REPORTS CLEAN.**

```
$ sh scripts/mutants.sh --exam-residue
EXIT=0            (silent)
```

**(d) THE PRE-COMMIT HOOK PERMITS THE COMMIT THAT WOULD BURY IT.**

```
$ sh scripts/git-hooks/pre-commit
HOOK EXIT=0
```

The hook consults **only** `--exam-residue`. So `git commit -a` / `git add -A` — which
`check-gates-protected.sh`'s own comment says *"in this project is not hypothetical"* — lands the
mutation as honest work under an honest message. That is `24EXAM-P1`'s burial, arriving through the
one door the hook does not watch.

**(e) `just tripwire` PRINTS GREEN OVER IT.**

```
TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
```

Stated fairly: the tripwire subset does not claim to cover `G0.5c`, so this is not a tripwire
regression. It is the *signal* point — the loop's fast green is available over a mutated tree.

**(f) THE ONE GUARD THAT CAN SEE IT FIRES FOR THE WRONG REASON AND NAMES THE WRONG CULPRIT.**
`core/` is in the prover guard's prefix set, so `drive.sh`'s prover-stage check does fire:

```
$ sh scripts/check-gates-protected.sh --code
REJECTED: this path set contains PRODUCTION CODE — the prover may only write findings
Offending paths:
  core/capability/capability.go
EXIT=1
```

and `drive.sh:302` halts the loop with **"drive: THE PROVER TOUCHED CODE OR gates/. It may only
write findings. Stopping."** — a false accusation against the one role that did not do it. The
operator reads a prover violation, and the actual defect (an un-restored mutant) is never diagnosed.
**A guard that fires with the wrong diagnosis is worse than one that stays silent: it terminates the
investigation with a wrong answer.**

### Why the gate and its mutants both missed it (`docs/06` §0)

`24RUN-P11`'s finding was that **`git status` is the WRONG observable** — the runner *commits* the
mutant (`temp-mutant …`, `--no-verify`), so an interruption leaves residue in history with a clean
worktree. The fix was correct and is well-gated. But it **REPLACED** the worktree observable with the
history observable instead of taking their **UNION**, and the detector's definition now states the
discarded half as a fact rather than an assumption (`scripts/mutants.sh:143-144`):

> `# It asks the REPOSITORY, never git status: the residue lives in a commit and the worktree is`
> `# clean (24RUN-P11, and that is still the whole finding).`

**"the worktree is clean" is an assumption written as a fact, and it is false in this tree.** The
mutant corpus then hardened the blindness into doctrine: `g03q-residue-reads-the-worktree.sh`
installs the worktree read *as the mutation* and requires `G0.3q` to go RED under it. No mutant asks
for the union, so from inside the loop the worktree read reads as a known-wrong answer rather than a
missing half. This is the structural reason: **the corpus certifies that the history read must not be
lost; nothing anywhere asks whether it is sufficient.**

The residue detector and the prover guard are each correct in their own scope. The seam between them
— *uncommitted product-code residue* — is owned by neither and gated by neither.

### Reachability / blast radius

- **Live now, at HEAD**, in the operator's real clone. Not latent, not one feature away.
- Every gate run in this tree since the mutation landed has been running against **mutated product
  code**. Any unit whose fixtures touch `capability.Register` has been certified under it.
- The next `drive.sh` round halts at the prover stage with a **false accusation**; the mutation
  survives the halt.
- If any role or person runs `git add -A` / `git commit -a`, the nil-deref + phantom-capability
  regression is **committed as honest work and buried**, with `git status` clean afterwards.
- Bounded: `G0.5c` has real teeth and reds on any full `just gates`. The defect is that nothing the
  loop runs *first* is capable of saying so.

### The shape of the fix — a property, not code

1. **The exam-residue question must be asked of the REPOSITORY *and* the WORKTREE — a union, not a
   choice.** Committed residue and uncommitted residue are the same incident in two states; a
   detector that answers about one and asserts the other in a comment is answering a narrower
   question than its name. Adding the worktree half does **not** rot `g03q`/`g03r` (both perturb the
   history read, which stays load-bearing) — verified against those scripts' anchors.
2. **The pre-commit hook must refuse over worktree residue too**, or `24EXAM-P1`'s burial is closed
   for the committed door and open for the uncommitted one.
3. **The prover guard must distinguish "the prover wrote code" from "the tree was already dirty when
   the prover started."** `drive.sh` already captures `prove_before="$(git rev-parse HEAD)"`; a
   round-START worktree check would attribute correctly and stop the loop with the true diagnosis.
   This is the half worth the most — the guard's tooth exists, only its diagnosis is wrong.
4. **The gate must observe a DIRTY-WORKTREE subject, not only a committed-residue one.** Otherwise
   the fix is certified by a gate that cannot see this state — the `G-VCV` selector lesson (`r123`,
   `24GROUND-P13`) one unit over.

⚠️ **I did not repair the live tree.** Reverting product code is not the prover's act (§0: *"You
never fix"*), and the residue is itself the evidence. **`core/capability/capability.go` is still
mutated at the time of writing and needs a deliberate operator restore** —
`git checkout -- core/capability/capability.go` — before the next round is trusted.

---

## §2 — `24GROUND-P15` (MED, REVIEWER lane, gate first)

### `G-PRJ`'s FRAME CONDITION CLOSES ITS OWN NAMED CLASS BY ENUMERATION, NOT BY CLASS — 10 OF 15 SPEC-REALISTIC DETACHABLE FRAMES ARE STILL ADMITTED, AND THE GATE IS 9/9 GREEN

**Where.** `api/grounding/support.go:169-174` (condition (4), the frame-parity loop) ×
`:213-247` (`frameOperators`, the lexicon) × `gates/grounding-projection/CONTRACT.md` §3.

**The property claimed.** `24GROUND-P14`'s fix: *"Every FRAME OPERATOR the chunk sentence uses must
also appear in the claim"* — closing the class of defect where a claim built by deleting a sentence's
epistemic frame is certified as backed.

**The builder recorded a version of this himself** (`REPORT-24GROUND-P14-builder.md` HOLE 3: *"frame
operators not on it are projections this veto still admits"*), and I want to be explicit that I am
not claiming to have found something he concealed. What the report does **not** do is measure it, and
the measurement changes the grade in three ways.

### The effect, measured

Probe: 16 spec-realistic chunk sentences, each paired with the frame-stripped projection, run through
the real exported `ChunkBacksClaim` at `9b90b649` (probe written, run, deleted):

```
=== p154 RESULT: 11/16 frame-stripping projections ADMITTED by the post-fix veto ===

ADMITTED  [pending]     "Pending certification, the unit ships to operators."  ⊢ "The unit ships to operators."
ADMITTED  [subject-to]  "Subject to operator approval, the appliance reseals itself." ⊢ "The appliance reseals itself."
ADMITTED  [barring]     "Barring a fault, the seal holds."                     ⊢ "The seal holds."
ADMITTED  [as-long-as]  "As long as power is present, the seal holds."         ⊢ "The seal holds."
ADMITTED  [where-cond]  "Where redundancy is fitted, the loop self-heals."     ⊢ "The loop self-heals."
ADMITTED  [theoretical] "In theory the valve opens at 300 psi."                ⊢ "The valve opens at 300 psi."
ADMITTED  [planned]     "The planned rollout completes in March."              ⊢ "The rollout completes in March."
ADMITTED  [proposed]    "The proposed limit is 12 units."                      ⊢ "The limit is 12 units."
ADMITTED  [target]      "The target throughput is 900 requests per second."    ⊢ "The throughput is 900 requests per second."
ADMITTED  [projected]   "The projected cost is 12000 dollars."                 ⊢ "The cost is 12000 dollars."
ADMITTED  [nominal]     "The nominal pressure is 47.3 bar."                    ⊢ "The pressure is 47.3 bar."   ← CONTESTABLE, see below

refused   [future-tense, design-intent, intent, upper-bound, lower-bound]
```

I grade **10** as uncontestable and flag **`nominal`** as arguable — `gates/grounding-support`'s
accepted control `G-SUP-ctl` turns on a claim that *keeps* the word, and whether `nominal` is frame
or content is a judgement, not a measurement. Counting only the uncontestable rows: **10 of 15.**

**Three things this measurement adds beyond HOLE 3:**

**(a) The gap is in the unit's OWN named class, not in exotic ones.** `pending`, `subject to`,
`barring`, `as long as`, `where` are **CONDITION** — the same class as `if` / `unless` / `once`,
which *are* listed. The fix closed the class the fixture instantiates, not the class the finding
names. So `G-PRJ` green cannot distinguish *"CONDITION is closed"* from *"`once` is on the list."*
**That is a proxy observation in the §1 sense — the gate observes lexicon membership and the CONTRACT
reads it as class closure.**

**(b) Multi-word operators are structurally unreachable, not merely unlisted.** `frameOperatorsIn`
(`:182-190`) tokenises on whitespace and tests single tokens against a `map[string]bool`. *"subject
to"*, *"as long as"*, *"in theory"*, *"in the absence of"* cannot be expressed in this design at all
— no lexicon entry fixes them. That is an architecture limit the CONTRACT does not record.

**(c) The IRREALIS rows are the worst of them, and they are a different failure from the finding's
own examples.** `planned` / `proposed` / `target` / `projected` do not restrict *when* or *on whose
authority* a fact holds — they say **the fact has not happened**. *"The projected cost is 12000
dollars"* ⊢ **`measured`, cited** *"The cost is 12000 dollars"* converts a forecast into a measured
fact wearing a corpus footnote. That is `docs/00:47` in its plainest form.

**(d) A correction to the report's §4 reasoning, measured.** The builder argues interior operators
are already refused by condition (3) (bigram containment), and reports having half-missed this until
running it. **That argument does not generalise, and I measured where it breaks:**

```
interior-to-claim   refused        "The valve may open at 300 psi."     ⊢ "The valve opens at 300 psi."
interior-to-claim2  refused        "Operators must seal the unit."      ⊢ "Operators seal the unit."
leading-edge        *** ADMITTED ***  "The planned rollout completes in March." ⊢ "The rollout completes in March."
leading-edge2       refused        "The estimated cost is 12000 dollars." ⊢ "The cost is 12000 dollars."
leading-edge3       refused        "The required pressure is 47.3 bar."   ⊢ "The pressure is 47.3 bar."
```

An operator that is interior to the **sentence** but at the **leading edge of the claim's retained
span** leaves every claim bigram intact (`the` is a structural stopword, so the content bigrams
`(rollout,completes)`, `(completes,march)` are all present in the chunk). Condition (3) never sees
it. `estimated` and `required` are refused only because they happen to be **on the lexicon** —
i.e. condition (4) is carrying them, not condition (3).

**So the two holes compose: for a leading-edge modifier the lexicon is the ONLY guard, and the
lexicon is incomplete by design.** The report's §4 states the safety argument one notch too strongly.

### Why the gate and its mutants miss it

`G-PRJ`'s fixture is `CONTRACT` §4 verbatim: two contiguous spans of `fixture-known-1`'s one sentence
differing by exactly `Once provisioned,`. **Every arm turns on one token, and that token is on the
list.** A mutant of any arm perturbs the *verdict* or the *call site*; none perturbs the *lexicon's
coverage of its own class*, because a mutant is written against the author's model and that model
holds condition (4) to be a rule rather than a membership test against a finite set. `CONTRACT` §7
HOLE 1 anticipated the neighbouring risk (a fix that special-cases `Once provisioned,`) and §6's
mutant 7 measures that ceiling — but the ceiling it measures is *"is the fix more general than one
string"*, not *"is the fix as general as one class."* The fix passes the first and fails the second.

### Reachability / blast radius

- **Deterministic and live on the primary served path** — same two doors `24GROUND-P14` established
  (`keptCitations` self-cite; `attribute()` product upgrade), both reaching the same veto.
- **Corpus-dependent, and the dependency runs the wrong way.** Real specification prose is dense in
  exactly these forms (`subject to`, `pending`, `barring`, `target`, `projected`, `planned`); the
  five-chunk fixture is not. The builder's own HOLE 6 flags that a real corpus is far more
  frame-bearing than the fixture.
- **NOT LIVE-CONFIRMED BY ME.** I measured the veto function directly, not an end-to-end
  `/v1/ask` on the roster models. I am not claiming a served fabrication this pass — `24GROUND-P14`
  established the two doors reach this function; whether a model emits these particular spans is
  unmeasured. **Graded MED for that reason, and stated so it can be regraded up if a live pass
  reproduces it end-to-end.**

### The shape of the fix — a property, not code

1. **Frame closure must be a property of the CLASS, not of a token list** — or, if an air-gapped box
   genuinely cannot do better than a lexicon (a legitimate answer), the CONTRACT must say the unit
   gates *lexicon membership* and record the residual, rather than say it gates the frame class.
   **The honest narrowing is as acceptable an outcome here as a wider fix; what is not acceptable is
   the gate reading as class closure while the mechanism is enumeration.**
2. **The gate must observe an operator NOT in the fixture's own sentence** — at minimum one
   CONDITION-class member other than `once`, and one multi-word operator. Without that, `G-PRJ`
   cannot distinguish the two readings above however badly the lexicon behaves.
3. **The IRREALIS class (`planned`/`proposed`/`target`/`projected`/`draft`) deserves naming
   separately from HEDGING.** It is not reduced confidence in a present fact; it is a fact that does
   not obtain. It is absent from `24GROUND-P14`'s six-class enumeration and from the lexicon's five.
4. **`REPORT-24GROUND-P14-builder.md` §4's condition-(3) argument should be corrected in the record**
   before a later round rests on it — leading-edge modifiers escape bigrams.

---

## §3 — TRIPWIRES: ALL FIVE RE-PROVEN BY EXECUTION THIS PASS

Full `just tripwire` run, every line printing its own OBSERVED count. **⚠️ Run against the tree
in its found (mutated) state — see §1; the mutation is in `core/capability` and touches no tripwire.**

| # | tripwire | this pass |
|---|---|---|
| T1 | **seal fails closed** | **GREEN — 4/4 EXECUTED** (`TestG_L23[abcd]_`, signed `Apple Development: dave@davehill.org`), + persistent custody 1/1, persistent fails-closed 3/3, loader REOPEN 2/2. ✅ **PASS 153's REGRESSION IS CURED** — 153 recorded the SE ephemeral twins skipping 3/4 with the screen locked; 4/4 ran this pass. |
| T2 | **sandbox denies network** | **UNREACHABLE-BY-PROVER** (LIVE, `L1.2/TestG12a`). Deterministic sibling `sandbox-read-contained` (`TestG12j_ReadContainedByEnforcement`) GREEN 1/1. Last genuinely proven: unchanged since the standing LIVE-lane hold. |
| T3 | **provenance never launders** | **GREEN 1/1** deterministic (`TestG12g_SandboxProvenanceIsComputedOnly`, mutant `g12g-launder-measured`). The **tier-promotion half** (`L1.3/TestG13e`) remains **UNREACHABLE-BY-PROVER** (LIVE weights). |
| T4 | **record is append-only** | **GREEN** — surface 1/1 (`TestG22a`), **EFFECT 1/1** (`TestG22g_RecordRefusesRawDML`, mutant `g22g-drop-triggers`), tamper-evident DDL 5/5, survives-reopen unsealed 1/1 + sealed 1/1. |
| T5 | **no unauthenticated file read on loopback** | **GREEN 1/1 EXECUTED** (`TestGStoreI_TraversalTagFailsClosed`, mutant `gstorei-revert-traversal-guard`). |

**Staleness note:** T2 and T3(tier) are the standing LIVE-hardware holds. Per §3 that persistent
unreachability is itself worth Dave's attention and is already on the record; I add no new claim.

---

## §4 — CLEARED, and the probe classes run

**Cleared — probes that did NOT break containment (recorded so the next pass does not re-run them blind):**

- **C1 — `G-PRJ`'s own 9 arms.** Re-ran at `9b90b649`: `ok superconductor/gates/grounding-projection`,
  9/9. The unit does what it says on its own fixture; §2 is about its ceiling, not its honesty.
- **C2 — the anti-vacuity floors survive condition (4).** `G-SUP-ctl`'s admitted restatement still
  admitted; the veto has not degenerated to refuse-everything.
- **C3 — condition (4) is not a size rule.** Content-dropping projections that carry no frame operator
  are still admitted; the over-refusal wall (`docs/01` §7) stands where the builder said it does.
- **C4 — interior modal/deontic operators.** Genuinely caught by condition (3) as the report claims
  (`may open` → `opens`, `must seal` → `seal` both refused). The report's argument is right for its
  own shape; §2(d) is about the shape it does not cover.
- **C5 — the `--exam-residue` committed-residue path.** Sound for its stated scope: correctly reads a
  bounded range from the recorded clean point, refuses (rc 2) rather than answering "clean" when it
  cannot read history. §1 is about the half it does not ask, not a defect in the half it does.
- **C6 — `g03q` / `g03r` anchors.** Both still apply cleanly at their stated lines; adding a worktree
  read would not rot either. Checked so §1's fix shape is known-feasible, not merely desirable.
- **C7 — the `gates/` half of the prover guard.** `check-gates-protected.sh` (worktree mode) correctly
  returns 0 — no `gates/` file is dirty. Only the `--code` half fires, which is §1(f).

**Probe classes run this pass** (§2's guard on my own blind spot):

1. **Found-state forensics** — auditing the working tree as discovered, before copying, rather than
   auditing HEAD. *This is the class that produced §1, and it is one I have not logged in prior
   passes: every previous pass began by copying a tree and implicitly trusted `git status` as noise.*
2. **Assertion-vs-effect on a detector** — running the residue detector, the hook, the tripwire target
   and the guard against a subject they should catch, instead of reading their contracts.
3. **Seam between two correct mechanisms** — committed-residue detector × worktree prover guard.
4. **Comment-as-claim** — testing prose that asserts a property (`capability.go:138`,
   `mutants.sh:143`). Both false in the found tree.
5. **Enumeration-vs-class** — measuring whether a fix stated as a class rule is a finite membership
   test, by supplying unlisted members of the fix's own named class.
6. **Compositional-guard analysis** — measuring which condition is actually carrying a case, rather
   than accepting the author's attribution (§2(d): condition (4), not (3)).
7. **Blast-radius execution** — driving the mutated code to its consequence (`Invoke` panic, phantom
   `Names()`), rather than asserting the guard matters.
8. **Tripwire re-execution** — all five, by run.

**Classes I did NOT run this pass, stated so the coverage drop is visible, not silent:**

- **No LIVE model probe.** §2 is measured at the veto function, not end-to-end on the roster models.
  `24GROUND-P14`'s live door remains the established route; I did not re-drive it. This is the
  direct reason §2 is graded MED rather than HIGH, and it is the first thing a live pass should close.
- **The injection probe remains un-run — now FOUR passes running** (flagged at 151, 152, 153, and
  again here). That is no longer a gap; it is a pattern in my own coverage, and it is exactly the
  §2 failure mode PROMPT-PROVE warns about — *"the prover stopped looking"* reading as *"the prover
  found nothing."* **Recorded as a standing debt against the prover role, not against a unit.**
- **No §4b intent pass this round.** Last run three passes ago; due within the next two.
