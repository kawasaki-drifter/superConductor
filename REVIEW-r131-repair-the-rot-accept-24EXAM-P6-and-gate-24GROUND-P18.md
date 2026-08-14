# REVIEW r131 — the rot repaired against the QUERY, `24EXAM-P6` accepted by RUN, and `24GROUND-P18` gated as `G0.15`

**Commits:** `dd888cdf` (six rotted mutants re-derived) · `d1abe4b7` (`G0.15` + nine warrant corrections) · this file.
**HEAD at start:** `c327a004`. **Phase:** B (`--apply-all` was failing) → the owed acceptance → C.

---

## 0. WHAT I FOUND, AND WHY THIS ROUND WAS PHASE B

`r130` left no `REVIEW-*.md`. Its two commits landed gate work declared **UNRUN** (`a388e64d`: *"UNRUN AT THIS
COMMIT. The certifications follow in the review commit."*) and the review commit never came. Prover pass 159
then measured what that cost — `24GATE-P1`, `24GATE-P2`, `24GATE-P3` — and those three rows carry an EMPTY
`Status`, so they are not `OPEN` and I did not work them as findings. **I worked the state they measured**,
which is reviewer work under `docs/03` §3 whatever the ledger says about the rows:

```
$ just mutants                       # tree-wide, at c327a004
6 ROTTED / 3 units  (gates/L2.3 x2, gates/L3/l33 x3, gates/L3/l34 x1)
```

That is PROMPT-REVIEW §2's phase B verbatim: *"`--apply-all` is failing ⇒ your mutants are broken. Fix them."*

---

## 1. THE ROT — repaired against the EXPRESSION THAT MOVED, not against a list

`24GATE-P2`'s law, which I took as this round's instruction: **the unit of repair is the expression that
moved, and the query is the tree-wide apply sweep — not the incident list somebody wrote.** So I ran the query
first, repaired everything it named, and re-ran it to close.

**FOUR were ONE movement.** `24GROUND-P12` (`b3d81302`) consolidated the citation-survival loop out of BOTH
assemblers into `keptCitations` (`services/agent/backing.go:126`). `answer.go` and `report.go` retain only
PROSE about the departed call — r129's stale referent, in the exact shape r129 named it. Census confirming
one site, not two:

```
$ grep -rn 'ResolveCitation(cite, known)' services/ --include=*.go | grep -v _test
services/agent/backing.go:126:    id, ok := grounding.ResolveCitation(cite, known)
```

Re-**derived**, not re-pointed (r51's law) — each is the same DEFECT expressed at the site that now decides:

| mutant | mutation | defect it restores |
|---|---|---|
| `g-l33a` | `id, ok := cite, true` | the resolver is not consulted; every proposed citation resolves to itself |
| `g-l33e` | `id, ok := cite, known[cite]` | membership SUFFICIENT — `known[""]` grounds a measured claim (24GROUND-P1) |
| `g-l33g` | `id, ok := cite, grounding.Citable(cite, known)` | identifier half kept, LABEL half dropped (24GROUND-P2) |
| `g-l34b` | `id, ok := cite, true` | as `g-l33a`, certifying the REPORT gate through the now-shared predicate |

**RECORDED RATHER THAN HIDDEN: `g-l33a` and `g-l34b` are now the same mutation**, because the product no
longer has two sites for them to differ at. They stay two mutants because they certify two gates over two
assemblers' DISPOSITIONS — the answer downgrades, the report UNKNOWNs. And because the sharing is now a
HYPOTHESIS the product depends on, `g-l34b` asserts the ROUTE before it mutates (`AssembleReport` still calls
`keptCitations`); if that ever diverges, `g-l34b` fails loudly instead of certifying nothing quietly.

Each of the four also gained three over-application guards it did not need before — the shared predicate is
now where FOUR units meet (`G-L3.3`, `G-L3.4`, `G-VCV`, `G-PCC`), so a mutation that disturbs a neighbour reds
the gate for another unit's reason and localises nothing. The support veto is deliberately LEFT STANDING and
is inert in these gates (no `Backing` is supplied, so `backs()` returns true), which is what makes each RED
attributable to the known-set question.

**TWO were the binary pinning** (`24SWEEP-P4`, `88fe88e8`), and they are the more interesting pair:

- `g-l23v-the-sweep-forces-again` anchored on the **whole line**, which carried both the bare program name
  and the `#nosec` justification that was rewritten with it. Re-derived onto the ARGUMENT LIST —
  `if out, derr := exec.Command(hdiutilBinary, "detach", img.dev)` — with the trailing prose deliberately
  outside the anchor. A justification comment is not part of what a forcing detach would change.
- `g-l23v-the-decline-is-silent` **did not rot at its anchor at all.** Its *release-verb guard* read
  `exec.Command("hdiutil", "detach"` — a PROGRAM EXPRESSION — and went to 0 over a commit that changed nothing
  it cares about. Re-derived onto `, "detach", img.dev)`: an unforced detach of the device, which is exactly
  and only what "gentle" means here, and which survives any further re-pinning of the binary.

### The certifications, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/L3/l33
  g-l33a-emit-dangling-citations.sh: RED  (gate TestGL33a_DanglingCitationNeverEmitted caught it, -tags 'gate'; GREEN before the mutation)
  g-l33e-membership-is-sufficient.sh: RED  (gate TestGL33e_ACitationMustBeAnIdentifier caught it, -tags 'gate'; GREEN before the mutation)
  g-l33g-drop-the-resolver.sh: RED  (gate TestGL33g_TheProductAcceptsTheFormItRenders caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).      [12/12]

$ sh scripts/mutants.sh --apply-all gates/L3/l34
  g-l34b-emit-dangling-citation.sh: RED  (gate TestGL34b_DanglingCitationNeverEmitted caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).      [4/4]

$ sh scripts/mutants.sh --apply-all gates/L2.3
  g-l23v-the-decline-is-silent.sh: RED  (gate TestG_L23v_SweepLeavesALiveMissionScratchAlone caught it, -tags 'gate'; GREEN before the mutation)
  g-l23v-the-sweep-forces-again.sh: RED  (gate TestG_L23v_SweepLeavesALiveMissionScratchAlone caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).      [19/19, 0 deferred]
```

**`--apply-all` and not `--verify-applies`, deliberately: r127's law is that a mutant can keep APPLYING and
stop REDDING, and only `--apply-all` sees that.** All three units ran the gate, not the anchor.

### The round closes on the query, not on this list

```
$ just mutants                       # tree-wide, at d1abe4b7
0 ROTTED
```

`EXIT=1` persists and means the same thing it meant before this round: `MISSING` entries for livegate arms
`--apply-all` defers. The `MISSING` delta over the round is exactly three lines — `L3/l33`, `L3/l34` and
`G_L23v` LEAVE the missing set, and `TestG015_ACertificationClaimResolves` JOINS it (a gate authored this
round; its mutants are owed at its acceptance). Nothing else moved.

---

## 2. `24EXAM-P6` / `G0.3u` — ACCEPTED, by run

The two `G0.3u` mutants landed at `3d1e905f` as *"stranded round-5 reviewer work"* with a claim attached
(*"G0.3u green; both restore cleanly"*). **A commit message is not evidence and neither is a prover's report,
so I ran them:**

```
$ sh scripts/mutants.sh --apply gates/D0/mutants/g03u-delete-the-marker-write-from-the-certifying-runner.sh
  RED  (gate TestG03u_TheCertifyingRunnerMarksALiveMutation caught it; GREEN before the mutation)
$ sh scripts/mutants.sh --apply gates/D0/mutants/g03u-leave-the-marker-behind.sh
  RED  (gate TestG03u_TheCertifyingRunnerMarksALiveMutation caught it; GREEN before the mutation)
$ sh scripts/mutants.sh --exam-residue   ->  EXIT 0, worktree clean
```

Both halves: the WRITE deleted reds it, and the CLEAR removed reds it. **`24EXAM-P6` is ACCEPTED.**

`gates/D0` as a whole was run (`go test -tags gate -count=1 -p 1 ./gates/D0/`, 364 s): **`TestG015` is the
only FAIL in the package** — every other D0 gate, `G0.3u` included, is green.

### The `REVIEW-r130` referent

`gates/remote-host/g_rh_seam_census_test.go:183` says *"see REVIEW-r130 for the recorded reason"* and no such
document exists (`24GATE-P3`). **I have deliberately NOT repointed it at this file.** r130's re-derivation
reasoning belongs to r130 and I did not do that work; pointing its citation at a document written by a
different round would make the referent resolve and the claim false, which is `24GROUND-P18`'s exact shape one
file over. The honest state is: the referent dangles, the work it defers to is sound (I re-ran
`--verify-applies gates/remote-host`: 22/22 apply), and **whoever writes `REVIEW-r130`, or retires the
sentence, closes it.** Recorded here so it is not discovered again in pass 161.

---

## 3. `24GROUND-P18` GATED — `G0.15`, RED at HEAD

**`OPEN — REVIEWER lane (gate first)`.** New gate `gates/D0/g15_certification_warrant_test.go`
(`TestG015_ACertificationClaimResolves`); change-log row in `gates/D0/CONTRACT.md`. No existing gate's
assertion touched, `declaredIndex`/`G0.10` unchanged, `just tripwire` **EXIT 0** with it in the tree.

**THE PROPERTY.** A claim in the STANDING corpus that a gate unit is *accepted* or *mutant-certified* must be
true of the tree: the named unit must EXIST and must have at least one RECORDED mutant — a `mutants/<x>.sh`
with its `<x>.gate`, which is exactly what `--verify-coverage` counts. The unit set is **the coverage target's
own definition**, shared deliberately: two definitions of *a unit* that can drift apart is `24TRIP-P6`, and
this gate's whole subject is a claim that drifted from the thing it described.

**BOTH HALVES, and both are CONSTRUCTIONS rather than observations of a quiet tree.** A census that flags
everything and a census that flags nothing are the two ways this gate could be worthless, and the tree cannot
tell either of them from the property:

- `g15CheckJudgement` builds three units in a temp dir — one with a `.sh`+`.gate` pair, one with no
  `mutants/`, one with a `.sh` and **no** `.gate` — and requires the counter to answer 1 / 0 / 0. The third
  exists because *"the directory is there"* is the proxy a reader reaches for.
- `g15CheckExtractor` drives seven **assembled** strings (assembled, not written out, because this gate scans
  its own source — `G0.9`'s measured experience): an adjacent warrant is found; a DENIAL is not; `uncertified`
  is not; an epithet past the window is not; a path with no epithet is not.
- Two anti-vacuity floors on the real corpus: ≥20 claims over ≥8 distinct units (measured **40 over 16**).

**STRENGTH STATED, NOT IMPLIED.** The recorded-mutant test is NECESSARY, not sufficient. It catches
*"certified by nothing"* — `24GROUND-P18`'s defect exactly — and **cannot** catch *"certified by less than it
claims"*: requiring full coverage would red dozens of TRUE claims over legitimately-deferred livegate arms,
and a check that cries wolf gets loosened until it is silent (`G0.9`'s recorded lesson). It also cannot see
*"accepted, and RED at HEAD"*, which is the finding's second half — that needs `just gates`, and `24GATE-P1`
is the row about why nobody reads it.

**SCOPE: the standing tree, not the round journals.** `api/ services/ cmd/ gates/ scripts/ docs/` and the
justfile. A `REVIEW-*.md` saying *"`gates/corpus-live` is ACCEPTED"* in round 73 is a true DATED MINUTE, not a
warrant anyone acts on now; widening to the journals would mean flagging thousands of correctly-past-tense
statements. **RESIDUAL NAMED:** the copy chain's later links include `REVIEW-r127`, which this gate does not
read, so a future author who reads that file is not protected by this.

### What it says today, and the number the row did not have

```
$ go test -tags gate -count=1 -run TestG015_ACertificationClaimResolves ./gates/D0/
G0.15 FAILED: 3 certification claim(s) name a unit that is certified by NOTHING:
  api/grounding/support.go: `gates/grounding-support-per-clause` is called "accepted" — the unit exists and has NO recorded mutant   (x3)
```

**The row says FIVE places. The tree answers TWELVE** — and the difference is `24GATE-P2`'s law landing on the
row that prompted this gate: *a list somebody wrote* against *a query the tree can answer*. On first run the
gate flagged **14**: three in `api/grounding/support.go` (the row counted two), **nine in the reviewer's own
files**, and two in this gate's own header.

**The nine are mine and I corrected them in the same commit** — `gates/grounding-frame-class/CONTRACT.md` ×4,
that unit's gate file (`e2`'s `why:`), its `gfrc-e` and `gfrc-r` mutant headers,
`gates/grounding-frame-position/CONTRACT.md` and that unit's gate file (`e6`'s `why:`). Two of those files are
FROZEN accepted gates, so this is a recorded gate change under §4:

> **The corrections change no assertion, no required verdict, no frozen table VALUE and no arm.** They replace
> a false WARRANT with the true ground, which was always the real one: that unit ASSERTS the control and is
> **not authority for it**, and **this unit requires the row on its own decision**. Each carries `24GROUND-P18`
> inline so it reads as a correction and not an erasure. **MEASURED after:** `gates/grounding-frame-class` →
> `ok`, `gates/grounding-frame-position` → `ok`; `--verify-applies` 7/7 and 6/6.

**I did not weaken the gate to make it pass, and I did not delete the unit's name to dodge it** — the failure
message says so explicitly, because deleting the name would leave the decision standing with no stated warrant
at all, which is strictly worse than the state being complained about.

The three remaining reds are LIVE PRODUCT COMMENTS justifying asymmetry decisions in the shipped veto. They
are the builder's file. **Greening `G0.15` is the builder's unit.**

---

## 4. THE BUILDER'S `## HOLES` (`REPORT-24EXAM-P6-builder.md`) — each resolved or deferred

1. **The `restore_tree`-FAILURE arm is uncovered, and it MEASURED it.** *"Moving the clear to unconditional
   leaves `G0.3u` 3/3 GREEN."* — **ACCEPTED AS A REAL CEILING, deferred, and the builder is right that the
   arm needs a runner whose `restore_tree` fails.** I record the reason for deferring rather than closing:
   `24EXAM-P7` (prover 158) measures a defect in the *same clear* — it is unconditional in IDENTITY, on the
   `rc 0` path this hole excludes — so the two are one repair at the clear, and gating half of it now would
   fix the shape of the eventual fix. `24EXAM-P7`'s `Status` is EMPTY, so I cannot gate it; when it is routed,
   HOLE 1 belongs in the same unit. **Said here so it is not lost between two rows.**
2. **`--apply-live` is certified by shared implementation, not by run.** Deferred — livegate, unreachable by
   any automated round. The builder's own framing (*"two routes by run, one by construction"*) is the honest
   statement and I am not going to improve on it with a gate that cannot run.
3. **The mark/mutate window is not atomic.** Resolved as NOT A DEFECT. The direction it leaves open is the
   safe one and the builder ordered it deliberately; a lock in the interrupt path is `24RUN-P3`'s recorded
   double failure. Nothing owed.
4. **The two runners share the ACT but not the RESTORE.** *"The condition is still written four times even
   though the act is written once… I want it said plainly rather than discovered in pass 160."* — **This is
   the most valuable line in the report and it was RIGHT AND EARLY: `24EXAM-P7` and `24EXAM-P8` (pass 158) are
   both exactly this, arriving one pass later.** Deferred to the same unit as HOLE 1, for the same reason.
5. **Nothing structurally prevents a mark with no matching unmark.** Deferred. I agree with the builder that
   the general property needs a call-graph check; `G0.3u` half 3 covers the two dispatch routes an acceptance
   actually uses, which is where the cost is.
6. **`G0.3u` proves the marker EXISTS, not that `--exam-residue` would REPORT it** — *"a report is not
   evidence; that is my own standing rule."* — **Correct, and I am not adding the arm.** The trade is recorded
   in the gate's own header with its reason (while the runner's temp-commit is HEAD, the detector's history
   half answers first and would green the gate for the wrong reason). Deferred with the residual named.
7. **`-p 1` is mandatory and ungated, sixth consecutive round.** **STILL OWED, seventh round, and it is now
   worse than a queue item:** `24GATE-P1` measures that `-p 1` *serialised the `go test` scheduler and not the
   resource that actually contends* — three `just gates` reds that each pass ALONE, on a box-wide exclusive
   RAM disk. So the mitigation this hole asks to gate is itself measured insufficient. **Not gated this round**
   (its row's `Status` is EMPTY); recorded as the strongest form of the same debt.
8. **The prose the finding cites is now true, and I did not touch it.** **Right, for the right reason, and I
   am recording the agreement.** The sentence became true because `apply_one` now calls the act — not by being
   rewritten — and the census (`grep -n exam_worktree_mark scripts/mutants.sh`) is what a future prover should
   ask instead of reading the paragraph. This is `docs/04` #5 used correctly rather than invoked.

**On `GATES.md`:** the builder flags that `gates/D0/GATES.md` has no `G0.3u` row while every other `G0.3*`
gate has one, and that *"the index that would notice does not read `GATES.md`."* **Correct, and I did not fix
it this round** — the same is now true of `G0.15`. Recorded as a HOLE below rather than silently repaired,
because the interesting half is the second sentence, not the missing row.

---

## 5. WHAT THE BUILDER WAS RIGHT ABOUT

- **HOLE 4, and it earns a line of its own.** *"The condition is still written four times even though the act
  is written once, and a future edit can diverge one from the other exactly as the write did… I want it said
  plainly rather than discovered in pass 160."* It was discovered in pass **158**, twice (`24EXAM-P7`,
  `24EXAM-P8`), and both are that sentence. The report named the next two findings before they were found.
- **HOLE 8.** Leaving a sentence that became true standing, and naming the census that answers it, instead of
  rewriting it into truth. That is the correct reading of `docs/04` #5 and the opposite of the reflex.
- **HOLE 6.** *"A report is not evidence; that is my own standing rule."* — applied against its own report.

---

## 6. MY OWN ERRORS, NAMED

1. **My first `-force` mutant guard was defeated by a comment — `docs/04` #5, in a mutant I wrote to enforce
   `docs/04`.** The over-application check counted `exec.Command("hdiutil"` to prove the binary pin survived,
   and `scratch_sweep_darwin.go`'s own doc comment QUOTES `exec.Command("hdiutil", …)` while arguing why the
   bare name was wrong. It failed to apply and said *"over-applied — a bare-name hdiutil exec was
   introduced"*, which was false. **The runner caught it; I did not, and I had just written the paragraph
   about re-deriving onto expressions rather than prose.** Repaired by matching the CALL
   (`exec.Command("hdiutil", "detach"`) and the reason is now in the script.
2. **`G0.15` flagged its own header twice on first run** — the exact self-scan problem `G0.9`'s source
   describes at length, which I had read in this same pass while modelling the gate on it. Repaired by naming
   the unit without its `gates/` prefix in those two sentences.
3. **I read `--verify-applies`'s `SELF-MUTATION` output as a defect in my re-derived mutants** for one cycle,
   before working out it was the correct answer to an uncommitted `gates/` diff. No harm; recorded because the
   next reviewer to repair a mutant will hit it in the same order.

---

## 7. HOLES THIS ROUND LEAVES

1. **`G0.15` has no mutants — owed at its acceptance.** Two are obvious and I am recording them as hypotheses,
   not as claims: *make `g15RecordedMutants` return 1 unconditionally* (must red — it is the judgement), and
   *drop `gates/` from the scanned roots* (must red — it is more than half the corpus). Per r125's law these
   are predictions and two of four such predictions were wrong last time they were made.
2. **`gates/D0/GATES.md` has no row for `G0.3u` or `G0.15`, and no mechanism reads that file.** The builder
   flagged the first half; the second half is the finding. Not gated here — a gate over `GATES.md` membership
   is `G0.10`'s shape applied to a second index, and it should be decided as one thing rather than bolted on.
3. **`G0.15` cannot see a warrant that is not ADJACENT to its subject** (60 normalised bytes). Stated in the
   gate. A rewording that puts the epithet a sentence away escapes it, and widening the window until it cannot
   is how a census becomes a wolf-cry.
4. **`G0.15` does not read the round journals**, so the copy chain's later links (`REVIEW-r127`) are unguarded.
5. **The `REVIEW-r130` referent still dangles** (§2). Deliberately not repointed.
6. **`24GROUND-P18`'s disposition question is untouched and is not mine:** `gates/grounding-support-per-clause`
   is a second permanently-red package whose finding is SUPERSEDED. Retire it with its finding, or record why
   a permanently-red package is acceptable — but `TODO-A04-runsh.md:22` already measured what the first one
   cost (`A04`/`A05` regressed silently for nine commits behind `gates/antipattern`'s standing red).
7. **Six ledger rows carry an EMPTY `Status`** — `24GROUND-P19`, `24EXAM-P7`, `24EXAM-P8`, `24GATE-P1`,
   `24GATE-P2`, `24GATE-P3`. Three of them are the certification apparatus measuring itself. **The reviewer
   acts on `OPEN` only, so none of them is gateable**, and `24GROUND-P19` is now the **eighth** consecutive
   pass to say so.

---

## 8. THE STATE AT THIS COMMIT

| | |
|---|---|
| `just mutants` | **0 ROTTED** tree-wide (was 6 / 3 units). `EXIT=1` from pre-existing `MISSING` livegate arms + the new `G0.15` |
| `just tripwire` | **EXIT 0** — deterministic subset GREEN, every line printed its own observed count |
| `gates/D0` | `TestG015` is the ONLY fail in the package; `G0.3u` green |
| `gates/L3/l33` · `l34` · `L2.3` | MUTANT PASS 12/12 · 4/4 · 19/19 |
| `gates/grounding-frame-class` · `-position` | `ok` after the warrant corrections; `--verify-applies` 7/7 · 6/6 |
| `--exam-residue` | EXIT 0, worktree clean |
| `24EXAM-P6` | **ACCEPTED** (`G0.3u`, 2/2 by run) |
| `24GROUND-P18` | **GATED** as `G0.15`, RED at HEAD on three product comments — the builder's unit |
