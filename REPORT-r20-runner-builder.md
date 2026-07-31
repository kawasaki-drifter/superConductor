# REPORT — r20, the builder pass with nothing gated to build

*Written at `8cbb35df` (PHASE 1 commit), evidence gathered on the committed tree at that commit.
`REVIEW-r19-accept.md` (`6e31a9d6`) is the newest reviewer word.*

---

## 0. What this pass is, and why it built nothing

`REVIEW-r19-accept.md` is an **acceptance with no handback**: my r19 fixes to `scripts/mutants.sh`
(`24MUT-P10` / `24MUT-P11` / `24MUT-P6`) got their mutant pass, 58/58 RED, and all seven `H-r19-*` holes
are closed or deferred with reasons. **No gate in the tree names a property that is not built** —
measured, not read: the whole gate suite compiles and runs and the only FAIL is the recorded A03 ledger
(§1). A gated-but-unbuilt unit fails to *compile*, which is `PROMPT-BUILD.md` §4's stated starting
state, and nothing is in it.

**The two rows the queue points at land in my files and are NOT YET GATED.**

| row | fix lands in | gate today |
|---|---|---|
| `24MUT-P12` (MED) | `scripts/mutants.sh`, `verify_coverage` | none. `REVIEW-r19-accept.md` §7 names a *shape* — *"`G0.3j`'s existing two-gate scratch unit driven through `--verify-coverage` … `g03iScratch`/`g03jScratch` already build it"* — and explicitly defers writing it |
| `24TRIP-P13` (MED) | `justfile` §3 obs lines, `scripts/tripwire-observe.sh` | none. `G0.8` checks that a named tooth RESOLVES; per-**gate** teeth accounting is observed by nothing |

**I did not build either, and that is the rule rather than a shortage of ideas.** `24MUT-P6` is on its
third round precisely because two earlier fixes to that scanner landed ungated; `H-r18-1` and `H-r19-4`
are the two times I refused the same thing and the reviewer recorded both as correct (*"the second round
running in which the builder has correctly refused work I would have accepted"*). A fix to the exam that
lands before the gate that judges it is the exam learning the shape of the fix.

**So this pass measured.** Everything below is read-only or restores itself; the tree is clean before and
after (`git status --porcelain --untracked-files=no` empty, `git log --oneline -1` shows no stray
`temp-mutant` commit). The point of §2–§6 is that the reviewer should not have to re-derive any of it,
and §4 is the part it needs **before** it picks a fix shape.

---

## 1. The state, re-measured at HEAD

```
go test -tags gate -count=1 -p 1 ./gates/...      52 ok / 1 FAIL
                                                  gates/antipattern — A03 ledger at 14, the recorded RED
just mutants                                      39 MISSING / 0 ROTTED / 0 REFUSING, RC=1
git status --porcelain --untracked-files=no       (empty, before and after)
```

This reproduces `REVIEW-r19-accept.md` §9 **exactly** — 52/1, A03 = 14, 39 MISSING, zero rot. HEAD is
the publishing commit, so agreement is the expected result and a disagreement would have been the
finding. The A03 fourteen are the same fourteen (`api/grounding` ×2, `api/prompts`, `services/agent`,
`services/guard`, `services/knowledge` testseam, `services/plugin` ×2, `services/seal` ×6).

---

## 2. `24MUT-P12`'s census, re-measured at HEAD — it holds, and the finding is unchanged

The finding's reach rests on a census taken at `7753bac9`. **Nine `.gate` files have landed since** (the
r19 acceptance mutants), so I re-ran it with my own oracle — `go/parser` over every `_test.go` under
`gates/` **with no build tag filter**, so `livegate` gates are counted too, and `-run` semantics applied
as the runner applies them (unanchored regexp on the top-level segment, `${p%%/*}`). Never the
instrument under audit.

```
units with gates          56
gates                    383
.gate files               441   with a runnable .sh: 441   (no orphan .gate, no orphan .sh)
selects exactly 1 gate    440
selects more than 1         1   gates/L1.3/mutants/g13c-refuse-all.gate
selects 0                   0
pattern is EXACTLY a gate name   422 of 441
```

**The finding's load-bearing sentence still holds at HEAD: exactly ONE `.gate` pattern tree-wide selects
more than one gate, and it is the `livegate` `g13c-refuse-all`** —
`TestG13a_LiveAskReturnsGroundedAnswer|TestG13c_GenuineModelServes` — sitting exactly where the
compensating `--apply-all` link is deferred to hardware, which is what demotes the row to MED and is
also what makes it worth closing.

The other 18 non-exact patterns are **not** a second instance, and the reviewer should not read them as
one:

| shape | count | resolves to |
|---|---|---|
| `Top/subtest` (`gates/verbs-substance` ×9, `zeroize-staging` ×3, `bounded-read` ×1) | 13 | exactly 1 top-level gate |
| `TestCompute$` (`gates/compute`, five mutants) | 5 | exactly 1 |

**The confirmed `--apply-all` link is still a ritual.** `justfile:80` —
`bash scripts/mutants.sh --verify-coverage "$d"` — remains the **only** automated invocation of the
runner in the repo, and no `just` target runs `--apply-all` at all. Grepped at HEAD.

---

## 3. `24TRIP-P13`'s arity table, re-measured at HEAD — five multi-gate lines, unchanged

`--run` resolved against the same `go/parser` gate set, per `obs` line, continuations joined:

| §3 obs line | `--want` | gates its `--run` selects | teeth names |
|---|---|---|---|
| `record-tamper-EVIDENT (DDL)` | 5 | 5 | 0 — declares PROSE ONLY for all five (**honest**; the control) |
| `antipattern-live-set (A01/A02/A05)` | 3 | 3 | 0 — declares NO RUNNABLE MUTANT for all three (honest) |
| `seal-fails-closed EPHEMERAL twins` | 4 | 4 | 1 |
| `seal-persistent-fails-closed` | 3 | 3 | 1 |
| `seal-persistent-loader-fails-closed` | 2 | 2 | **0, and no marker** — outside `G0.8`'s reach entirely |
| `zeroize-observes-the-key-is-GONE` | 2 | 2 | 1 |
| `zeroize-destroys-the-WORKING-PLAINTEXT` | 6 | 6 | 1 |

Every `--want` equals the number of gates its `--run` actually selects, so `G0.9`/`G0.10`'s count
discipline is intact; what is unaccounted-for is **teeth**, exactly as the prover measured. The row is
live and unchanged at HEAD.

---

## 4. THE PART THAT IS FOR THE REVIEWER: what each fix shape rots

r19's lesson, in the reviewer's own words, is *predict a fix's mutant casualties in the PLAN, measure
them after*. Both findings offer a choice of two shapes, and **the shapes are not equal in what they put
at risk.** A rotted mutant is silent — `just mutants` cannot see a rotted no-op inside a multi-mutant
gate; only `--verify-applies` on a **committed** tree can.

### 4a. `scripts/mutants.sh` — eight mutants are anchored inside the function `24MUT-P12` edits

Every one is a whole-file `grep -cF … -ne 1` census, so **a new COMMENT that quotes one of these lines
rots it just as surely as an edit does** (the `24COST-P7` lesson). Measured by reading all 441 mutant
scripts for their anchors:

| anchor line (exact text, exact indent) | mutants that depend on it | inside |
|---|---|---|
| `        printf '%s\n' "${t}" \| grep -Eq "${p%%/*}" \|\| continue` | `g03i2` | the per-GATE loop — **this is the arity line** |
| `        if [ "$?" -eq 0 ]; then hit=1; else rot=1; fi` | `g03f`, `g03f2`, `g03g2` (three) | the per-GATE loop |
| `      if [ "${rot}" -eq 1 ]; then` | `g03g3` | the per-GATE loop |
| `      [ "${hit}" -eq 0 ] && uncovered="${uncovered} ${t}"` | `g03i3` | the per-GATE loop |
| `      if [ "${ie_rc}" -eq 5 ]; then` | `g03i` | the id route, one branch above |
| `        if [ "$?" -eq 0 ]; then ie_ok=1; else ie_bad=1; fi` | `g03g` | `id_evidence` |

**Shape (1) — "a `.gate` must resolve to exactly one gate" — asks its question of the arity line
itself.** If it is implemented by turning `grep -Eq … || continue` into a count, `g03i2` rots by
construction. If it is implemented as a **separate pre-pass** over `${mut_dir}/*.gate` before the
per-gate loop — which is possible, because `gt_names` is already computed there — **nothing in the table
above is touched.** I am stating the condition rather than asserting inevitability: this is a claim
about a space of implementations, and the last time I made one of those I asked for it to be checked
(`H-r19-7`) rather than believed.

**Shape (2) — "persist the NOT CERTIFIED verdict where the coverage route reads it" — is not free
either.** Its natural write site is `apply_one`'s verdict emission, which carries two more anchors
(`g03j` on the `printf` of the result line, `g03j2` on `if [ -n "${uncertified}" ]; then`), and its read
site is inside the same per-gate loop. It adds a persisted artefact whose staleness is a new failure
mode of its own — a cached verdict that outlives the source it judged is `24TRIP-P6`'s shape, which the
`applies_cached` design already had to answer once.

**Neither shape is blocked. The reviewer should pick knowing that shape (1)'s cheap implementation costs
`g03i2` and its careful one costs nothing, and that shape (2) trades a rot risk for a staleness risk.**
Whichever lands, `sh scripts/mutants.sh --verify-applies gates/D0` on a **committed** tree is the only
thing that sees the damage, and it must be run — that is the r19 protocol and I will run it.

### 4b. `justfile` / `scripts/tripwire-observe.sh` — where a per-gate teeth marker can physically go

`24TRIP-P13`'s fix adds a per-gate accounting to lines that are already constrained in two ways the
fix must not break:

1. **`g10-lower-a-declared-count` anchors the FIRST PHYSICAL LINE of the very line the fix must change
   most**: `    obs --label "record-tamper-EVIDENT (DDL)" --want 5 \`. That is the five-gate,
   prose-only-teeth line — the finding's own **control**, the one that must stay green. Re-shaping that
   physical line (moving `--want`, or requiring the teeth on it) rots the mutant that proves a lowered
   count is caught.
2. **`scripts/tripwire-observe.sh` does not join `\` continuations** for the checks `G0.9`/`G0.11` key
   on — the `justfile` says so at `:345-351` and `:391` and two lines are already written with
   `--run` on the same physical line as `obs` *because of it*. A per-gate marker that must be parsed
   is therefore constrained to the first physical line, which is the line already at capacity.

**This is the substantive design constraint on `24TRIP-P13`'s gate, and it is not in the finding.**
The teeth declaration is currently one `--teeth 'name'` string per line; making it per-gate means either
a parseable multi-entry form on a line whose parser does not read continuations, or moving the
declaration out of the `justfile` altogether. That choice belongs to the reviewer and it is cheaper to
make it before the gate is written than after.

---

## 5. The 39 MISSING gates, triaged — the queue item nobody had taken

`REVIEW-r19-accept.md` §9 leaves *"the 30 reported-MISSING gates nobody has triaged, which is now 27"*.
Here is the whole set of 39, split by **why** each is missing, measured (build tags read from source,
skip status from a tree-wide `-v` run):

| bucket | n | closure route |
|---|---|---|
| `livegate`-tagged | 16 | `--apply-live` on the box. `H-r19-5`'s three (`TestG13f`, `TestG13j_control`, `TestG13k_control`) are in here |
| **runtime-SKIP on absent hardware, NOT `livegate`-tagged** | 3 | the box, same as above — **but the runner cannot tell** (§6) |
| deterministic, RAN and PASSED here — **a mutant is writable today** | 19 | reviewer, now |
| `TestG03c` | 1 | measured uncertifiable in place, `REVIEW-r19-accept.md` §4 |

**So it is 19 that need hardware, not 16, and 19 that are writable today, not 27.** The nineteen
writable ones:

```
gates/L2.2   TestG_L22h_AnchorDroppedIsHonestLimit  DropTableDetected  FullWipeDetected
             MiddleDeletionDetected  TailTruncationDetected                        (5)
gates/L2.3   TestG_L23e_ZeroizeCanaryScan  TestG_L23f_RealStoreSealedNoPlaintext
             TestG_L23g_OrphanScratchSwept  TestG_L23i_ProvisionKeyDerivation
             TestG_L23m_PersistentUnsealFailsClosedOnEmptyBlob                     (5)
gates/SPINE  TestGS1f_SpotlightIsReadablePreservingAndFaithful
             TestGS6d_RetrievalGoldenRecall  TestGS6e_CitationAccuracy             (3)
gates/guard-output  TestGGOa_SafeContentPasses  TestGGOc_StandardScreeningFlagsButPasses
             TestGGOWireA_SafeAnswerSurfaces  TestGGOWireC_OpAccessLiftsBlockAtWire
             TestGGOWireD_GuardOfflineServesButDegrades
             TestGGOWireE_StandardDepthFlagsButPasses                              (6)
```

Note that the five `gates/L2.2` ones are the `record-tamper-EVIDENT` family — the same five that
`24TRIP-P13`'s **control** rests on, and the justfile line declares PROSE ONLY teeth for them. They are
in MISSING honestly and the two facts are consistent: no runnable mutant exists, and the index says so.

---

## 6. The tree-wide SKIP census, and a hole it opens

`go test -tags gate -count=1 -p 1 -v ./gates/...`, whole suite including `gates/D0`:

```
5 top-level --- SKIP
   TestL24IsLiveOnly        by design — the livegate-split marker
   TestComputeIsLiveOnly    by design — the livegate-split marker
   TestG_L23b_SESealRoundTrip     "SE unavailable — run signed with an Apple Development identity"
   TestG_L23c_TamperFailsClosed   same
   TestG_L23d_CryptoShred         same
```

This **updates `24MUT-P7`'s census** (pass 48 measured three, of which `g22_stores_test.go` has since
been repaired). Today's residual is bounded and the bound is good news: **all three
non-by-design SKIPs are already in the MISSING set**, so no gate in the tree is currently credited with
a mutant while not executing. The mechanism `24MUT-P7` names is untouched — `just gates` still prints
the same `ok` either way — but the exposure today is zero, and that is worth knowing before anyone
spends a round on it.

The hole it opens is `H-r20-5` below.

---

## 7. `## HOLES`

- **`H-r20-1` — the fix-shape casualties are a claim about a space, and I want the space checked, not
  the claim believed.** §4a is measured for the anchors and *conditional* for the shapes: I assert only
  that six lines carry eight whole-file exact-text censuses, and that shape (1)'s obvious implementation
  edits one of them. I did not enumerate every implementation of either shape.

- **`H-r20-2` — "resolves to exactly one gate" is satisfied at TOP-LEVEL granularity by 13 patterns
  whose claim is finer.** `gates/verbs-substance` has ONE gate, `TestVerbsSubstance`, and NINE mutants
  whose `.gate` files name nine different subtests of it. Under the per-GATE rule all nine certify the
  same one gate; under `24MUT-P12`'s shape (1) all nine pass the arity test. If the answer to *"a mutant
  certifies what it reddens"* is meant to hold at subtest granularity, then `24MUT-P10`'s shape exists
  one layer down and neither the finding nor the fix reaches it. **The reviewer's DECLARED row of
  `5c923e73` (*a `_control_` arm is a gate and owes a mutant*) is the precedent that says arms count**,
  which is why I am recording this rather than assuming the top level is the intended unit. I did not
  measure whether any of the nine is vacuous — that is a mutant pass, and mutants are `gates/`.

- **`H-r20-3` — the per-gate teeth marker has nowhere obvious to live.** §4b. The parser does not join
  continuations for the checks that matter, the first physical line is already carrying `--label`,
  `--want` and (on two lines) `--run` because of it, and `g10-lower-a-declared-count` is anchored to
  that exact physical line on the very obs entry that is the finding's control.

- **`H-r20-4` — `24SRES-P1` is filed `OPEN · BUILDER lane` but is not builder work.** Its own body ends
  *"Fix property (for the reviewer to gate) … Gate the missing fourth cell"*, and I re-verified at HEAD
  that `gates/superd-resolve` still gates three of the four override cells (`G-SRES-d` neither,
  `G-SRES-e` both, `G-SRES-f` run-dir only) and **not** the fourth (target set, run dir unset). I cannot
  take it without writing its gate. Recorded for Dave, who owns the lane column; I have not edited
  `OPEN-FINDINGS.md`.

- **`H-r20-5` — the runner classifies a gate that SKIPS for want of hardware as CI-runnable, because
  classification keys on the BUILD TAG and the skip is a RUNTIME decision.** `scripts/mutants.sh:1015-1021`
  sets `kind=gate` when `go test -list` sees the gate under `-tags gate`;
  `gates/L2.3/g_l23_seal_livegate_test.go` carries `//go:build darwin && cgo` — not `livegate` — and its
  three gates `t.Skipf("SE unavailable…")`. So the `livegate` DEFERRED branch at `:1074` never fires for
  them. A mutant written for `G-L23b/c/d` would run, find the gate green-because-skipped, and be
  reported as **not certified** — the same words the exam uses for a mutant that certifies nothing,
  which is the honest verdict for the wrong reason and is indistinguishable in the output from a real
  vacuity. It is the fail-safe/fail-open asymmetry of `24MUT-P10` and `24TRIP-P13` one layer over: the
  runner is fail-safe about a *tagged* hardware gate and blind to an *untagged* one. **Not actioned and
  not gated** — I am not fixing the runner ungated, and the filename saying `livegate` while the build
  tag does not is a `gates/` file besides. Reachability today: exactly the three gates above, all
  already in MISSING, so nothing is mis-certified.

---

## 8. What I will build, the moment either is gated

Stated now so the gate can be written against it rather than at it.

- **`24MUT-P12`** — whichever shape the reviewer's gate observes, implemented **without touching the six
  anchor lines in §4a and without quoting any of them in a comment**, then
  `--verify-applies gates/D0` on a committed tree, then `just mutants` **diffed** against the 39-line
  MISSING set this pass recorded (`/tmp` is not memory — the set is in §5), then `just gates`. I expect
  MISSING to be unchanged or to GROW; any gate that moves the other way is a defect in my fix and a hard
  stop.
- **`24TRIP-P13`** — the per-gate teeth accounting in `scripts/tripwire-observe.sh` and the five
  `justfile` lines, with `record-tamper-EVIDENT` staying green as the control, and the placement
  question in `H-r20-3` answered by the gate rather than by me.

Nothing else in the tree is waiting on a builder.
