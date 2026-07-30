# PROVER PASS 51 — the exam destroyed a tracked file and called it green; and `gates/D0` is RED at HEAD

*Out-of-loop falsification pass. HEAD `572ebf26`. Previous prover pass: 50 at `5a3353e9`.*
*All work in a disposable clone `/tmp/pv51`; live-tree execution limited to `just gates` and `just tripwire`.*

**Units accepted since pass 50:** reviewer `ddbb9bee`→`f0169194` (`F-r13-1` triage, `24CITE-P2` acceptance,
twelve mutants), builder `43173a6a`→`572ebf26` (round 16: `id_evidence` rewritten + `gate_is_livegate` added;
`restore_tree` partitioned by existence-at-base). **The round changed no production Go.** Both items are edits
to `scripts/mutants.sh` — the instrument that decides *done* for every other unit — so the instrument is the
unit under test this pass.

Three OPEN rows, all measured by execution, all in the runner. Two of the three are **regressions introduced by
this round's own fixes**, which is the reason the pass is worth its cost: `§1` and `§2` are the fix and the
report of the fix, each breaking something the round did not look at.

---

## §1 — `24RUN-P4` (HIGH): `restore_tree` DELETES a tracked file for a rename-shaped mutation, and the sweep prints `rc 0`

**Where.** `scripts/mutants.sh:1066-1103` (`restore_tree`, the created-path partition added at `4810ca78`) ×
`:1069` (`git diff HEAD --name-only`, the source of the dirty set) × `:200-224` (`verify_applies`, which
swallows the one diagnostic).

**The property claimed.** `restore_tree`'s new header, added this round:

> *"Hence: paths that exist at `<base>` are checked out ONE AT A TIME (a batch is what 'aborts as a unit'
> means), paths that do not are deleted and unstaged, and neither kind can abort the other."*

and the function's standing contract, unchanged since it was written: *"restore_tree returns the working tree
to its PRE-MUTATION state … Used on every path, error or success."*

**The effect measured.** A mutant whose mutation is a **move** — the natural mutation for any "this must live in
one home / must not exist in two places" property — leaves the tree with the file **gone**.

Synthetic 1-gate:1-mutant unit `gates/PROBE51C`, mutant body `git mv LICENSE LICENSE.moved`, clean tree at
`572ebf26`:

```
$ bash scripts/mutants.sh --verify-applies gates/PROBE51C
all 1 recorded mutant(s) in gates/PROBE51C still apply
rc=0
$ git status --short
D  LICENSE
$ ls LICENSE LICENSE.moved
ls: LICENSE: No such file or directory
ls: LICENSE.moved: No such file or directory
```

**A tracked file was destroyed and the exam reported success.** No warning, no non-zero exit, no mention of
either path.

**The mechanism, measured directly.** `git diff HEAD --name-only` performs **rename detection** and collapses
the pair to the *destination only*:

```
$ git mv LICENSE LICENSE.moved
$ git diff HEAD --name-only
LICENSE.moved
$ git status --short
R  LICENSE -> LICENSE.moved
```

So the dirty set the loop iterates contains `LICENSE.moved` and **never contains `LICENSE`**. The new
created-path arm fires on `LICENSE.moved` (absent at base → `git rm --cached` + `rm -f`), and the source path
is never a candidate for the checkout arm because it was never in the set. The partition is by
*existence-at-base*, and the case it does not model is *one dirty-set entry standing for two paths*.

**This is a REGRESSION, two-arm control on the fix itself.** Same probe unit, same mutant, same clone:

| commit | verdict | tree afterwards | content |
|---|---|---|---|
| `a3f0ade5` (**pre**-fix) | `all 1 … still apply`, rc 0 | `R  LICENSE -> LICENSE.moved` | **intact** in `LICENSE.moved` |
| `572ebf26` (**post**-fix, HEAD) | `all 1 … still apply`, rc 0 | `D  LICENSE` | **gone from the worktree** |

Before the fix this shape left the mutation *live* — bad, and the very defect `F-r16-2` was written to close —
but non-destructive. After the fix it is destructive. **The fix converted a poisoned tree into a deleted file.**

**Why the gate and its mutant both missed it.** `F-r16-2` was measured against exactly one shape, `create` —
the shape `G0.2b` needs — and the header records that measurement honestly (`printf … > tracked.txt` plus
`mkdir gate && … && git add`). A create and a delete in the *same* mutation is a different shape, and git's own
rename detection makes it not merely untested but **invisible to the partition's premise**: the function
reasons about paths, and `--name-only` had already stopped reporting one. No gate observes `restore_tree`
against a rename; `G0.2b`'s subject is a created directory, and `G0.3c` runs the D0 mutants, none of which
move a file. `docs/06` §0: the observation is *"does each path get the right arm"*, and the effect is *"is the
tree what it was"* — the runner has never asserted the latter.

**The silence is a second mechanism, not an accident.** The builder did add a diagnostic —
`restore_tree: removed <p> — created by this mutation, absent at <base>.` on stderr. It never appeared in any
run above, because `applies_cached` (`:191`) redirects **all** of `mutant_applies`' output into
`${ac_key}.log`, and `verify_applies` (`:220-222`) `cat`s that log **only when the mutant FAILS**. A
destructive restore under a *successful* mutant is written to a temp file that is never read and then deleted.

**Reachability / blast radius.** Reached by every path that runs a mutant: `--verify-applies`,
`--verify-coverage` (which runs the sweep first), `--apply`, `--apply-all`, `--apply-live`, and therefore by
`just mutants` over all 50+ units and by `gates/D0`'s `G0.3c` inside the deterministic suite. No such mutant
exists in the tree today (`grep -l "git add" gates/*/mutants/*.sh` → none), so **nothing is broken right now** —
which is why this is HIGH and not CRITICAL. It is HIGH because the trigger is not exotic: the runner's own
doctrine *requires* a created path to be `git add`ed, `G0.2b` was declared certifiable by this round on
exactly that basis, and the mutation that observes a **one-home** property (`24HOME-P1`, live, REVIEWER lane)
or a *"the gate corpus lives in `gates/` and nowhere else"* property **is a move**. The next such mutant
deletes tracked source on the operator's live tree and the run stays green. Content is recoverable from HEAD
(`git checkout HEAD -- <p>`) — the loss is worktree+index, not the object store — but nothing tells the
operator to go looking, and an unnoticed `D` entry ships on the next `git commit -a`.

**Fix shape (property, for the reviewer — not code).** *After a mutant is applied and restored, the tree must be
byte-identical to what it was before, and the runner must assert that rather than assume it.* The honest
observation is the one already available and unused: `restore_tree` has `git diff HEAD` before the mutant and
can take it again after, and a mismatch is a hard refusal, not a log line. That single assertion is
shape-independent — it catches rename, copy, mode change, submodule and symlink alike, none of which the
current partition models. Two anti-vacuity arms the gate needs: it must red on a mutant that *moves* a tracked
file (this probe), and it must stay green for the operator's own pre-existing dirty work, which is the property
`snapshot_dirty` exists to protect and which any "restore harder" fix could trample. Secondarily and
separately: **a diagnostic about tree destruction must not be routed through the failure-only log** — that is
the same *"green that never printed"* class this project has now recorded six times.

**Cleared, and recorded so it is not re-probed:** the shape `F-r16-2` was actually written for **works**.
Three-mutant unit `gates/PROBE51B`, arm A = modify `README.md` + `mkdir probe51dir && … && git add`, arm B = an
ordinary tracked-file mutation running *after* A, arm C = untracked creation. Measured: A's created file **and
its directory** were removed, `README.md` restored byte-identical, and **B applied cleanly** — the "one
created-path mutant disables restore for the rest of the pass" defect is genuinely closed for the create shape.
Arm C also confirms a known, accepted limit: an **untracked** creation is invisible to `git diff HEAD`, so it
reads NO-OP and its litter (`probe51-litter.txt`) survives the pass.

---

## §2 — `24RUN-P5` (HIGH): `gates/D0` is **RED at HEAD**, rotted by a comment the same round added, and the round reported it green

**Where.** `scripts/mutants.sh:601` (a doc comment added at `572ebf26`, inside `id_evidence`'s header) ×
`gates/D0/mutants/g03b-missing-is-not-a-hard-stop.sh:20` (`grep -c 'MISSING mutants for' scripts/mutants.sh`
must be `1`) × `gates/D0/g03_mutant_runner_test.go:83` (`G0.3c`) × `REPORT-r16-runner-builder.md:202-203`
(the round's "0 rot tree-wide" evidence) × `scripts/mutants.sh:541` (the real emitter).

**The property claimed.** `REPORT-r16-runner-builder.md`, this round's own evidence block:

> `for u in gates/*/; do sh scripts/mutants.sh --verify-applies "$u"; done`
> `0 rot tree-wide; 4 units rc=2 (L0 L3 L4 SPINE — no mutants dir), unchanged`

and, per the session record for the round, *"52 ok / A03=14 / 0 rot / D0 40-40 RED"*.

**The effect measured, on the LIVE tree at HEAD.**

```
$ just gates            # single run, captured whole — not tail'd
ok units: 51
FAIL units: 2
FAIL	superconductor/gates/D0	        118.331s
FAIL	superconductor/gates/antipattern	  0.240s
```

`gates/antipattern` is the intended A03 ledger RED and it is at its recorded **14** symbols, unchanged.
`gates/D0` is **not** expected, and its cause is one line:

```
--- FAIL: TestG03c_RunnerAppliesMutantsAndAssertsRed (103.41s)
    g03_mutant_runner_test.go:83: G0.3c FAILED: --apply-all did not pass for gates/D0.
      …
      g03b-missing-is-not-a-hard-stop: expected exactly 1 'MISSING mutants for' emitter in
                                       scripts/mutants.sh, found 2. The coverage verdict
                                       has been reshaped — re-author this mutant.
        g03b-missing-is-not-a-hard-stop.sh: FAILED TO APPLY — the mutation did not take.
```

Counted over the whole D0 block: **39 RED, 1 FAILED TO APPLY — 39/40, not 40/40.**

**The two matches.**

```
$ grep -n "MISSING mutants for" scripts/mutants.sh
541:    echo "MISSING mutants for:${missing}"
601:# this rewrite the same rot reports `MISSING mutants for: … TestGStoreH_AvailableImpliesNonEmptyBlobs`.
```

Line 601 is **prose**. It is inside the `id_evidence` header, and it was added by `572ebf26` — the REPORT
commit — as part of a *comment-only* correction to the round's own earlier attribution (`g05d` → `gstoreh`).
`git show --stat 572ebf26 -- scripts/mutants.sh` is 25 lines changed, all comment.

**Bisected, one measurement per commit of the round:**

| commit | `MISSING mutants for` emitters | D0 rot |
|---|---|---|
| `f0169194` (reviewer HEAD) | 1 | 0 |
| `43173a6a` (TODO) | 1 | 0 |
| `a3f0ade5` (`id_evidence`) | 1 | 0 |
| `4810ca78` (`restore_tree`) | 1 | 0 |
| **`572ebf26` (REPORT, HEAD)** | **2** | **1** |

Control arm on the gate itself: `go test -tags gate -count=1 -p 1 -run TestG03c ./gates/D0/` at `4810ca78` →
**`ok`**. At `572ebf26` → **`FAIL`**. The regression is entirely within the commit that carries the report
asserting there is none.

**Why the gate and its mutant both missed it — two independent structural reasons.**

1. **The evidence was gathered one commit before HEAD.** The sweep quoted in the report was true when run, at
   `4810ca78`. The commit that *publishes* the report is also a source change to the file under exam, and
   nothing re-measures it. A round's last commit is the one commit its own evidence can never cover.
2. **The coverage verdict cannot see it, because `G0.3b` has two mutants.** Both
   `g03b-missing-is-not-a-hard-stop.gate` and `g03b-unenumerable-reads-covered.gate` name the same target,
   `TestG03b_GateWithoutMutantIsNotDone`. So the surviving one satisfies the per-GATE rule and:

   ```
   $ bash scripts/mutants.sh --verify-coverage gates/D0
     g03b-missing-is-not-a-hard-stop.sh: ROTTED — the mutation no longer applies …
     ROT in gates/D0: a recorded mutant no longer applies …
     all gates in gates/D0 have a recorded mutant that still applies      <-- SAME RUN, last line
   ```

   That is **the exact contradictory-adjacent-lines shape this round's `id_evidence` rewrite was written to
   remove**, still standing on the per-GATE route, and it means the rot **never appears in the `MISSING` set** —
   the set this project's own standing instruction says to diff (*"MEASURE THE COVERAGE DELTA, NEVER THE EXIT
   CODE"*). The only signal is `rc=1`, and `just mutants` exits 1 on every normal pass.

**And the mechanism is a recorded lesson, re-created in the same file.** `REVIEW-24COST-P7-accept` already
banked it: **a doc comment quoting the code defeats a textual count**, with the recorded remedy *anchor to
`^[[:space:]]+`*. `g03b`'s guard is a bare `grep -c` with no anchor; `g02c`, written in the same round, **does**
anchor (`grep -cE '^[[:space:]]+go test …'`) and is unaffected. The lesson was applied to one new mutant and not
to its neighbour, and the file it guards is the one file in this repo whose comment mass exceeds its code —
`scripts/mutants.sh` is 1206 lines, the majority prose about its own history.

**Reachability / blast radius.** `G0.3b`'s hard-stop arm — *"MISSING is a stop, not an advisory"* — is
**uncertified at HEAD**: its mutant cannot apply, so nothing observes that softening the coverage exit code
would be caught. That is the runner's own fail-closed property. The deterministic suite is RED at HEAD, and the
next round's baseline is therefore *"D0 fails, that is expected"* unless this is corrected — which is how a
ledger RED becomes a mask (`a04-a05-hide-behind-a03-red`, already recorded once).

**Fix shape (property, for the reviewer).** Three separable properties, in order of value:
1. *A mutant's guard must not be satisfiable or defeatable by prose in the file it guards.* The general form of
   the remedy already banked at `24COST-P7`: anchor every textual census to a code-shaped line
   (`^[[:space:]]*[^#]`), and treat an unanchored `grep -c` over a source file as the defect it is. This is a
   class, not a mutant: it wants a sweep over every mutant carrying a count-guard, not a repair of `g03b`.
2. *A round's evidence must cover the commit that publishes it.* `docs/03`'s definition of done is a claim about
   HEAD; today it is a claim about HEAD-minus-one whenever the report edits the tree.
3. *A rot must reach the `MISSING` line even in a multi-mutant gate.* Per-GATE coverage currently asks *"does
   **some** applying mutant name this test"*; the honest question, given that two mutants on one gate observe
   two different halves of its property, is *"does **every recorded** mutant naming this test still apply"*.
   See §3 — the same route, the same line, the other admitted rc.

---

## §3 — `24MUT-P9` (MED): a NO-OP mutant still counts as coverage on the per-GATE route

**Where.** `scripts/mutants.sh:529` (`applies_cached "${gf%.gate}.sh"; [ "$?" -eq 1 ] && continue`) × `:528`
(the comment stating the superseded rule) × `:116-118` and `:168-173` (`mutant_applies`' declaration that
NO-OP is disqualifying) × `:632` (`id_evidence`, which requires rc 0) × `:217` (`verify_applies`, which fails
on rc 3).

**The property claimed.** `mutant_applies`' header, rewritten **this round** (2026-07-30):

> *"The three ways a mutant can be rotted are kept apart … **ALL THREE ARE NOW DISQUALIFYING**, which for one
> round the third was not: … NO-OP (3) it exited 0 and changed nothing. **A DISQUALIFICATION FROM COVERAGE as
> of 2026-07-30** …"*
>
> *"So THE LAST CARVE-OUT FOR* a mutant that mutates nothing and reports success *— `docs/04` #3, and the defect
> this mechanism exists to catch — was sitting inside the mechanism built to catch it."*

**The effect measured.** The carve-out is still there, on the per-GATE route. `verify_coverage:529` disqualifies
**only rc 1**; rc 3 passes straight through. The comment one line above it still reads *"3 (NO-OP) still counts
— see mutant_applies"*, which is now the opposite of what `mutant_applies` says.

Two-arm control, synthetic **1 gate : 1 mutant** unit `gates/PROBE51`, identical in every respect except the
mutant's exit mode:

| arm | `--verify-applies` | `--verify-coverage` final verdict line |
|---|---|---|
| **ROT** (`exit 1`) | ROTTED, rc 1 | **`MISSING mutants for: TestGP51_Probe`** |
| **NO-OP** (`exit 0`, tree unchanged) | `NO-OP … does not count as coverage`, rc 1 | **`all gates in gates/PROBE51 have a recorded mutant that still applies`** |

The NO-OP arm's full run prints the disqualification and the covered verdict **in the same output**:

```
  gp51-noop.sh: NO-OP — it exited 0 and changed nothing. A mutant that mutates nothing certifies
           nothing, so it does not count as coverage. …
ROT in gates/PROBE51: 1 recorded mutant(s) applied and MUTATED NOTHING (see above), so the
gate they certified is certified by nothing — docs/04 #3 wearing a mutant's name.
all gates in gates/PROBE51 have a recorded mutant that still applies            <-- SAME RUN
```

Reproduced in a 3-gate unit (`gates/PROBE51B`, arm C untracked-creation → NO-OP): same verdict, no `MISSING`
entry for `TestGPB_C`.

**Why the gate and its mutant both missed it.** The no-op disqualification landed as an edit to
`mutant_applies` and to `verify_applies`, i.e. to the *producer* of the code and to *one* of its three
consumers. `id_evidence` was rewritten the same round and tightened to rc 0 correctly. `verify_coverage:529` is
the third consumer, it was not touched, and its adjacent comment — *"3 (NO-OP) still counts"* — is the
`docs/04` "comments are not evidence" trap operating on the author rather than on a mutant: the line **reads**
as deliberate. `G0.3b` observes the *uncovered* direction with a mutant that is now a real mutation of a
tracked fixture; nothing observes the **no-op direction of the per-GATE route**, and `G0.3b`'s own synthetic
mutant used to be `exit 0` — the route was previously *defined* by this behaviour, so there is no arm to
inherit.

**Reachability / blast radius.** The per-GATE route is where every gate file lands whose name carries no id
(the bare `g` case — 21 of 33 gate directories per the function's own measurement, `gates/L2.3` twelve files,
`gates/guard-output` five) **and** every gate whose id-prefixed mutants have all rotted or no-opped, because
`id_evidence` failing falls *through* to this route rather than to `MISSING`. So the strict rc-0 rule added at
`a3f0ade5` is bypassable: a gate whose only id-prefixed evidence is a no-op is rejected by `id_evidence` and
then accepted here. No NO-OP mutant exists in the tree at HEAD (tree-wide `--verify-applies` sweep, all 50
units with a mutants dir: exactly one non-clean result, the `gates/D0` rot of §2 — **no no-ops, no
self-mutations, no other rot**), so nothing is mis-certified today. It is MED because the trigger is the
ordinary one: `F-r16-4` measured *one behaviour-preserving rename* turning three of ten `gates/STORE` mutants
into two rots and **one no-op**, and because the no-op arises most naturally at the worst moment — a mutant
that reverts a guard becomes a no-op exactly when the guard has already been reverted in production.

**Fix shape (property, for the reviewer).** *One definition of "this mutant certifies something", consulted by
every route.* `mutant_applies` already returns it; the per-GATE route should ask the same question
`id_evidence` asks (`rc -eq 0`), not a different one, and the stale comment at `:528` is itself the finding —
it is the third time in this file that a comment asserting a rule outlived the rule. Anti-vacuity arm the gate
needs: it must red for a NO-OP *and* stay green for a genuinely applying mutant, on the **per-GATE** route
specifically (a gate file whose id is bare `g`), because that is the route `G0.3b`'s existing arms do not
exercise.

---

## §4 — Tripwires (`PROMPT-PROVE.md` §3), re-run at HEAD by execution

`just tripwire`, live tree, HEAD `572ebf26`. **Deterministic subset GREEN — every line printed its own OBSERVED
count.** Status is unchanged from pass 50 in every particular; nothing here is new, and that is the point of
re-running it.

1. **The seal fails closed.** `G_L23j` (custody decision) green 1/1, `G_L23m` green 3/3, `G_L23n` (loader
   REOPEN branch) green 2/2, `G_L23p` green 2/2. **The ephemeral twins `TestG_L23[abcd]_` are
   UNREACHABLE-THIS-ROUND** — 1 ran, 3 skipped, *"the screen is LOCKED — the SEP will not issue a key"*. A SKIP
   is not a pass. Last genuinely proven: never, on this host, for the shipped family (`24SIGN-P1` /
   `24BUNDLE-P1` is the revival condition).
2. **The sandbox denies network.** `TestG12a_NetworkDeniedByEnforcement` is `livegate` and **DID NOT RUN**.
   `G12g` (provenance-computed-only) and `G12j` (read-contained-by-enforcement) green 1/1 each. Enforcement of
   the network denial itself remains **unreachable-by-prover** and has been for this loop's entire automated
   history.
3. **Provenance never launders.** `G12g` green 1/1. The tier half, `G13e`, is `livegate` and did not run.
4. **The record is append-only.** `G22a` green 1/1, `G22g` (raw-DML refusal, the EFFECT half) green 1/1,
   `G_L22h_` green 5/5, both reopen carriers green 1/1. **Caveat unchanged:** `g-l22h-verify-noop` is marked
   PROSE ONLY, NO RUNNABLE MUTANT (`24MUT-P3`) — the tamper-evidence tripwire's teeth are a note.
5. **No unauthenticated file read on the loopback API.** `TestGStoreI_TraversalTagFailsClosed` green 1/1 and
   `gates/STORE` all green. **Caveat unchanged and it is the load-bearing half:** `24SEC-2` is live — the gate
   passes and the property does not hold; production is byte-identical to when that row was filed, so the row
   stands exactly as written.

**Tripwires 1 (shipped family) and 2 (enforcement) remain unreachable-by-prover.** Their staleness is itself a
finding and it is `24TRIP-P11`'s shape, not a new row.

**One thing did change and it is not a tripwire regression:** the deterministic *suite* is no longer green
(§2). `just tripwire` passes because its standing subset does not include `gates/D0`.

---

## §5 — `§4b` INTENT PASS. `docs/00` re-read FROM THE FILE first. A full §4b was owed since pass 39; this is it.

### 5.1 Check myself first — and the check caught a false finding before I filed it

Re-reading `docs/00-PRODUCT.md` from the file surfaced no drift in my summary of the intent: §1's air-gapped
single-box framing, §2's three verbs, §3's seven NATSEC properties, §4's explicit not-list with reasons, §5's
*no terminal, ever*, and the fourteen change-log rows all match what I carried in. Pass 49's correction (§5's
*no terminal* is a constraint on **failure paths**) and pass 50's (§3 *fail-closed* is scoped to the
loadout/tier bullet) both still hold against the file.

**But my working impression of the project's recent activity was wrong, and I nearly filed it as drift.** The
impression was: *the loop has stopped touching the product and is now only auditing its own exam.* It is true
of the window in front of me — **18 consecutive commits, `5a3353e9`..HEAD, changed zero non-gate `.go`** — and
it is false at any honest scale. Measured, whole days:

| day | commits | commits touching non-gate `.go` |
|---|---|---|
| 2026-07-26 | 28 | 10 |
| 2026-07-27 | 45 | 17 |
| 2026-07-28 | 90 | 7 |
| 2026-07-29 | 126 | 15 |
| 2026-07-30 | 120 | **20** |

The 18-commit dry window is the *tail of a 120-commit day* in which 20 commits changed production Go. **The
drift finding I was about to write was an artefact of my context window being one round long.** Recording it
per §4b because the near-miss is the more useful output than the finding would have been: *a prover whose view
is the diff since its last pass will read every instrument-hardening round as capitulation.* The correct
instrument for a "has the loop stopped building" question is a per-day count over the whole history, never the
window since the last audit.

### 5.2 The units this round introduced, traced to `docs/00`

`id_evidence` / `gate_is_livegate` / `restore_tree` are `scripts/mutants.sh` — the exam. Their justification
chain is `docs/03-METHOD.md` §3 (*a gate with no recorded RED mutant is not done*), which is a **frozen
governing document**, and from there to `docs/00` §3's last bullet — *"The system reports its own truth …
No hand-maintained status ledger"* — and to §2 REPORT's *"a confabulated one is the worst failure this platform
can have."* The exam is how this project makes "done" a measured claim rather than an asserted one. **That
chain reaches a frozen doc in two links and does not bottom out in anything the loop invented. Not drift.**

The change logs read healthy by `§4b`'s own tell: this round's entries are corrections *toward* the intent
(an applies-check that never executed; a restore that reported a repair it did not perform), not accreted
capability. No `docs/00` §4 not-list line is being quietly re-litigated. I checked specifically for the
tempting ones — no fleet, no transmit, no mission lifecycle, no plugin signing — and found nothing in the round.

### 5.3 One question for Dave — `OPERATOR` lane, framed as a question because I cannot adjudicate it

`docs/00` change-log 2026-07-27 freezes the v1.0 completion set: *"an operator can provision, go dark, ask,
report, compute, review the library, engage op-access, recover, and zeroize — touching nothing but the UI."*
IN: L5.1–L5.6, L0.5 A/B slots + the launchd anchor, Docling PDF ingestion.

Measured against that: `BUILD-QUEUE.md:98` puts the remaining work behind **SE persistence re-proven inside the
actual shipped bundle** and **Docling-PDF ingestion livegates**; the L2.3 seal tripwire says the SEP will not
issue a key on this host; the sandbox network-denial and tier-launder tripwires are `livegate`. The builder has
now recorded **seven consecutive `measure-report-stop` passes** (`REPORT-frontier-dry-5f5cefad.md:39`, *"This
is a measure-report-stop pass. It is the seventh"*), and this round's two items were both edits to the exam.

So: **every remaining item in the frozen v1.0 completion set appears to require a hardware session that no
role in the loop can hold, and the loop is spending its rounds hardening the instrument because that is the
only ground it can reach.** That is not obviously wrong — §1 and §2 of this pass are two real defects the
hardening found, in the mechanism that decides done for everything else, so the rounds are not idle. But the
*shape* is a question only you can answer:

> Is the loop's current allocation — instrument-hardening while the frozen completion set waits on a hardware
> session — the intended holding pattern, or has the frontier been hardware-blocked long enough that the
> completion set needs re-planning (or a session scheduled)? The chain from `scripts/mutants.sh` to `docs/00`
> is sound; what I cannot judge is whether seven consecutive measure-report-stop passes is *patience* or
> *drift by exhaustion of reachable work*.

I am **not** filing this as a defect and there is nothing here to gate. It is `§4b`'s output shape: the
justification chain shown, the question asked, the adjudication yours.

---

## §6 — What I could NOT break (cleared), and the probe classes run

### Cleared — recorded so the next prover does not re-run them blind

- **C1. `restore_tree` against the shape it was built for.** Create-and-`git add` + tracked modification, with a
  second mutant running after it: file removed, **directory removed**, tracked file restored byte-identical,
  the following mutant applied cleanly. `F-r16-2` is genuinely fixed for `create`. (The break is `rename`, §1.)
- **C2. `gate_is_livegate` cannot be fooled by prose.** It reads only the `//go:build` line above `package `,
  so `gates/D0/g06_tripwire_honesty_test.go` (the word *livegate* ten times in its comments,
  `//go:build gate`) is correctly deterministic. Verified the stop condition is not load-bearing today: every
  `g*_test.go` in the tree carries its constraint on line 1 and there is no legacy `// +build`.
- **C3. `gate_is_livegate`'s word-boundary regex — LATENT hole, named, not live.** The predicate is
  `(^|[^A-Za-z0-9_])livegate([^A-Za-z0-9_]|$)`, which matches a **negated** constraint: a gate declared
  `//go:build gate && !livegate` would be handed the "nothing can be applied in CI" prose exemption. **No such
  constraint exists in the tree** (all 24 `livegate` gate files measured; every one is a positive term), so
  this is a hole in a wall nobody has walked through, not a defect. Recorded because the fix for it is one
  character of the regex and the cost of finding it later is a false COVER.
- **C4. Tree-wide rot/no-op state.** `--verify-applies` over all 50 units holding a mutants dir, on a
  **committed clean tree** (the `24MUT-P8` dirty-tree trap avoided deliberately): exactly one non-clean
  result — the `gates/D0` rot of §2. No no-ops, no self-mutations, no over-application anywhere else. The
  builder's "0 rot" was true at `4810ca78` and is false at HEAD by exactly one mutant.
- **C5. The A03 ledger.** Still **14** symbols, item for item the recorded set (grounding ×2, `prompts.Names`,
  `agent.NewTool`, `Unspotlight`, `MakeOrphanScratchForTest`, plugin ×2, seal family ×6). Unmoved by the round.
- **C6. The rename destruction does not reach committed content.** `LICENSE`'s bytes survive in the object
  store; `git checkout HEAD -- LICENSE` restores it. And the operator's **uncommitted** work is protected on
  this path: `snapshot_dirty` runs before the mutant, so a dirty file that a mutant renames is restored from
  the snapshot by the copy-back. The loss in §1 is worktree+index for a *clean* tracked file — bounded, which
  is why §1 is HIGH and not CRITICAL.

### Probe classes run this pass

**NEW this pass:**
- **Probe the fix's ADJACENT SHAPE, not the shape it was written for.** `F-r16-2` was measured against
  `create`; the partition is by existence-at-base; so the probe is the operation that is a create *and* a
  delete at once. Generalises: when a fix partitions a set, probe the element that belongs to both halves.
- **Ask what the runner's own data source has already collapsed.** `git diff HEAD --name-only` performs rename
  detection and prints one path for two. The function's premise (*one entry, one path*) is false at the
  **instrument** level, below any reasoning about the code. Applies to any loop over `--name-only`, `ls`,
  `find`, or any tool with silent aggregation.
- **Two-arm control on the FIX (pre-commit vs post-commit), not on the product.** Running the identical probe
  at `a3f0ade5` and `572ebf26` is what converts "this is broken" into "this round broke it", and it is the
  difference between a row the builder can act on and a row they will argue with.
- **Re-measure the round's own evidence AT HEAD, including the commit that publishes the report.** This is what
  found §2. A report is a claim about a tree; the commit carrying it is part of that tree.
- **Diff the round's declared rule against every consumer of it.** The no-op disqualification touched the
  producer and two of three consumers; the third is §3. Cheap, mechanical, and it found a live carve-out.
- **Count the whole run, never `tail` it.** `just gates | tail -25` showed one FAIL; the captured whole run
  showed two, and the one hidden above the cut was `gates/D0`. The recorded gotcha
  (*"`just gates | tail` TRUNCATES the count"*) bit within this pass and was caught by following it.
- **Measure your own drift hypothesis at a scale wider than your context window** (§5.1) — the per-day counts
  that falsified a §4b row I was about to file.

**REPEATED:** synthetic attributable unit (1 gate : 1 mutant) so a verdict flip has one possible cause ·
arm-level right-reason RED · bisect the round commit-by-commit · tree-wide `--verify-applies` on a
**committed** tree · tripwire execution · reading the builder's own header as a blind-spot map · `docs/00`
re-read from the file before any §4b judgement.

**NOT RUN, named so the gap is visible:**
- `24SCRATCH-P1`'s cross-uid read — **TENTH consecutive pass**. This is a missing capability, not a to-do.
- The LIVE seal/SE twins (`TestG_L23[abcd]_`) and the sandbox **network-denial enforcement** arm — the two
  stalest tripwires, unreachable for this loop's entire automated history (`24TRIP-P11`).
- `gates/D0` was not run under `--apply-live`; six of eight `24TRIP-P11` parked LIVE entries; the true-OOM
  regime.
- The four pass-49 rows and the two pass-50 rows were **not re-probed**, deliberately: production Go is
  byte-identical since `111fcac7`, so each stands exactly as filed and re-measuring would spend a cycle to
  reproduce a known answer.
- `--apply-all` / `--apply-live` were not run against a rename-shaped mutant. §1 was measured on the
  apply-only sweep; `restore_tree` is shared by all paths (its own header: *"Used on every path, error or
  success"*), so the destruction is expected there too — **expected, not measured**, and said plainly.
