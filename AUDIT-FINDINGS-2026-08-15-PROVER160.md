# PROVER PASS 160 — out-of-loop falsifier · HEAD `bb52ea0a` (previous pass: 159 at `1d2c8d05`)

**Delta audited:** `dd888cdf` + `d1abe4b7` (**reviewer r131** — six rotted mutants re-derived, `G0.15`
authored RED-at-HEAD, the reviewer's own nine false warrants corrected) · `3574a60d` (`REVIEW-r131`:
`24EXAM-P6` accepted by run, `24GROUND-P18` gated as `G0.15`) · `2c6da6f7` + `bb52ea0a` (**builder
`24GROUND-P18`** — three product warrants in `api/grounding/support.go` re-grounded, `G0.15` GREEN).

**Method.** Disposable clone at `/tmp/scprove160` (rebuilt once mid-pass, see §C4); all probes torn down; the
live tree carries only this file, three `OPEN-FINDINGS` rows and the `AUDIT-LOG` entry. go1.26.4 darwin/arm64.
`git status --porcelain` empty in the live repo at start and at end; HEAD unmoved at `bb52ea0a`.

**The delta is a warrant repair — prose in the product, plus the census that judges it.** So the pass was run
as *census-vs-defect*: not "is `G0.15` green" (it is), but **"is the class of defect it was built for actually
absent from the tree, and is the replacement warrant true?"** Three findings; all three came from running the
gate's own extractor with one of its assumptions removed, or from running the mutant the new warrant cites.

---

## §1 — `24GROUND-P20` (MED): the census keys on the EPITHET; the defect is the CITATION — and two live product sites still rest on the uncertified unit at HEAD

**WHERE.**
- `api/grounding/frame_test.go:72` (annotating the row at `:74`) — **uncorrected**
- `api/grounding/frameclass_test.go:176` (inside `TestIrrealisIsItsOwnClassAndNominalIsNotInIt`) — **uncorrected**
- the census: `gates/D0/g15_certification_warrant_test.go:71` (`g15Certified`) × `:96` (`g15Window = 60`) ×
  `:214-232` (`g15Claims`'s root set)

**THE PROPERTY CLAIMED.** `G0.15`: *"A CLAIM THAT A GATE UNIT IS ACCEPTED OR MUTANT-CERTIFIED MUST BE TRUE OF
THE TREE"*, over the STANDING corpus. And `2c6da6f7`'s landing claim: *"the three product warrants re-grounded
on units that are actually certified."*

**THE EFFECT MEASURED.** `TestG015_ACertificationClaimResolves` is **`ok` at HEAD** (1.107s) — 81 claims
extracted, 0 bad, floors (≥20 claims / ≥8 units) satisfied. I then re-ran the gate's *own* extractor,
verbatim, with one assumption removed at a time:

| probe | claims found | new sites naming a **zero-mutant** unit |
|---|---|---|
| A — the gate as shipped (w=60, its 6 roots + justfile) | 81 | **0** |
| B — same, window widened to 250 bytes | 165 | **3** (1 real, 2 are r131's own past-tense corrections) |
| C — same, negator check disabled | 89 | 1 (the builder's own *"which is NOT accepted"* — correct behaviour) |
| D — whole tree minus dated journals, w=60 | 84 | 1 (`OPEN-FINDINGS.md`, quoting the defect) |

The real one, and then the one **no window finds at all**:

1. **`api/grounding/frameclass_test.go:176`.** The failure message tells a future author: *"If that is
   deliberate, re-run `gates/grounding-support` **and `gates/grounding-support-per-clause` FIRST** — G-SUP-ctl
   is … **ACCEPTED** and required ADMITTED."* MEASURED: the epithet sits **130 bytes** past the unit name. The
   window is **60**, and the constant's own justification reads *"Every real warrant in the corpus at authoring
   is ADJACENT — the longest runs … **32 bytes** past the name."* A live product test directs the next author
   to consult, as a check, a unit that is RED at HEAD and can never be green.

2. **`api/grounding/frame_test.go:72` — and this one is invisible by CONSTRUCTION, not by window.** MEASURED:
   there is **no `accepted|certified` token within 300 bytes** of the unit name, at any distance. The sentence
   is:

   ```go
   // (These two are gates/grounding-support's own G-SUP-ctl
   // and gates/grounding-support-per-clause's ctl_neg — restated, not replaced.)
   {"floor/drops-coordinator", "Valve A will open but valve B will not open.", "Valve B will not open.", true},
   ```

   **That is the exact row `24GROUND-P18` is about**, in the product package's own test, still credited to
   `gates/grounding-support-per-clause`'s `ctl_neg` as the authority it was *"restated, not replaced"* from —
   in the same package, one directory from the three comments the round corrected.

**The unit it rests on, re-measured this pass:** `gates/grounding-support-per-clause` has **no `mutants/`
directory** (`ls`: a CONTRACT and one test file); it is **RED at HEAD** — `go test -tags gate` →
`summary: 6 recombination(s) admitted as backed`, FAIL; and `G-SPC-ctl-neg` is `ctl_neg_single_clause_stated`
at `g_spc_a_sentence_is_not_one_fact_test.go:56`, so the referent is real and the unit is the one the round
just proved is not authority.

**WHY THE GATE AND ITS MUTANT BOTH MISS IT** (`docs/06` §0). `G0.15` extracts on a **praise word** —
`\b(?i:accepted|certified)\b` — and then asks whether the praised unit has a recorded mutant. But the act that
does the damage is **resting a decision on a unit**, and that act needs no praise word to be performed. *"X's
`ctl_neg` — restated, not replaced"* is a complete warrant with no epithet in it. The census answers *"is any
praise false?"*; the finding was *"is any authority unresolvable?"* Those two questions have different extents,
and the gate's mutants orbit the first. Corollary the shape makes unavoidable: **deleting the epithet greens
the gate and leaves the warrant standing** — which is precisely the outcome the gate's own failure text calls
*"strictly worse than the state being complained about"* (reviewer's HOLE 1, named at authoring; this finding
is that hole with a live instance attached rather than a hypothetical).

**REACHABILITY / BLAST RADIUS.** Not a product-invariant breach: the required verdict at both sites is correct
today and every arm that decides it is green. It is the `24GROUND-P18` defect **still live at HEAD after the
round that closed it**, at 2 of the 22 standing references to the tree's 2 zero-mutant units
(`grounding-support-per-clause`, `grounding-support-within-sentence`). One of the two carries the round's own
subject row. Recorded limit found alongside: `OPEN-FINDINGS.md` — the standing ledger every role reads — is
outside the census's six roots, and its `24GROUND-P18` row carries the epithet inside the window.

**THE SHAPE OF THE FIX (a property, not code).** Do not widen the window and do not widen the epithet list —
both are the wolf-cry the gate correctly refused. Invert the question over the small set where it is cheap:
**every STANDING reference to a gate unit that has ZERO recorded mutants must carry an adjacent DISPOSITION
token from a closed set** (*is not authority* / *ASSERTS* / *BLOCKED* / *SUPERSEDED* / *RED at HEAD*),
epithet or no epithet. Today that is 2 units and 22 references — a floor a census can hold. It would have
caught both sites above **and** all five of `24GROUND-P18`'s originals, and it cannot be greened by deleting a
word, because the trigger is the unit's NAME.

---

## §2 — `24GATE-P4` (MED): the mutant the new warrant calls its evidence records ONE of the FOUR arms it reds — and the half the warrant leans on can be deleted with nothing red

**WHERE.** `gates/grounding-frame-class/mutants/gfrc-r-close-the-contrastive.gate` (one line) ×
`api/grounding/support.go:215-217` and `:560-561` (the two product sentences) ×
`REPORT-24GROUND-P18-builder.md:57-66`.

**THE PROPERTY CLAIMED.** The report's own headline: *"⭐ THE REPLACEMENT WARRANT IS MEASURED, WHICH THE OLD
ONE COULD NEVER HAVE BEEN … I did not take that from the mutant's header — a report is not evidence, including
a mutant's own. I applied it and ran the whole unit … **Exactly two arms, and they are the two the header
predicts.**"* And in the shipped product, twice: *"its recorded result is `G-FRC-r` RED **and** `G-FRC-e` RED
with it. Two arms red for one edit is what a real collision looks like."*

**THE EFFECT MEASURED — 1: the blast radius is four arms across three units, not two across one.**

```
$ sh gates/grounding-frame-class/mutants/gfrc-r-close-the-contrastive.sh   # applied
grounding-frame-class            FAIL     (GFRCe FAIL, GFRCr FAIL; a/b/c/d/w PASS)
grounding-frame-position         FAIL     (GFPSe FAIL; a/b/c/d/r PASS)
grounding-frame-punctuation      FAIL     (GFPPe FAIL; a/b/c/d/r PASS)
grounding-projection             ok
grounding-support                ok
grounding-support-per-fact       ok
```

The builder ran `-run TestGroundingFrameClass ./gates/grounding-frame-class/` — **the unit the mutant lives
in** — and concluded *"exactly two arms"*. The warrant it was writing names **three** units (`G-FRC-e` `e2`,
`G-FPS-e` `e6`, `G-FPP-e` `e6`), and the other two red as well. The measurement was scoped to the unit, not to
the claim. (This direction is *favourable* — the collision is stronger than advertised — which is exactly why
nothing complained.)

**THE EFFECT MEASURED — 2, and this is the finding.** `gfrc-r-close-the-contrastive.gate` contains one line:
`TestGroundingFrameClass/GFRCr_the_recorded_residual_is_still_the_residual`. So the runner asserts **one** of
the four. Constructed probe — delete the `e2_ctl_coordinator` row (12 lines) from
`g_frc_the_frame_is_a_class_not_a_word_list_test.go`, nothing else:

```
$ go test -tags gate -run TestGroundingFrameClass ./gates/grounding-frame-class/
  ok      4.491s                                     # GREEN before the mutation → the runner proceeds
$ sh gates/grounding-frame-class/mutants/gfrc-r-close-the-contrastive.sh
$ go test -tags gate -v -run TestGroundingFrameClass ./gates/grounding-frame-class/
  --- PASS: …/GFRCe_a_stripped_CONTENT_span_is_still_backed      # the warrant's other half: now GREEN
  --- FAIL: …/GFRCr_the_recorded_residual_is_still_the_residual  # the .gate's only line: still RED
$ go test -tags gate -run '…/GFRCr_the_recorded_residual_is_still_the_residual' ./gates/grounding-frame-class/
  FAIL                                               # → mutant RECORDED RED, unit stays certified
$ go test -tags gate -run TestG015 ./gates/D0/
  ok                                                 # → G0.15 green throughout
```

**The product sentence *"`G-FRC-e` RED with it"* becomes false and no gate anywhere reddens.**

**WHY THE GATE AND ITS MUTANT BOTH MISS IT.** A `.gate` file is a **specification of the arm a mutant must
red**, not a **record of what the mutant did red**. Every mechanism downstream — `--apply-all`,
`--verify-coverage`, `just mutants`, `G0.3*` — reads it as the former, which is right for certification and
wrong the moment a mutant is cited as *evidence for a cross-arm effect*. `G0.15`, the census that exists to
make warrants resolvable, resolves the **unit**, never the arm (the reviewer's HOLE 2, named at authoring:
6 new arm referents, no census) — so the one gate that reads this warrant reads the only half of it that is
still true.

**REACHABILITY / BLAST RADIUS.** No product-invariant breach at this HEAD: all four arms genuinely red today,
so the warrant is TRUE today. What is absent is the mechanism that would keep it true — and this is
`24GROUND-P18`'s own defect one commit later, inside the sentence written to replace it: a decision in the
shipped veto resting on a claim nothing resolves. Generic reach: any mutant header, CONTRACT row or product
comment that cites a **cross-arm** consequence has that consequence unrecorded; `gfrc-r` is the one currently
load-bearing in product source.

**THE SHAPE OF THE FIX (a property, not code).** A mutant cited as evidence for a collision must **record the
arms it reds, not just the arm it must red** — i.e. the runner captures the observed red set for each mutant,
and a census resolves cross-arm claims (in mutant headers, CONTRACT rows, product comments) against that
recorded set. Narrow, sufficient alternative if the recorded-set is too much: the `.gate` of a mutant whose
purpose is *"to measure a decision rather than to certify an arm"* (its own header's words) must name **every**
arm the decision collides with, and the runner must require all of them RED.

---

## §3 — `24EXAM-P9` (LOW): `H-24EXAM-1`'s two resolutions now contend for one hook path, and the frozen measurement that framed the hole is false at HEAD

**WHERE.** `gates/D0/CONTRACT.md:167-171` (*"Not frozen here, and why"*) × `.pre-commit-config.yaml:34-36`
(`gates-protected`, `entry: scripts/check-gates-protected.sh --staged`) × `drive.sh:170-177` (the 24EXAM-P1
enforcement installer) × `scripts/git-hooks/pre-commit`.

**THE PROPERTY CLAIMED.** The frozen D0 contract: *"**Measured: `.git/hooks/pre-commit` does not exist,
`core.hooksPath` is unset**, the `pre-commit` binary is installed but no installer for it exists anywhere in
the tree — so the declared `--staged` control has never run … **Two resolutions green that — install it, or
stop claiming it.**"* Recorded as hole `H-24EXAM-1`.

**THE EFFECT MEASURED.**

```
$ git config core.hooksPath                    # LIVE repo
scripts/git-hooks                              # → the frozen "core.hooksPath is unset" is FALSE at HEAD
$ printf '#!/bin/sh\necho "DOTGIT-HOOK RAN" >&2\nexit 1\n' > .git/hooks/pre-commit; chmod +x …
$ git commit -m "probe"
  (no "DOTGIT-HOOK RAN")                       # → .git/hooks/ is shadowed; the framework path is dead
  COMMIT REFUSED — an interrupted exam's residue is in this repository (24EXAM-P1 / 24EXAM-P5)
$ pre-commit install
[ERROR] Cowardly refusing to install hooks with `core.hooksPath` set.
hint: `git config --unset-all core.hooksPath`
```

So: `24EXAM-P1`'s enforcement (`drive.sh:174`, added later, correctly and deliberately — *"core.hooksPath is
per-clone config, so set it here every run"*) has **taken the hook path**, and `pre-commit` refuses to share
it. `H-24EXAM-1`'s first resolution — *install it* — is now **not performable**, and the tool's own hint
instructs the operator to `git config --unset-all core.hooksPath`, which is the one config carrying the
residue-burial guard. Nothing in `gates/`, `scripts/` or the justfile observes the collision; the only mentions
of `core.hooksPath` outside `drive.sh` are the stale prose above, a comment at
`gates/D0/g02d_the_control_discriminates_test.go:168` and a mutant header — all three repeating *"unset"*.

**WHY NOTHING CAUGHT IT.** Two controls, authored a fortnight apart by two units, each correct in isolation,
sharing one operating-system-level resource that neither unit's contract names. The seam is owned by neither —
`docs/06` §0's shape, and this pass's §1 of the prompt (*"where two functions are each correct, probe them
together"*).

**REACHABILITY / BLAST RADIUS.** No product effect; loop integrity only, and the live enforcement is intact
(see C1 below — I measured it working). The cost is a frozen contract asserting a false premise, and a
recorded hole whose stated resolution set is unreachable — so the next author to pick up `H-24EXAM-1` will
either follow a hint that disables the residue guard, or discover the collision the way I did.

**THE SHAPE OF THE FIX (a property, not code).** The `H-24EXAM-1` paragraph's *"Measured:"* clause must be
re-measured and its resolution set re-stated, and the property worth gating is the one that survives the
restatement: **`.pre-commit-config.yaml` may not declare a hook whose installation path is occupied** — i.e.
either the `gates-protected` control moves into `scripts/git-hooks/pre-commit` (the path that is actually
live), or the declaration is withdrawn. A declared control on a shadowed path is `docs/04`'s "declared but not
real" shape with an OS-level cause.

---

## §4 — What I could NOT break (recorded so the next pass does not re-run it blind)

- **C1 — the exam-residue guard works, end to end, and I proved it by accident.** Running
  `go test -tags gate ./gates/D0/` in the clone stranded `temp-mutant g03g3-no-rot-denies-coverage.sh` as HEAD
  (`gates/D0/g03g_a_rot_reaches_missing_test.go:97` creates its synthetic units inside the real repo root and
  drives `scripts/mutants.sh` against it) — and **that commit swallowed my unrelated 12-line uncommitted edit
  to a frozen gate table**, after which `git status` read clean. Every guard then did its job: `--exam-residue`
  named the sha and the mutant and said *"`git status` is clean and will stay clean; that is the finding, not a
  symptom"*; the `scripts/git-hooks/pre-commit` hook **refused my next commit** and printed the listing;
  `drive.sh:155/196` checks it at round start and after every honest commit. This is not hypothetical for the
  builder either — `11ddfde7` (2026-08-13) is *"REVERT the temp-mutant left applied at HEAD by a killed mutant
  runner … + the builder hand-mutation it **swept into that commit**"*. **Operational note for the next
  prover: never run `gates/D0` in a tree carrying uncommitted probe edits.**
- **C2 — the replacement warrant's referents are TRUE.** Checked one by one against the files, not the report:
  `G-FRC-e` `e2_ctl_coordinator` (`g_frc_…_test.go:145`) and `G-FPS-e` `e6_ctl_coordinator` (`g_fps_…:240`) and
  `G-FPP` `e6` (`g_fpp_…:159`) all carry chunk *"Valve A will open but valve B will not open."* ⊢ claim
  *"Valve B will not open."* required ADMITTED; `G-FRC`'s pinned residual `r1_contrastive_caveat_still_admitted`
  (`:173`) is the pump sentence, ADMITTED; all three units `ok` at HEAD and all three accepted (r127, r128,
  r129). The prose repair is substantively right; §2 is about what keeps it right, not about whether it is.
- **C3 — the negator check is not a live bypass.** With `g15Negator` disabled the census gains 8 claims and
  exactly one flagged site — the builder's own *"which is NOT accepted"* — so the denial-skip is doing what it
  says on today's corpus. It remains a one-word green-button (insert *"no"* between name and epithet), which is
  the same class as §1 and is folded into §1's fix rather than filed separately.
- **C4 — `G0.15`'s anti-vacuity floors have real headroom**: 81 claims over ≥8 distinct units against floors of
  20 and 8, and both constructed controls (`g15CheckJudgement`, `g15CheckExtractor`) execute before the corpus
  walk. The failure mode of "a scanner that reads nothing" is genuinely closed.
- **C5 — no rot introduced by the delta at the sites I touched**: `grounding-frame-class`,
  `-position`, `-punctuation`, `-projection`, `grounding-support`, `grounding-support-per-fact` are all `ok` at
  HEAD, and `gfrc-r` applies and reds. I did **not** re-run `just mutants` tree-wide this pass (pass 159 did;
  r131 reports 0 ROTTED) — so the tree-wide rot figure is **carried, not re-measured**, and that is a gap in
  this pass, stated rather than hidden.

## §5 — Tripwires (§3 of the prompt), executed this pass

`just tripwire` **EXECUTED, deterministic subset GREEN, EXIT 0**; `--exam-residue` clean and the clone at
`bb52ea0a` with an empty `git status` afterwards.

| tripwire | this pass |
|---|---|
| the record is append-only | **PROVEN** — surface (`G22a`) and EFFECT (`G22g`), 1/1 each |
| no unauthenticated file read on the loopback API | **PROVEN** — `GStoreI_TraversalTagFailsClosed`, 1/1 |
| provenance never launders | **PROVEN on the deterministic half** (`G12g`, 1/1); **tier half `L1.3/TestG13e` UNREACHABLE-BY-PROVER** (LIVE) |
| the seal fails closed | **PROVEN on the persistent family** (`G_L23j`/`m`/`n`/`p`, 1+3+2+2); EPHEMERAL twins UNREACHABLE-THIS-ROUND (1 ran, 3 skipped — a SKIP is not a pass); RUNTIME trigger (`operator-runtime/TestGOprtA`) UNREACHABLE (LIVE) |
| **the sandbox denies network** | 🚨 **UNREACHABLE-BY-PROVER for an EIGHTH consecutive pass** (`L1.2/TestG12a_NetworkDeniedByEnforcement`, LIVE) |

🚨 **`sandbox-denies-network` is a `docs/00` §2 COMPUTE property that no automated pass has ever proven — only
its profile text.** Eight passes is no longer staleness; it is a load-bearing property with no automated
observer, and it needs a hardware hour in front of Dave, not a ninth line in a prover log saying so.

## §6 — §4b, the intent pass: the self-check, and why no new row

**The self-check first, because §4b says to run it on myself before the units.** Re-reading `docs/00-PRODUCT.md`
from the file: it is a NATSEC appliance defined by three verbs — ANSWER, REPORT, COMPUTE — for *"operators who
cannot build software"*, and *"everything else in this platform exists to make those three trustworthy."* My
working summary of this project, carried in memory across passes, is **almost entirely about the certification
apparatus** — censuses, warrants, mutant rot, gate windows. That is a real drift in the reader, and I record it
as §4b instructs: **the last three prover passes (158, 159, 160) have all found their findings in the
apparatus rather than in the product, and the compressed context that judges "is this the thing we set out to
build" is now shaped by the apparatus.** Stated so the next pass can correct for it, and so a low product
finding rate is not read as a quiet product.

**On the units: `24INTENT-Q7` already asks this question and I am NOT re-filing it.** `docs/00:116`
(2026-08-13, operator-decided) redirects `grounding.ChunkBacksClaim` off the lexical axis onto a meaning-aware
entailment check. Q7 filed that at two rounds of subsequent lexical work (`P14`, `P15`). MEASURED at this HEAD,
the count is now **five** — `P14`, `P15`, `P16` (position), `P17` (punctuation), `P18` (the warrants for a
lexicon asymmetry) — `G-SWS`, the redirect's driving gate, is still **BLOCKED**, and no implementation or
queued item for the NLI/entailment specialist exists in the tree (`api/grounding/support.go:460` and
`frameposition_test.go:114` name `docs/00:116` only as *"the day the ceiling moves"*). `24GROUND-P18` is the
first of the five whose entire content is **prose about which gate unit certifies which row** — a unit whose
justification chain bottoms out in the certification apparatus rather than in a `docs/00` sentence, which is
§4b's stated tell. **I am not qualified to call it and do not.** Q7 is `OPEN — OPERATOR`; this is the evidence
for it having grown from two rounds to five, recorded here rather than as a duplicate row.

## §7 — Probe classes run this pass

(1) **census-vs-defect**: re-run the gate's own extractor with one assumption removed at a time — window,
negator, corpus roots [new]; (2) **epithet-free citation search** — search for the ACT the census names rather
than the WORD it matches [new, and it is where §1 came from]; (3) mutant blast-radius measured across every
unit the warrant names, not the unit the mutant lives in [new]; (4) **constructive falsification of a
warrant's cited fact** — delete the row the sentence leans on and ask whether any mechanism reddens [new, and
it is what turned §2 from an observation into a finding]; (5) referent check, by file, on all six new arm
referents; (6) seam probe across two independently-correct controls sharing one OS resource [new — §3];
(7) tripwire execution; (8) accidental-state probe (§4-C1, unplanned, and the most instructive thing that
happened this pass).

**Not run, and named so the gap is visible:** tree-wide `just mutants` rot census (carried from pass 159 and
r131, not re-measured); `just gates` tree-wide (pass 159 measured 97 ok / 5 FAIL / EXIT=1 and `24GATE-P1` is
the open row about it); any LIVE-hardware probe.
