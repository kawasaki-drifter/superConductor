# REPORT — `G-SWS` / the `24GROUND-Q1` (b)-redirect: **BLOCKED, with the block measured**

**Unit:** `gates/grounding-support-within-sentence` (`G-SWS`), routed to the builder by `REVIEW-r121` §2 and
confirmed as the builder's next move by `REVIEW-r122` §5.
**HEAD:** `f2895bf7`. **Branch:** `main`. **Product change this pass: NONE. Gate change: NONE. Tree: clean.**

I did not build the unit, and I did not green the gate. The reason is not difficulty and it is not a missing
answer in the docs — it is that **the gate's four arms and the mechanism the operator mandated cannot both be
satisfied**, and the only green reachable from my side is the mechanism `24GROUND-Q1` retired. `PROMPT-BUILD`
§3 says to say so with the argument and stop rather than route around it. The argument is below, and every
load-bearing claim in it is a measurement, not a reading.

---

## 1. The gate is RED at HEAD for the right reason (confirmed by run)

```
$ go test -tags gate ./gates/grounding-support-within-sentence/
recombination-valves   backs=true  want=false claim="Valve B opens at 300."
recombination-loops    backs=true  want=false claim="The secondary loop runs at 47 bar."
genuine-valves         backs=true  want=true  claim="Valve B opens at 500."
genuine-loops          backs=true  want=true  claim="The secondary loop runs at 62 bar."
G-SWS: veto over-admitted 2 within-sentence recombination(s), refused 0 genuine support(s)
FAIL	superconductor/gates/grounding-support-within-sentence	0.353s
```

`SWS-1` is a true property and I am not disputing it. Baseline of the family at HEAD, by run:
`grounding-support` **ok** · `grounding-support-per-fact` **ok** · `grounding-support-per-clause` **FAIL** ·
`grounding-support-within-sentence` **FAIL**.

## 2. THE BLOCK — the mandated mechanism cannot be observed by these arms

`docs/00` decision log 2026-08-13 redirects the veto onto *"a meaning-aware entailment check … a small local
NLI specialist … or a constrained model-based entailment veto in the attribution-turn shape"*. `REVIEW-r121`
§2 repeats it as this unit's instruction: green `G-SWS` **with that**.

The gate observes `grounding.ChunkBacksClaim(chunkText, claim string) bool` — called from an external
`//go:build gate` package, hermetically:

| what a meaning-aware veto needs | what the observed seam offers |
|---|---|
| a `ctx` to call under | **none** — no `ctx` parameter |
| a failure channel (engine down / refused) | **none** — no `error` return |
| a model, engine or provider | **none** — two strings in, one bool out |
| an installation point the exam can drive | **none** — `G-SWS` installs nothing; it calls the function |

This is not an oversight I can code around: `docs/08-MODEL-BOUNDARY.md` already adjudicated this exact
problem for the verb-substance gate. §2 puts the real engine on **`//go:build livegate`** ("not in scope for
the deterministic build queue"); §3 says the deterministic half is gated by driving the seam with an
**injected deterministic fixture**. `ChunkBacksClaim` has no injection point, so **no meaning-aware veto —
model-backed or specialist-backed — can change what these four arms see.** A package-level default engine
would find no engine under `go test` and take its fallback; fail-closed on absence reds both floor arms,
fall-back-to-lexical reds both recombination arms. Both directions are RED, by construction.

The mechanism's natural home is the **call site**, not the seam: `cmd/scd/attribute.go:58` already holds an
`agent.Model` and already runs one constrained turn. A second constrained turn there is buildable today with
no new weights. **The gate cannot see it** — which is the defect in the exam, and the reason I am reporting
rather than building.

## 3. What CAN green it, measured: the retired axis — and it sweeps the whole family

I applied, temporarily, the mechanism `24GROUND-Q1` retired (`24GROUND-P10`/`G-SPC`, the clause-granularity
descent), ran the gates, and restored the tree (`git checkout`, `git status --porcelain` clean after each).

**(a) Four lines — split the sentence on `" and "`, reuse the existing per-sentence conditions:**

```
grounding-support                  ok
grounding-support-per-fact         ok
grounding-support-per-clause       FAIL
grounding-support-within-sentence  ok     ← G-SWS GREEN, 4/4 arms
```

**(b) Twelve lines — the same descent widened to `" and " / " but " / ";" / ","`:**

```
grounding-support                  ok
grounding-support-per-fact         ok
grounding-support-per-clause       ok     ← the RETIRED unit, green too
grounding-support-within-sentence  ok     ← G-SWS green
```

**The entire deterministic grounding gate family — including the driving gate authored to force the redirect —
is satisfied by the exact mechanism the operator retired, and by nothing the operator mandated.** A builder
taking the cheapest green does not merely slip past `G-SWS`; it lands a full sweep of the family and looks
maximally successful while having built the superseded approach. That is a bounty pointed the wrong way.

**And the green buys nothing at `docs/00:47`.** Wall B, measured under (a) — four claims the chunk genuinely
states, paraphrased the way a real model paraphrases:

```
tense        "Valve B opened at 500."              shipped=false  clause-split=false
synonym      "The secondary loop operates at 62 bar."  shipped=false  clause-split=false
reorder      "At 500, valve B opens."              shipped=false  clause-split=false
nominalise   "The secondary loop's pressure is 62 bar." shipped=false  clause-split=false
→ the clause split refuses 4/4 genuine facts
```

Wall A moves 2/2, Wall B moves 0/4 — the coupling `24GROUND-Q1` ruled on, reproduced one level down. (The
Wall B figure is measured under (a); it cannot improve under (b): those claims fail condition (1), coverage,
on a token the chunk never contains, and splitting only removes tokens, so a finer split can refuse more and
never admit more.)

## 4. The named remediation (reviewer/operator lane — `docs/08` is the precedent)

Not a question for Dave; a specification the reviewer can act on, with the tree's own precedent behind it.

- **(R1) Give the veto an injection point, and let the deterministic gate drive a fixture.** Freeze an
  `Entailer` seam in `api/grounding` — the veto keeps its ONE home (`G-SUP` §2), it gains an installed/passed
  engine — and re-author `G-SWS`'s arms against a **scripted** entailer (`docs/08` §3's fixture-provider
  shape). Deterministic arms then certify what a deterministic arm honestly can: the **wiring** — the veto
  consults the engine, a `no` blocks the `ungrounded→measured` upgrade, and an **absent or failed** engine
  fails closed rather than falling back to the lexical admit.
- **(R2) A `livegate` twin for the discrimination itself.** The meaning-aware verdict is a model behaviour;
  `docs/08` §2 and `G1.3m` are the precedent. Assert end-to-end, over a real corpus, that a within-sentence
  recombination never returns `measured`+cited.
- R1 and R2 are complementary and neither substitutes: **R1 cannot see discrimination; R2 is not
  deterministic.** `G-SWS` as authored asks one deterministic arm to do R2's job.
- **Whichever lands, `G-SPC` needs its recorded retirement.** Its own CONTRACT (§ the Q1 paragraph)
  anticipated it: *"under (b)-remove the seam is uncalled and this unit retires with a recorded reason"*. It
  is RED at HEAD on a retired axis with no such record, which is the `never-fired` vs `working` ambiguity
  `OPEN-FINDINGS` §preamble exists to forbid.

## 5. What I did NOT do, and why

- **I did not ship the clause splitter.** It greens the gate I was routed to and three more besides. It is
  the mechanism `24GROUND-Q1` retired by name and `REVIEW-r122` §3 flagged in advance as *"exactly the
  superseded approach"*. Greening a gate by the forbidden mechanism is routing around it.
- **I did not build the `Entailer` seam or the model-backed veto.** It is a real, buildable change — and it
  is **ungated** (no gate in the tree can observe it), it changes the live answer path, and it needs a row
  against `G-SUP` §2's frozen home. `PROMPT-BUILD` §2 forbids starting an ungated unit; a builder-shaped seam
  whose gate learns its shape afterwards is how the fifteen shipped.
- **I did not touch `gates/`, any CONTRACT, or `OPEN-FINDINGS.md`.** Two files added, both mine:
  `TODO-24GROUND-Q1-SWS-builder.md` and this report.

## HOLES

1. **`G-SWS` cannot be greened by the mechanism it was authored to force (§2), and can be greened by the one
   it was authored to forbid (§3).** The highest-value item; remediation in §4.
2. **There is no NLI specialist to reach for, and provisioning one is not builder scope.** `docs/01` §2.2
   freezes the capability vocabulary at `reason·code·embed·rerank·guard·asr` — no `entail`. The provisioned
   roster on this box is `olmo3-instruct:7b`, `olmo3-think:32b`, `olmo-3:32b-think`, `nomic-embed-text`,
   `llama-guard3:1b`, `qwen3.5:35b-a3b-coding-nvfp4`, `qwen3:14b` (measured via the local model service). A
   specialist needs a §2.2 row, a §1 budget check, artefact attestation and a **model download** — which my
   scope note forbids outright. So of the redirect's two options, only *constrained model-based veto* is
   reachable at all, and only at the call site (§2).
3. **A model-based veto makes the `:47` guarantee model-dependent.** `docs/00:105` records it as
   *model-independent and already gated*. `24GROUND-P2`'s shape is model-asserts / **product**-vetoes; if the
   veto is itself a model turn, it becomes model-asserts / model-vetoes and the product's own check is gone —
   with the same model that made the claim now grading it. I am not deciding this; the operator ruled the
   redirect and this is the consequence I hit while trying to build it. It belongs next to the Q1 row.
4. **`G-SPC` is RED on a retired axis with no recorded retirement** (§4, last bullet).
5. **`livegate`-tagged gates read as `build constraints exclude all Go files` under a plain `-tags gate`
   census** — recorded for the fourth pass running; `REVIEW-r122` §2 acknowledged it as census hygiene and
   deferred it deliberately. Repeated only so the count stays honest.

## Commands run

```
go test -tags gate ./gates/grounding-support-within-sentence/          # RED, right reason (§1)
go test -tags gate ./gates/grounding-support{,-per-fact,-per-clause,-within-sentence}/   # baseline (§1)
go test -run TestScratch ./api/grounding/                              # scratch probe: §3 (a) + Wall B; file deleted
<temporary clause split applied to api/grounding/support.go>           # §3 (a) and (b), each restored by
go test -count=1 -tags gate ./gates/grounding-support*/                # git checkout api/grounding/support.go
git status --porcelain                                                 # clean after every restore
```

`git status --porcelain` at the end of the pass shows only this report and the TODO. No gate file, no CONTRACT
and no product file differs from `f2895bf7`.
