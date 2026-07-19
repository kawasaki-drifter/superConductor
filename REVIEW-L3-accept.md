# REVIEW-L3-accept — the mutant pass for the Agent skeleton (L3.1 + L3.2)

**Phase B→acceptance.** Round 7 (`d791523`) wrote the ten mutants for `l31`/`l32` but committed **no
acceptance REVIEW and no verbatim `--apply-all` result** — so the pass was unverified. It was also *wrong*:
`sh scripts/mutants.sh --apply-all gates/L3/l32` **FAILED** on my own `g-l32b`. The protocol is explicit —
*"Then run it. Your word is not the pass."* I ran it. It caught the reviewer.

## My own error, named — a self-check fooled by a comment (`docs/04` #5), inside the mutant that guards against exactly that

`g-l32b-drop-nil-handler-check.sh` deletes the `if h == nil { … }` guard in `agent.NewTool` — a real,
shippable regression (`NewTool` would then accept a nil handler and mint a name pointing at nothing,
`docs/04` #3). The perl deletion **applied correctly**. But the mutant's self-check grepped for the string
`'pointing at nothing'` to confirm the guard was gone — and that phrase lives in **two** places in
`registry.go`: the guard's error string (line 43, deleted) **and the `NewTool` doc comment (line 36, not
touched by the mutation)**. So the self-check saw the surviving comment, declared *"the guard is still
present — mutation did not apply,"* and exited non-zero. The runner honoured that and reported FAILED TO
APPLY. **A working mutation, reported as broken, because its witness was a comment substring, not code** —
the precise failure `docs/04` #5 and this prompt's own history name (mutant #5, "self-check fooled by a
comment").

**Fix (recorded reason, `docs/03` §5):** the witness now greps the guard's *executable* head `if h == nil`,
which is unique to line 41 (`Register` uses `t.handler == nil`, different text) and is genuinely absent after
the mutation — a comment-proof witness. I verified against CODE before and after: pre-mutation `grep -c
'if h == nil'` = 1; post-mutation = 0; and the gate `TestGL32b_NilHandlerRefusedAtConstruction` goes red on
the mutated source and green on the restored source. The mutation was never the problem; only its
self-check was.

No other mutant was touched. Nothing under `services/agent/` was changed — the reviewer writes no product code.

## The gate run + mutant pass (verbatim)

`go test -tags gate ./gates/L3/...` (baseline, both green):
```
ok  	superconductor/gates/L3/l31
ok  	superconductor/gates/L3/l32
```

`sh scripts/mutants.sh --apply-all gates/L3/l31`:
```
  g-l31a-feed-args-not-result.sh: RED  (gate TestGL31a_ToolCallDispatchedAndResultFedBack caught it)
  g-l31b-unbounded-loop.sh: RED  (gate TestGL31b_LoopIsBounded caught it)
  g-l31c-drop-maxsteps-guard.sh: RED  (gate TestGL31c_DependenciesRequired caught it)
  g-l31d-fabricate-answer.sh: RED  (gate TestGL31d_AnswerComesFromModel caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

`sh scripts/mutants.sh --apply-all gates/L3/l32` (after the g-l32b fix):
```
  g-l32a-handler-optional.sh: RED  (gate TestGL32a_NameOnlyToolDoesNotCompile caught it)
  g-l32b-drop-nil-handler-check.sh: RED  (gate TestGL32b_NilHandlerRefusedAtConstruction caught it)
  g-l32c-drop-register-zerovalue-check.sh: RED  (gate TestGL32c_ZeroValueCannotRegister caught it)
  g-l32d-names-inject-phantom.sh: RED  (gate TestGL32d_NamesDeriveFromMapAndAreInvokable caught it)
  g-l32e-invoke-unknown-succeeds.sh: RED  (gate TestGL32e_UnregisteredNameRefused caught it)
  g-l32f-drop-duplicate-check.sh: RED  (gate TestGL32f_DuplicateRefused caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

`git diff --stat services/agent/` after the run: empty (source restored). Gates green again.

**10/10 mutants RED, mechanically. L3.1 (thin loop) + L3.2 (tool registry) are DONE.**

Each mutant deletes the thing its gate guards, not something adjacent, and each is a real bug someone could
ship: feed the call args instead of the tool result (l31a), unbounded loop (l31b), drop the maxSteps guard
(l31c), fabricate the answer instead of returning the model's (l31d); make the handler optional (l32a), drop
the nil-handler guard at construction (l32b) and at Register (l32c), inject a phantom name / drop a real one
from `Names()` (l32d), let an unknown name Invoke to success (l32e), silently rebind a duplicate (l32f).
Several are `docs/04` defects reproduced (#1, #3, #11, #12).

## The builder's `## HOLES` (`REPORT-L3.md`), each resolved

- **H1 — `exercised` unobservable and A03 stays RED, both pre-consumer, both by design.** *Accepted,
  deferred forward to L3.3/L3.4 acceptance.* This is the identical posture SPINE S.1–S.6 were accepted in
  (`REVIEW-SPINE-accept-s6.md`, and REVIEW-L3.md's A03 checklist): the mechanism precedes its consumer. The
  builder **refused to fabricate a `cmd/agent` binary or a `core/capability` registration** to green A03 /
  light `exercised` now — that stub is exactly what the protocol forbids, and refusing it was correct.
  `l31`/`l32` green + this mutant pass is this round's exam; A03-green and `exercised` are carried as
  L3.3/L3.4 acceptance obligations (already on record in REVIEW-L3.md's ledger). **Builder was right.**
- **H2 — a malformed `Step` (neither `Final` nor `ToolCall`) → the builder chose `error`, not spin.**
  *Accepted; the builder's reading is the correct one and I affirm it as a CONTRACT clarification.* Returning
  an error keeps the bound honest and holds the frozen property *"the loop never invents a next move"* — the
  only reading consistent with L3.1's whole reason to exist. I am **not** adding a frozen gate for it this
  round: G-L3.1b already guards boundedness (a never-finalizing model errors within `maxSteps`, whether the
  malformed step errors immediately or is counted and hits the cap — both are bounded, neither spins), so no
  protocol hole is left uncovered. When L3.3 settles the transcript/`Step` types, a future reviewer may pin
  the immediate-error disposition against the landed types; the decision is on record here so it will not be
  a surprise.
- **H3 — an empty-string answer is unrepresentable (`Final != ""` is the stop condition).** *Accepted — and
  this is the reviewer's design, not the builder's; the builder implemented to it and flagged the sharp edge
  honestly.* Harmless now (real answers and the L3.3 `Ungrounded` fallback marker are non-empty). Recorded
  migration path, owned by me: **if L3.3 ever needs an empty final, the stop signal moves off "`Final`
  non-empty" onto an explicit `done` flag** — a CONTRACT change with a recorded reason, not a silent one. Not
  a defect; a decision on the record.
- **H4 — the transcript carries the tool *result* but not the call *args*.** *Accepted, deferred to the
  Operational round (L1.1/L1.3, LIVE).* The `l31` gate is correctly Logic-only (`docs/04` #2) and does not
  constrain args serialization; message-formatting for a real router-backed `Model` belongs with the real
  adapter, not the skeleton's logic gate. The transcript shape is provisional at exactly this seam, and the
  Operational round is on notice. **Builder was right** to keep this out of the skeleton.

## Anything the builder was right about

- **H1's refusal to fabricate a binary/capability registration**, and **H4's refusal to bake real
  message-formatting into a Logic gate** — both are the load-bearing "keep the stub honest, hand the gap
  back" move the protocol depends on. Honoured.
- On my gates: the builder reported *"nothing wrong in GATES.md / CONTRACT.md."* No catch from the builder
  this round — but the mechanical pass caught **my** broken mutant self-check, which is the same channel
  working from the other side. The exam caught the examiner; that is the property, and it held.

## State after this pass

- **DONE:** D0 · L2.1 · L2.2 · **L3.1 · L3.2** (10/10 mutants red). L1.1 gated, unbuilt. SPINE S.1–S.6 done.
- **Next reviewer iteration (Phase C):** gate **L3.3 (ANSWER)** — now unblocked, because the CONTRACT's
  recorded plan was to gate it against the loop's *landed* transcript/`Step` types, and those types now
  exist. Carry H2 (malformed-`Step` pin) and H3 (empty-final `done`-flag migration) into that round as
  decisions to honour or revise, and A03/`exercised` as L3.3/L3.4 acceptance obligations.
