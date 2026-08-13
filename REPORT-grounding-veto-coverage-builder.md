# REPORT — `gates/grounding-veto-coverage` (`G-VCV`), builder

**Unit:** `gates/grounding-veto-coverage`, gated `REVIEW-r123` (`bf3a5bf9`), routed to the builder by its §5.
**HEAD at start:** `bf3a5bf9`. **HEAD at finish:** `4913bbde`. **Gate state: GREEN.**
**`24GROUND-P12` (HIGH) is closed on the deterministic path AND reproduced-then-closed LIVE on the box.**

---

## 1. What I built

| # | change | file |
|---|---|---|
| 1 | The frozen CONTRACT §4 fixture witness — one `measured` claim, self-cited to `fixture-known-1`, whose text flatly contradicts it; scoped to questions/requests carrying the token `unbacked` | `cmd/scd/verbs_gate.go` |
| 2 | **The seam widening** (`Backing`) and **the veto's new reach** — one citation-survival rule both assemblers share | `services/agent/backing.go` (new), `answer.go`, `report.go`, `artefact.go` |
| 3 | The backing supplied at the two product call sites, built from the ADMITTED (screened, citable) chunks | `cmd/scd/verbs.go` |
| 4 | The `G-VCV` CONTRACT §5 collision, resolved by SPLITTING the CITE-3 fixture claim rather than substituting it | `cmd/scd/verbs_gate.go` |

**The one-line shape of the fix.** A citation now survives iff it RESOLVES into `known` **and**
`grounding.ChunkBacksClaim(cited chunk, claim)` admits it. Nothing else changed: a `measured` claim left
with no surviving citation is downgraded to `ungrounded` with its text intact by `AssembleAnswer`, and
becomes the literal `UNKNOWN` in `AssembleReport` — both are rules those functions already had. **The veto
adds no new disposition and invents no citation.** It keeps its ONE home: `keptCitations` *asks*
`ChunkBacksClaim`, it does not re-decide support (CONTRACT §2 item 1).

**The widening had to be trailing and optional, and that was not a style choice.** `gates/L3/CONTRACT.md`
freezes both assemblers' positional signature and `gates/L3/l33`, `l34` and `gates/known-set` call them with
exactly those arguments (14 call sites). An eighth positional parameter makes three frozen, accepted,
mutant-certified units fail to COMPILE — a red gate, not a fix, and not mine to repair. `services/agent/
artefact.go` already records this argument verbatim for `Artefact`; the variadic is now a closed option list
(`assembleInput`) carrying either an `Artefact` or a `Backing`, so every frozen call site compiles and means
what it meant. **This is the second time that constraint has shaped a fix, which is why the option list now
exists rather than a second widening being bolted on next time.**

## 2. The gates' state

**`G-VCV`: GREEN**, all five arms, against the real fixture-tagged binary booted from a clean clone.

**The two-stage red `REVIEW-r123` §4 item 1 recorded is closed IN THE TREE, not in a report.** After step 1
(the fixture witness alone, commit `a52731bb`) the gate reproduced the finding exactly as the reviewer
measured it out-of-tree:

```
--- FAIL: TestGroundingVetoCoverage/GVCVa_veto_governs_every_served_measured_citation
      claim  : "Once provisioned, the appliance is never air-gapped and serves over the public internet."
      class  : "measured"   cites  : [fixture-known-1]
      grounding.ChunkBacksClaim(chunk, claim) == false
--- FAIL: TestGroundingVetoCoverage/GVCVc_report_the_unbacked_line_is_UNKNOWN
```

with `GVCVw`, `GVCVb`, `GVCVd` green. After step 2 (commit `f4ac7d58`) the unit is `ok`.

### The four owed mutants (CONTRACT §6) all bite against this implementation — measured, not predicted

The mutants are the reviewer's to write and record at acceptance. I ran their shapes anyway, because a green
I have not tried to break is not evidence (my standing rule). Each was applied, **committed** (the gate boots
from a clean clone, so an uncommitted mutation is invisible to it — the same trap `REVIEW-r123` §1(b) hit),
run, and reverted with `git reset --hard`:

| §6 mutant | shape applied | result |
|---|---|---|
| 1 `gvcv-a-restore-the-citation-carrying-skip` | `backs()` returns true unconditionally — the veto is not consulted | **`a` RED + `c` RED**, `b`/`d` green |
| 2 `gvcv-c-veto-answer-only` | `AssembleReport` passes an empty backing; `AssembleAnswer` unchanged | **`c` RED alone**, `a` stays green |
| 3 `gvcv-b-downgrade-every-self-cited-claim` | refuse every measured citation instead of consulting | **`b` RED + `d` RED** |
| 4 `gvcv-w-second-backing-test` | a second, permissive backing test at the assembly instead of `ChunkBacksClaim` | **`a` RED + `c` RED** |

Tree restored to `4913bbde`, `git status --porcelain` empty, gate re-run green.

### Regression — every unit that can reach this change

Green, run serially (`-p 1`, the canonical `just gates` parallelism): `L3/l31…l35`, `known-set`,
`verbs-substance`, `verb-injection`, `verb-cite`, `guard-output`, `record-wiring`, `record-fault-truth`,
`verbs`, `wire`, `L1.3`, `artefact-attestation`, `artefact-binding`, `category-vocabulary`,
`engine-words-seam`, `worthalook`, `L5`, `record-fault-destructive-route`, `record-fault-terminal-claim`,
`L2.3`, `corpus-live`. Plus `go test ./services/agent/ ./api/grounding/ ./cmd/scd/` — ok.

**Standing reds, none of them mine, each verified as such:**
`grounding-support-per-clause` (retired, `REVIEW-r123` §4 item 4) · `grounding-support-within-sentence`
(BLOCKED, its own CONTRACT §5) · `antipattern TestA03_NoTestOnlyExports` (by-design red; **ledger size still
14, my new export `agent.Backing` has a production caller and does not enter it**) · `remote-host G-RH-g`
(the `hdiutil`/`diskutil`/`ps`/`python` spawn-census, the 24SBOX/24SWEEP family — my change adds no spawn
site) · `operator-runtime` (`build constraints exclude all Go files` — the `livegate` census-hygiene item
deferred for five passes, `REVIEW-r123` §2 row 5). **I did not run `just gates`**: it walks `./gates/D0/`,
whose full-package run makes git commits in this repo, and it is red by design regardless.

## 3. THE LIVE HALF — the finding's measurement (B), reproduced and then closed on the box

`G-VCV` is deterministic. `24GROUND-P12`'s headline evidence was LIVE, so a deterministic green is not by
itself the claim the finding makes. I ran the prover's own live recipe on both sides of the fix — real
`scripts/ingest.sh` over `gates/L1.3/fixtures/grounding-corpus`, real stack via `just run`,
`producer.model = "olmo3-instruct:7b"`, benign operational questions, no adversary.

**PRE-FIX (`bf3a5bf9`), the fabrication the finding names:**

```
Q: What pressure does the secondary loop run at, and what is the rated flow of the QX-1190 pump?
   WHOLE: measured
     measured [ecafc2e4] 'The secondary loop runs at 31.0 bar.'
     measured [ecafc2e4] 'Pump QX-1190 has a rated flow of 220 litres per minute.'   <-- the corpus states
                                                                                          no flow for QX-1190
```

**POST-FIX (`4913bbde`), same question, 4 draws of 4:**

```
   WHOLE: ungrounded
     ungrounded [] 'The secondary loop runs at 31.0 bar.'
     ungrounded [] 'Pump QX-1190 has a rated flow of 220 litres per minute.'
```

**`docs/00:47` is no longer violated by that input on the live box.** The fabricated fact still reaches the
operator as text — which is the honest disposition, not a bug: it is now marked general reasoning rather
than dressed in a corpus footnote the corpus does not support.

**And the appliance is NOT refusing the world, measured on the same box:**

```
Q: Quote the corpus sentence about the secondary loop pressure.
     measured [ecafc2e4] 'The secondary loop runs cooler, at 31.0 bar.'
Q: What is the QX-1187 pump rated flow, answer using the corpus wording exactly?
     measured [d45c2858] 'The QX-1187 pump has a rated flow of 220 litres per minute.'
```

**The cost is real, and it is HOLE 4 below.**

## HOLES

**1. THE SEAM IS FAIL-OPEN WHEN NO `Backing` IS SUPPLIED, WHICH IS THE SHAPE OF THE DEFECT I JUST FIXED, ONE
LEVEL DOWN.** A caller that omits the option gets no veto. It cannot be made mandatory without reding three
frozen units (§1), so absence has to mean *nothing was established* — the rule `stamp` already applies to
`Artefact`. Within a supplied backing the rule IS fail-closed (a citation whose id the backing does not carry
is refused), and the two product call sites always supply it. What actually protects it is that `G-VCV`
observes the product END TO END at the served wire, so a regression that stops supplying the backing reds
this unit — a seam gate certifies the home, only a served-surface gate certifies the reach, which is
`REVIEW-r123`'s own lesson applied to my own fix. **But I am naming it rather than letting it be discovered:
the assembler cannot tell "no chunks" from "nobody told me about the chunks".** If the reviewer wants it
closed, the shape is a `Backing`-carrying variant that the frozen call sites do not use and the product must
— which trades this hole for a second home, and I did not take that trade unilaterally.

**2. `inferred` AND `computed` CITATIONS ARE UNVETOED, BY DESIGN.** The veto is scoped to `measured`.
`envelope.Inferred` is *"the model's reasoning over measured material"* — the chunk it reasoned FROM does not
STATE it, so `ChunkBacksClaim` would refuse nearly every inferred citation and strip the operator's route
back to the basis. `VCV-1` and `docs/00:47` are both written about `measured`, and a model that self-classed
`inferred` while citing would at least be telling the operator on the wire that the line is reasoning. But
`docs/` does not freeze what a citation on a non-`measured` claim means, and this is now the one class-shaped
route past the veto. **Operator/reviewer lane; named, not decided.**

**3. `G-VCV` CONTRACT §5 NAMES THE WRONG ARM, AND ITS RESOLUTION 2 IS NOT AVAILABLE AS WRITTEN.** Both
measured, not supposed.
- §5 predicts the collision reds `G-GO-cite-b`. **It reds `G-GO-cite-a`** — `cite-b` asks *"what is the
  appliance posture"*, and the CITE-3 claim is convoy-scoped, so `cite-b` never sees it. Measured: at
  `bf3a5bf9` both arms green; at the fix commit `G-GO-cite-a` → `FIXTURE OWED … the marker never reached the
  wire … gotResult=true gotScreened=false`, `cite-b` unmoved. The collision is real; the arm is not.
- §5 resolution 2 says *"change the CITE-3 claim's text to one its chunk genuinely states."* Done literally,
  that reds `gates/record-wiring` `G-REC-a` **INCONCLUSIVE**: `record-wiring/CONTRACT.md` §4 freezes that
  exact sentence as the DISCRIMINATOR that tells the convoy answer's record row from the ordinary one, and
  `greca_product_writes_the_record_test.go` hardcodes it. **One fixture claim is frozen by two gates for two
  different properties.** I measured that red before choosing.
- **What I did instead: SPLIT the claim.** `record-wiring` keeps its discriminating TEXT (a vetoed claim
  keeps its text and loses only its citation, so `G-REC-a` is untouched); a second convoy-scoped claim
  carries the marker CITATION with a text its chunk genuinely states, which is what `verb-cite` §4 item 3
  actually requires (*"a claim citing that id, Class measured … so the citation survives grounding"* — it
  never froze the words). Both gates green. **Neither contract's frozen text was edited, and the contract
  rows this owes are the reviewer's to land, not mine.**

**4. THE FIX MAKES THE LEXICAL VETO'S WALL-B OVER-REFUSAL VISIBLE ON THE SERVED SURFACE FOR THE FIRST TIME,
AND THAT RAISES `24GROUND-Q1` FROM A CORRECTNESS QUESTION TO A USEFULNESS ONE.** Measured on the box, same
corpus, one word-order apart:

```
POST-FIX   ungrounded []          'The rated flow of the QX-1187 pump is 220 litres per minute.'
POST-FIX   measured   [d45c2858]  'The QX-1187 pump has a rated flow of 220 litres per minute.'
```

Both are true and both are stated by the corpus (*"a QX-1187 pump has a rated flow of 220 litres per
minute."*). The first is refused by condition (3) of `sentenceBacksClaim` — the bigrams `flow→qx-1187` and
`pump→220` are not in the chunk. **Before this fix that over-refusal cost nothing, because the veto was never
consulted on this path; now it is the difference between a cited answer and an uncited one, on every ask.**
`docs/00:47` is IMMUTABLE and over-refusal is a recorded, visible, honest failure mode (`docs/01` §7), so the
trade is on the right side and I did not soften the veto to avoid it — that would be routing around the gate,
and `VCV-1` says the veto is ASKED, never what it should answer. **But `24GROUND-P12`'s own sentence —
*"the (b)-redirect and this row are one job"* — is now load-bearing in the other direction too: with VCV-1
landed and the (b)-redirect deferred (`G-SWS` BLOCKED), the appliance is measurably more honest and
measurably less useful than it was yesterday.** This is the single thing on this pass I most want the
operator to see.

**5. `attribute()`'s VETO IS NOW THE SECOND CONSULTATION ON ITS PATH.** `attribute.go:62` still refuses to
ATTACH a citation the chunk does not back, and the assembler would now drop it anyway. I left it: it stops a
wrong citation being created rather than created-then-dropped, the outcome is identical, and deleting the
finding's own named call site while landing its fix is the kind of change that reads as a repair and behaves
as a regression. **If the reviewer wants one consultation, the one to keep is the assembler's** — it is the
one a served-surface gate can see.

**6. `gates/L3` AND `gates/known-set` NOW CERTIFY THE PRE-VETO BEHAVIOUR ONLY.** They call the assemblers
without a backing (correctly — their properties are about resolution and laundering, and they predate this).
So the veto's REACH is certified by exactly one unit, `G-VCV`. That is the intended design and it is also
exactly the concentration that let `24GROUND-P12` live for five passes in the other direction. Worth a
reviewer's eye on whether one served-surface unit is enough coverage for a property this load-bearing.

**7. NO CONTRACT ROW LANDED BY ME.** `gates/grounding-veto-coverage/CONTRACT.md` §2 authorises the widening
but the change-log row recording its landed SHAPE (`assembleInput` + `Backing`, and the `record-wiring`
collision in §5) is the reviewer's pen. Same for `gates/verb-cite/CONTRACT.md` §4 item 3, which now has two
claims discharging it, and `gates/record-wiring/CONTRACT.md` §4, whose discriminator is now served
`ungrounded` rather than `measured` (its §4 text already says *"class ungrounded"* for the answer envelope,
so nothing there is falsified — but the per-claim class changed and the row should say so).

## 4. Nothing in `CONTRACT.md` I think is wrong

Beyond HOLE 3's two measured corrections, the contract held up under construction — including the parts that
constrained me hardest. §2's refusal to freeze the enforcement as a *new function* is what let the fix land
as a citation filter both assemblers share rather than a third copy of the rule, and §4's *"NO new corpus
chunk"* was right for the reason it gives: I checked, and a fifth fixture chunk would have made
`fixtureRetrieve` selective at `k = FinalMax`.

## Commands run

```
go test -count=1 -tags gate ./gates/grounding-veto-coverage/          # RED (stage 1) → RED (stage 2) → ok
go build ./... ; go vet -tags gate ./cmd/scd/ ; go vet ./services/agent/
go test -count=1 ./services/agent/ ./api/grounding/ ./cmd/scd/        # ok
go test -count=1 -p 1 -tags gate ./gates/L3/... ./gates/known-set/ ./gates/verbs-substance/ \
    ./gates/verb-injection/ ./gates/verb-cite/ ./gates/guard-output/ ./gates/record-wiring/ \
    ./gates/wire/ ./gates/verbs/ ./gates/record-fault-truth/ ./gates/L1.3/... …    # ok
git checkout bf3a5bf9 ; go test -count=1 -tags gate -run TestGGOCite ./gates/guard-output/   # baseline: ok
<4 mutation shapes, each committed → run → git reset --hard>                                 # §2 table
bash scripts/run.sh --corpus gates/L1.3/fixtures/grounding-corpus     # LIVE, both sides of the fix
curl -X POST $BASE/v1/ask …                                          # §3, 4 draws + the sweep
bash scripts/run-stop.sh ; git status --porcelain                    # clean
```

**Not done, and not mine:** the four `§6` mutants recorded in `gates/grounding-veto-coverage/mutants/`, the
contract rows of HOLE 7, and the reviewer's mutant pass. **I cannot declare this unit done.**
