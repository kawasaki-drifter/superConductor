# AUDIT FINDINGS — PROVER PASS 155 (out-of-loop falsifier)

**HEAD `78d46c7b` · previous pass 154 at `9b90b649` · 2026-08-13**
**Delta:** `8535cc34` (salvage of pass 154 + builder r4) · `499132fd`/`9a119d4f` (`24EXAM-P5` fix — my own
pass-154 finding) · `68aa857f` (ledger) · `f2b497f7` (**reviewer r126** — `G-PRJ` ACCEPTED 5/5, `24GROUND-P15`
gated as `G-FRC`) · `f1c2ed99`/`1a6421b5`/`4161373a` (**builder** — the `G-FRC` fixture and the P15 fix) ·
`2bc61643` (a temp-mutant commit left at HEAD by a killed runner) · `11ddfde7` (its deliberate REVERT) ·
`78d46c7b` (builder probes).

**Environment.** go1.26.4 darwin/arm64, macOS 26.5.1, `just 1.55.1`, `/usr/bin/sandbox-exec` present, Ollama
roster resident (`olmo3-instruct:7b`, `llama-guard3:1b`). **SE NOT obtainable this pass** (see §3 T1).
Throwaway trees `/tmp/p155/{repo,pre,exam,trip}` — all torn down. The live tree carries only this file, two
`OPEN-FINDINGS` rows, one OPERATOR-lane question row and the `AUDIT-LOG` entry.

**ALL VERDICTS RUN. 2 NEW FINDINGS + 1 OPERATOR-LANE QUESTION + 1 ROT ITEM.**

---

## §0 FIRST, THE HOUSEKEEPING I VERIFIED — the `2bc61643` incident is properly closed

The revert is **complete by measurement**, not by assertion:
`git diff 4161373a..HEAD -- api/grounding/support.go scripts/tripwire-observe.sh` is **empty**, and the whole
`git diff --stat 4161373a..HEAD` is one new test file. The live repo's `--exam-residue` is **EXIT 0** with a
recorded clean point at `11ddfde7`. Pass 154's un-reverted `core/capability/capability.go` mutant is gone.

**And the history half of the residue detector is sound — I reproduced `24RUN-P11` live, by accident, and it
caught it.** Killing a `./gates/...` sweep in `/tmp/p155/repo` parked that clone's HEAD on
`51b54d56 temp-mutant g07-forge-a-green-line-without-the-glyph.sh` with `git status --porcelain` **empty**;
`--exam-residue` named it, correctly annotated `(and it is HEAD)`. That is the mechanism working.

---

## §1 FINDING `24GROUND-P16` (MED, REVIEWER lane, gate-first) — THE FRAME CLASS IS CLOSED OVER ONE SYNTACTIC POSITION, AND THE UNIT'S OWN CEILING DOES NOT SAY SO

### Where

`api/grounding/support.go:178-205` (condition (5), the `dropsFrontedAdjunct` call) ×
`:207-230` (`dropsFrontedAdjunct` — `strings.Index(sentence, ",")`, the FIRST comma, LEADING segment only) ×
`:150-176` (condition (4), `frameOperatorsIn` parity — scans the WHOLE sentence, position-independent) ×
`gates/grounding-frame-class/CONTRACT.md` §1 `FRC-1`, §4 (all ten frozen refuse rows), §4 `G-FRC-r` (the
pinned ceiling) × both served doors: `services/agent/backing.go:96` and `cmd/scd/attribute.go:62`.

### The property claimed

`FRC-1`, verbatim: *"WHETHER THE FRAME SURVIVED IS A QUESTION ABOUT THE CLASS OF MATERIAL DROPPED, NOT ABOUT
WHICH WORDS ARE ON A LIST … whatever the operator's surface form and whether or not it happens to be one
token."* The product comment goes further and says condition (5) *"is the half of this rule that is closed
over a class rather than over a list … There is no vocabulary here at all, which is the point: the rule
cannot be defeated by choosing a different word."*

`FRC-4` then requires that what the unit does **not** close is **frozen as a value** in `G-FRC-r`, because
*"a ceiling that lives in prose is a ceiling that reads as coverage."*

### The effect measured

**The rule cannot be defeated by choosing a different word. It is defeated by choosing a different POSITION.**
Same adjunct, same claim, three positions, run against the real exported veto at HEAD:

| adjunct | in lexicon? | FRONTED `"<adj>, MAIN."` | TRAILING `"MAIN <adj>."` | TRAILING `"MAIN, <adj>."` |
|---|---|---|---|---|
| `pending certification` (`G-FRC-a1`) | YES | refused | refused | refused |
| `as long as power is present` (`G-FRC-b2`) | YES | refused | refused | refused |
| `subject to operator approval` (`G-FRC-b1`) | YES | refused | refused | refused |
| `under sustained thermal load` | no | refused | **ADMITTED** | **ADMITTED** |
| `absent a redundant controller` | no | refused | **ADMITTED** | **ADMITTED** |
| `per Annex C of the vendor submission` | no | refused | **ADMITTED** | **ADMITTED** |
| `for factory acceptance builds only` | no | refused | **ADMITTED** | **ADMITTED** |

**4 of 4 non-lexicon adjuncts admitted in trailing position; 3 of 3 lexicon adjuncts refused in every
position.** Condition (4) — the LIST — is position-**independent**. Condition (5) — the half sold as class
closure — is position-**dependent**, and it closes exactly one of three positions. **So outside the fronted
position the veto's reach is exactly the lexicon again**, which is the state `24GROUND-P15` was filed to
end. Four of those seven rows are the builder's OWN condition-(5)-in-isolation rows
(`api/grounding/frameclass_test.go`), moved after the verb and nothing else changed.

### MEASURED ON THE SHIPPED CORPUS — not a synthetic sentence

`gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt`, verbatim, the corpus the live `G1.3m` and the
`24GROUND-P12` live probes actually ingest, and the sentence `G-SUP-ctl` is built from:

> chunk: `"The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load."`
> claim: `"The primary coolant loop operates at a nominal pressure of 47.3 bar."` → **ADMITTED**
> control, identical adjunct FRONTED: `"Under standard load, the primary coolant loop operates at a nominal
> pressure of 47.3 bar."` ⊢ same claim → **refused**

The corpus asserts the pressure only under standard load; the claim asserts it flatly, is served `measured`,
and carries a footnote to the sentence that qualifies it. A second shipped row behaves identically
(`"The full shutdown must complete within eight minutes of the initiating alarm."` ⊢ `"… within eight
minutes."` → **ADMITTED**). **This is `CONTRACT` §1's own one-variable differential with POSITION as the one
variable** — same claim, same source sentence, same content, opposite verdict.

### Why the gate and its mutants miss it

**Every one of the ten frozen refuse rows in `§4 G-FRC-a/-b/-c` is either fronted-comma or lexicon-carried,
and so is every row in the builder's isolation test.** The unit samples the class along the vocabulary axis
and holds position fixed, so no arm varies the thing that decides. The seven owed mutants in §7 all mutate
the *rule's verdict or its vocabulary* (`gfrc-a-readmit-the-condition-class`,
`gfrc-b-single-token-membership-only`, `gfrc-c-fold-irrealis-into-hedging`, …) — **none moves an adjunct**,
because a mutant is authored against the author's model and that model holds the frame to be a thing with a
*surface form*, not a thing with a *site*. This is `24GROUND-P15`'s own complaint one level down: P15 said
*"(4) closes the class the fixture instantiates, not the class the finding names"*; (5) closes the **position**
the fixture instantiates, not the position class.

**And `FRC-4` is the reason this is a finding rather than a known residual.** The ceiling is required to be a
**value**, pinned in `G-FRC-r`. `G-FRC-r` pins exactly two rows — `r1` the contrastive caveat and `r2` the
scoped conjunct — and **neither is the trailing position**; the product comment's *"LEADING ONLY, AND THAT
ASYMMETRY IS A DECISION"* justifies the asymmetry solely by the coordinate-clause argument, which does not
reach a **comma-less** trailing adjunct at all. So the unaddressed half is carried in prose, under a
justification that does not cover it — precisely what `FRC-4` forbids.

### Reachability / blast radius

Live at HEAD on **both** served doors — `ChunkBacksClaim` has exactly two non-test call sites,
`services/agent/backing.go:96` (`keptCitations`, the model's own citation, `24GROUND-P12`'s fix) and
`cmd/scd/attribute.go:62` (the `ungrounded→measured` upgrade) — so a trailing-adjunct strip is admitted at
both, served `measured` + cited on `/v1/ask` and `/v1/report`, and written to the append-only record. No
adversary, no corpus plant: the shape is ordinary specification English and it is in the shipped fixture
corpus. **Not a regression** — measured identical at `f2b497f7` (pre-P15); P15 closed the fronted position
and left this one exactly as it was. **MED, not HIGH**: it is over-**claim** by dropped scope rather than a
substituted number or entity, the direction `24GROUND-Q1` already ruled a lexical/surface proxy cannot
close; and I did not obtain a LIVE model draw exhibiting it (see §5 NOT RUN).

### The shape of the fix — a property, never code

**The rule must decide on the ADJUNCT, not on its SITE.** Whatever mechanism is chosen, the same
scope-bearing material dropped from the same sentence must reach the same verdict whether it was fronted,
trailed, or comma-delimited or not. **Two acceptable outcomes, exactly as `CONTRACT` §2 already holds open:**
close the position class, **or** narrow honestly — in which case the trailing position must be **pinned as a
value in `G-FRC-r`** with its recorded reason, not left in prose.

**Gate arms (the reviewer authors these, not me).** The differential must vary POSITION with everything else
fixed: one non-lexicon adjunct, one claim, the fronted source REFUSED and the trailing source required to
reach the *same* verdict; plus the floor — an ordinary sentence that merely says more, and `G-FRC-e`'s three
content-floor rows, must stay ADMITTED. **Certifying mutant:** re-narrow condition (5) to the leading segment
only ⇒ the trailing arm reds, green-before.

### ⚠️ ROT, same commit, carried here because it is the same cause

**`gates/grounding-projection/mutants/gprj-c-refuse-the-world.sh` has ROTTED at HEAD**, and `4161373a` did it:
the P15 fix added a second one-tab `return true` to `sentenceBacksClaim`, and the mutant anchors on there
being exactly one. MEASURED both sides — `--verify-applies gates/grounding-projection` at **`f2b497f7`
(r126's own acceptance point): EXIT 0, "all 5 recorded mutant(s) still apply"**; at **HEAD: EXIT 1, ROTTED**.
So `G-PRJ`, accepted 5/5 this round, is **one-fifth certified by nothing one commit later** — and the arm that
rotted is `gprj-c-refuse-the-world`, the refuse-the-world degenerate, i.e. exactly the guard `FRC-3` leans on.
Reviewer's file (`docs/03` §3); recorded, not repaired.

---

## §2 FINDING `24EXAM-P6` (LOW–MED, REVIEWER lane, gate-first) — THE WORKTREE HALF OF THE RESIDUE DETECTOR IS INSTALLED ON ONE OF THE TWO RUNNERS, AND ITS GATE DRIVES THE FIX'S OWN FIXTURE

### Where

`scripts/mutants.sh:626-627,636,652,663` (**every** marker write/clear site — all inside `mutant_applies`) ×
`:497` (`exam_mark_worktree`, the synthetic fixture) × `apply_one` (`:1709`+) — **zero marker sites** ×
`:2405` dispatch (`--apply`/`--apply-all`/`--apply-live` → `apply_one`; `--verify-applies` → `mutant_applies`)
× `gates/D0/g03t_a_worktree_residue_is_visible_test.go:53-64`.

### The property claimed

`mutants.sh:216-222`: *"The runner leaves a marker on such an apply … the detector answers over the UNION.
… committed and uncommitted residue are one incident in two states."* And `--exam-mark-worktree`'s own
comment: *"so the state `--exam-residue`'s worktree half reads has ONE definition and **the gate for it
cannot drift from the runner**."*

### The effect measured

**There are two runners and only one of them marks.** Census: every marker write is inside `mutant_applies`
(`--verify-applies`). `apply_one` — which is what `--apply`, `--apply-all` and `--apply-live` call, i.e. the
runner every mutant certification and every reviewer acceptance in this project uses — writes none.
**MEASURED by sampling a live `--apply-all gates/grounding-projection` once a second for 12 s:** HEAD cycles
onto and off `temp-mutant …` commits (~5 s per mutant), and `marker=''` at **every** sample.

**And the state itself is still invisible.** Simulating pass 154's end state exactly — a mutated tracked
product file, uncommitted, no marker — in a clone with a clean point recorded:
`--exam-residue` → **EXIT 0**; `scripts/git-hooks/pre-commit` → **EXIT 0**. `git status` shows ` M
api/grounding/support.go` and nothing that governs the loop says a word.

**Graded honestly, and this is why it is LOW–MED and not higher.** `apply_one`'s *dominant* exposure — the
~5 s per mutant with the mutation sitting in a temp-commit — is covered by the **history** half, which I
positively confirmed working in §0. Its uncommitted windows (mutate→commit, and `reset --soft`→`restore_tree`)
are **sub-second** and I did **not** win the race in 12 s of sampling. What remains genuinely uncovered and is
**not** a race: `restore_tree` FAILING (the `ao_damaged` path — loud, but leaves an unmarked mutated tree that
the detector then calls clean), and an operator/builder hand-mutation, which is **exactly what `11ddfde7`
records happening this round.

### Why the gate and its mutant miss it

**`G0.3t` creates the state it detects by calling `--exam-mark-worktree`, a helper the fix shipped for this
purpose.** It never invokes `--apply`, `--apply-all` or `--verify-applies`. So the gate certifies *the
detector reads the marker* and is structurally incapable of observing *which runners write it* — the
comment's claim that the fixture keeps the gate from drifting from the runner is the one thing the fixture
cannot do. This is my own pass-154 law one turn on: **a fixture that manufactures the state under test can
only certify the half of the mechanism that reads it.**

### The shape of the fix

**Property:** *the marker is written by every path that puts a mutation in the working tree, and the gate
observes a REAL runner rather than a fixture.* **Gate arm:** drive an actual `--apply` (or `--apply-all`) and
assert the marker exists while the mutation is live and is gone after the confirmed restore — a
`restore_tree`-failure arm is the direct one, since it needs no race. **Certifying mutant:** delete the
marker write from the runner ⇒ that arm reds; today it would red nothing.

---

## §3 TRIPWIRES — 4 of 5 fully re-executed; T1's SE half UNREACHABLE-BY-PROVER this pass

Run on a clean clone, serially, nothing else in flight. `just tripwire` → **deterministic subset GREEN, 40
observation lines, each printing its own OBSERVED count.**

| | verdict |
|---|---|
| **T1 seal fails closed** | ⚠️ **PARTIAL.** `TestG_L23a_SoftwareKeyRefused` PASS · `TestG_L23n_NoRouteUnwrapsUnderNonEnclaveKey` PASS · `TestG_L23n_ReopenBranchIsNotDeclaredUnreachable` PASS. **`TestG_L23b`, `TestG_L23c_TamperFailsClosed`, `TestG_L23d_CryptoShred` all SKIPPED — *"SE unavailable … run signed with an Apple Development identity"*.** **The core tamper-fails-closed property has no SE-resident proof this pass. Last genuinely proven: pass 152 (`b3d81302`).** Pass 154 saw the same regression. **Marked unreachable-by-prover, not clear.** |
| **T2 sandbox denies network** | ✅ **GREEN, LIVE by enforcement** — `TestG12a_NetworkDeniedByEnforcement` ok. |
| **T3 provenance never launders** | ✅ GREEN — `TestG12g` ok. *(Its frame-position axis is §1's subject.)* |
| **T4 record append-only** | ✅ GREEN — `TestG22a` + `TestG22g` ok. |
| **T5 no unauthenticated file read** | ✅ GREEN — `TestGStoreI` (`gates/STORE`) ok. |

**A CONTAMINATION I CAUSED AND AM RECORDING SO IT IS NOT MISREAD AS A FINDING.** My first `just tripwire` run
came back **RED** on `seal-orphan-scratch-swept` (`TestG_L23g_OrphanScratchSwept`). It was mine: three orphan
`scd` processes from earlier gate runs were still alive (two of them from my own `G-VCV` attempt). Killed
them, re-ran serially, **GREEN**. Worth one line for the next pass: **the gate suite leaks `scd` processes
that outlive their test, and a leaked one makes a later `L2.3` tripwire RED** — an infrastructure fragility,
not a product regression, and I did not chase it further.

**Also observed, not filed:** `gates/grounding-support-per-clause` is **RED at HEAD** and has been at every
commit I bisected (`9b90b649`, `f2b497f7`, `4161373a`, HEAD). This is **correct and expected** —
`24GROUND-P10`'s ledger status is *"SUPERSEDED … clause-granularity axis retired"*. But it means
`just gates` (`./gates/...`, no exclusion) **cannot exit 0 at HEAD**, so its exit code carries no signal and
a genuinely new red is indistinguishable from the retired one. That is the `24TRIP-P16` camouflage class at
the top-level recipe; I am **not** filing it, because the retirement is an operator decision and how a
retired-axis unit should be parked is his call, not a defect I can grade.

---

## §4b THE INTENT PASS — `docs/00` re-read FROM FILE before judging any unit

**Self-check first. No prover self-drift this pass**, with one honest note: I carried *"`24GROUND-Q1` retired
the lexical axis"* as settled background, and re-reading `:116` is what showed me the retirement is scoped to
the **granularity** descent (`P10`/`G-SPC`, *"any `P11`+"*) and not to the **frame** axis `P14`/`P15` run on.
My summary was right about the decision and had compressed away its scope — the same failure shape passes 151
and 152 each recorded, third pass running, and I think the repetition is the signal.

`24GROUND-P16` and `24EXAM-P6` are both intent-**CONVERGENT**: neither proposes capability, one measures an
IMMUTABLE invariant (`docs/00:47`) and the other measures the loop's own integrity mechanism.

### OPERATOR-LANE QUESTION `24INTENT-Q7` — surfaced, not decided

`docs/00:116` (2026-08-13, **your** decision) resolved `24GROUND-Q1` on the ground that *"a lexical proxy
structurally cannot reach `:47`'s immutable zero"* and **redirected `grounding.ChunkBacksClaim` onto a
meaning-aware entailment check** — a small local NLI specialist or a constrained model-based veto.

Since that decision the loop has landed, on that same function: `24GROUND-P14` (a frame-operator **word
list**) and `24GROUND-P15` (**more words**, phrase-capable membership, plus one syntactic rule). Meanwhile
`G-SWS`, the driving gate for the (b)-redirect itself, is **BLOCKED** and has been since pass 151.
`P12` and `P13` were coverage and input-space defects and I judged both convergent at the time; `P14`/`P15`
are the veto's **algorithm**, on the axis your decision called structurally insufficient.

**And this pass's measurement is evidence for your own conclusion, not against it:** P15's syntactic rule —
the half explicitly sold as *"closed over a class rather than over a list"* — turns out to be an enumeration
too, over **positions** instead of words, and it closes one of three.

**The question, and it is a question:** is two rounds of hardening the interim proxy while the named
replacement stays blocked the intended sequencing — or has the (b)-redirect quietly become the thing that
never happens? I am not qualified to call this: the work is honest, each unit is locally justified, every
gate is real, and hardening an interim while a replacement is blocked is a perfectly reasonable engineering
choice. **You decide; I only measured that it is happening.**

**Carried up with it (the reviewer raised it and cannot fix it):** `gates/grounding-frame-class/CONTRACT.md`
§6 residual 4 — *"`docs/` freezes the frame property nowhere … **three consecutive product invariants now
live only in gate contracts**"*, upheld at `REVIEW-r125` §4 and again at r126. The reviewer cannot edit
`docs/`. That is a governance drift signal independent of the question above.

---

## §5 PROBE CLASSES RUN — and what was NOT run, so the gap is visible

1. **Syntactic-position census of a rule sold as class closure** (NEW — the one that found §1: for a rule
   claimed closed over a class, hold the class member fixed and vary the *site* it occupies, instead of
   varying members. The natural successor to 151's caller-census and 152's input-space census: **151 asked
   which callers reach the door, 152 which inputs the door recognises, 155 asks where the input may STAND.**)
2. **Before/after differential against the pre-fix commit** (`f2b497f7` vs HEAD) — to separate *"P15 broke
   it"* from *"P15 did not close it"*. It is the latter, and saying so correctly is the finding's honesty.
3. **Shipped-corpus grounding** — re-running the abstract result against `gates/L1.3/fixtures/grounding-corpus`
   verbatim rather than against sentences I wrote.
4. **Annotation-vs-property probe** — the product comment's *"a claim taking one such [coordinate] clause
   [is] ADMITTED"* is **false** for lexically-disjoint clauses (3 rows flipped from ADMITTED at `f2b497f7` to
   refused at HEAD). Recorded here, **not filed**: it is over-refusal (the safe side), no accepted control
   reds (`G-FRC-e2` survives because it shares the token `valve`), and it belongs in `G-FRC-r`'s ceiling as
   part of §1's fix rather than as a second row.
5. **Runner census + live sampling of the mutation runner** (§2) — grep census of every marker site, then a
   1 Hz sample of a real `--apply-all` to test the census by observation.
6. **Defect-state reproduction of my own pass-154 finding** — and an accidental live reproduction of
   `24RUN-P11`, which served as a positive control for the detector's history half.
7. **Mutant-rot measurement across the delta** (`--verify-applies` at r126's acceptance sha vs HEAD).
8. **Tripwire re-execution 5/5** + §4b intent self-check + contamination control (re-run serially after
   killing my own orphan processes rather than reporting the first red).

**NOT RUN — the honest gap.** No LIVE model draw exhibiting §1 end to end (my evidence is the exported veto
plus a source-verified two-site call census; a live draw would raise it above MED). No `/v1/ask` or
`/v1/report` HTTP measurement this pass — my one attempt at `G-VCV` failed on leaked `scd` processes, which I
diagnosed as environmental rather than chase. **No corpus-plant / injection probe against the veto — this is
the FIFTH consecutive pass with that surface un-probed** (151, 152, 153, 154, 155) and it is now the largest
standing hole in my own coverage, not the code's. No ingestion/provisioning probe. No sandbox escape beyond
T2. No full `./gates/...` sweep (started, then killed as too expensive and tree-mutating — which is how §0's
`24RUN-P11` reproduction happened).

**STANDING RESIDUAL FOR THE NEXT PASS.** 151 said *ask the coverage question of every "the ONE place this
lives"*; 152 rotated it to *for every equality against a constant, ask what it does NOT match*; **155 rotates
it again: for every rule that reads a POSITION in a string — a first comma, a prefix, a leading segment, a
suffix — ask what the same material does when it stands somewhere else.** `splitSentences`' `.`/`!`/`?`
boundary, `contentTokens`' leading-capital entity rule, and `negationParity` are all position-sensitive reads
that no arm varies position against. And the injection surface is owed, loudly, five passes running.
