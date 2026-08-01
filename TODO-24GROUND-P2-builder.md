# TODO — `24GROUND-P2` (builder)

*Gated by `REVIEW-24RUN-P13-accept.md` §4. Gate: `G1.3m` =
`gates/L1.3/g13m_grounding_is_not_a_single_draw_test.go` (livegate), RED at HEAD by design.
Contract: `gates/L1.3/CONTRACT.md` §"Grounding is a property of the DISTRIBUTION, not of one draw".*

## 0. The finding, as handed to me

`TestG13a` asks one question whose answer is in the ingested corpus
(`coolant-spec.txt`: *"nominal pressure of 47.3 bar"*) and gets `class="ungrounded"` back roughly
half the time. The two controls ahead of it never fire — terminal `kind="answer"`, `producer.model`
the real `olmo3` — so the stack is up, the model is serving and the corpus is ingested.

**The reviewer's first execution of `G1.3m` already produced the discriminator**
(`REVIEW-24RUN-P13-accept.md` §4): 3 ungrounded in 9, **every row MIXED, no row uniform** ⇒ the
variance is **PER-ASK, not per-cycle**. Ingest→index window and provisioning are ruled out BY
MEASUREMENT. What is left is "sampling, or a retrieval threshold on a knife edge" — and that phrase
is the reviewer's shortlist, not a diagnosis. **Mine to diagnose, by measurement.**

## 1. The pipeline, as read (`cmd/scd/verbs.go` `streamAnswer`)

```
bind            router.Serve + provider.For          — deterministic
retrieveKnown   e.retrieve(question, FinalMax)       — store.Retrieve: SQLite FTS5 `ORDER BY bm25` LIMIT
                guard.CorpusChunkForContext(id,text) — grounding.CitableID + guard.Screen (pure regex)
                                                     + guard.Spotlight(...)  ← ***FRESH RANDOM TOKEN PER CALL***
run             agent loop → ollamaModel.Turn        — Temperature: 0, json_schema, Stream: false, NO seed
AssembleAnswer  drop dangling cites; measured&&!cited ⇒ ungrounded; whole class = lattice MEET
```

**Candidate causes, to be MEASURED and not argued:**

| id | hypothesis | how it would produce PER-ASK variance |
|---|---|---|
| **C1** | `guard.Spotlight` mints a **fresh 128-bit CSPRNG fence token per call** (`freshFenceToken`), so the model-facing task text **differs on every ask** | greedy decode of a *different prompt* is a *different draw*. Not sampling — the INPUT is nondeterministic by design |
| **C2** | engine nondeterminism at `temperature: 0` (no `seed`, KV-cache/batch effects in llama.cpp) | same prompt, different tokens |
| **C3** | the kept-set from `store.Retrieve` varies per ask | different corpus context ⇒ different answer. Expected deterministic (`ORDER BY bm25 LIMIT`); MUST be measured, not assumed |
| **C4** | the model genuinely proposes `ungrounded` / uncited-`measured` for this question at some rate, independent of C1–C3 | the proposal is the thing that varies |

**C1 is the lead** and it is the one that is nondeterministic *by construction* rather than by
accident. **Its unpredictability is load-bearing security (`24INJ-P2`) — a FIXED token is NOT an
available fix and must never be proposed.** Whatever the fix is, it may not trade the fence's
unforgeability for determinism.

## 2. Order of work

1. **[P0] Instrument and MEASURE.** A throwaway probe (mine, does not count as a gate) that drives
   the real Ollama endpoint with the exact task text the product builds, N times, in these arms:
   - **(a)** fresh fence token per call — today's product behaviour
   - **(b)** one fixed fence token reused across calls — isolates C1
   - **(c)** identical bytes, repeated — isolates C2 (engine nondeterminism with the prompt held)
   Record for each call: the raw model JSON, the proposed class, and the citations. **The matrix,
   not a summary** — which draws failed is the actionable datum.
2. **[P0] Measure C3 directly**: call `store.Retrieve` with the fixture question N times against one
   ingested store and diff the kept-set (ids AND order).
3. **[P1] Diagnose from the measurement**, then fix at the ONE site the measurement names.
   `docs/00` §2 and the frozen per-observation assertion bound the fix: grounding must hold on
   EVERY draw; a rate is not an answer, and neither is a retry that hides a coin flip.
4. **[P1] Prove the fix bites**: before/after on the same probe, then `G1.3m` itself.
5. **[P2] Own tests** wherever they help (they do not count).
6. **[P2] `REPORT-24GROUND-P2-builder.md`** + `## HOLES`.

## 3. Constraints I am holding

- **The per-observation assertion is frozen and must NOT be relaxed** (contract, in as many words).
  Nothing I build may turn "grounded every time" into "grounded often".
- **`gates/` is not mine** — not the test, not `CONTRACT.md`, not a change-log row. A contract
  correction goes in the report with the argument.
- **The fence token's unpredictability is load-bearing** (`24INJ-P2`, prover pass 10). A fix that
  fixes the token defeats a landed security property to green a gate. Refuse it.
- **The gate must not be passable by making grounding worse** — a `measured` claim with no citation
  is a hard failure in `G1.3m` by construction.
- `just gates` is `-tags gate` and **cannot run `G1.3m`**. The command is
  `go test -tags 'gate livegate' -count=1 -p 1 -run TestG13m_GroundingIsNotASingleDraw -v ./gates/L1.3/`
  (~38s per execution as the reviewer measured).
- **Runner hazard**: the runner reverts dirty tracked files; edit tracked files only when quiescent.
  **`git add -A` has swept untracked `drive-unmanned-*.log` into commits twice — add paths explicitly.**

## 4. Mutant owed at acceptance (the reviewer's, recorded here so my fix is shaped for it)

One mutant on **my fix**, perturbed so a **MINORITY** of observations regress. A mutant that breaks
grounding OUTRIGHT does **not** discharge it — that reds `G1.3a` too and certifies nothing new. So
**the fix must have a named, perturbable thing it relies on to hold ACROSS DRAWS**, and I should say
in the report exactly what that thing is and where the mutant should be aimed.

## HOLES

*(appended as they are found)*

- **`H-b38-1`** — OPEN: the contract's shortlist ("sampling, or a retrieval threshold on a knife
  edge") does not name the fresh-per-call Spotlight token, which is a third, structural source of
  per-ask input variance that neither phrase covers. Recorded before measurement so it is on the
  record as a prediction, not a post-hoc claim.
