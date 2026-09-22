# REVIEW r199 — reopen `gates/worthalook-resolve` for `R3-1-LIVE` (HIGH), author G-WALR-c

## What this round is

`R3-1-LIVE` (HIGH, operator LIVE read, reopens `R3-1`) and `24COND-GATELIVE-1` (MED) are the two newest
findings on the pinned L5.7 shell set. Per the pin's own ordering ("R3-1 and R3-2 ... first"), this round
worked `R3-1-LIVE` — a HIGH, actionable finding on the pin, ahead of `R3-2` (already built, both layers
OPEN only awaiting the operator's next LIVE dogfood read — nothing further for the reviewer lane there
right now) and ahead of `H-L57-1` (its unblocked sub-steps were already done in prior rounds; the remainder
is operator-blocked on the `D-15` prepared diff).

## Root cause, MEASURED not assumed

The finding's own row describes the mechanism as "the salience-entry id does not join chunkDocIDs" — that
is not what the code does, and I said so in the row rather than silently working around a wrong premise.
Confirmed directly against `cmd/scd/worthalook.go` with a disposable in-package probe (`package main`,
constructed a `envelope.Envelope` with two claims — one `Measured` citing a chunk that resolves, one
`Ungrounded` — derived the whole-envelope class via the real `grounding.Derive`, and called
`resolveWorthALookDocID` directly): the function gates on `e.Class`, the WHOLE-ENVELOPE class, before ever
inspecting an individual claim. `e.Class` is `grounding.Derive(classes...)` (`services/agent/answer.go`) —
the lattice MEET over every claim (`api/grounding/provenance.go`) — so **one downgraded claim anywhere in
a multi-claim answer drags the entire envelope below `measured`**, even when a sibling claim is genuinely
measured with a citation that resolves. Probe output:

```
derived whole-envelope class = "ungrounded" (want ungrounded)
resolveWorthALookDocID = "" (a real, resolvable citation exists on claim[0])
CONFIRMED: doc_id is empty even though claim[0] is Measured with a citation that resolves...
```

The probe file was deleted before this round ended; `git status --short cmd/scd/` confirmed clean before
moving on.

This also explains *why* `G-WALR-a`/`G-WALR-b` measured GREEN against the real stack at their own
authoring time and are still wrong: both fixture questions were chosen at the two EXTREMES of the
claim-class axis (grounds cleanly / does not ground at all), never the realistic middle a live multi-claim
answer actually produces. That is the exact shape `24COND-GATELIVE-1` names (gate exercised only on a
shape that happens to resolve, dead on the shape that doesn't) — but the deeper generalization it should
carry is "an all-or-nothing fixture pair is gate-green over the realistic middle of its own axis," not only
"use a live shape instead of a hand fixture." Recorded as a correction to `24COND-GATELIVE-1`'s own note in
`OPEN-FINDINGS.md` rather than silently narrowing my gate to just re-confirm its stated diagnosis.

## What I did

- **Reopened `gates/worthalook-resolve`** (frozen since `REVIEW-r194`), with the recorded reason above,
  under `docs/03-METHOD.md`'s "changing a frozen gate requires a recorded reason" — same precedent
  `gates/ask-dispatch` set for `24DISP-P1`/`G-DISP-f`.
- **`gates/worthalook-resolve/CONTRACT.md` §2a** — the reopening record, the corrected mechanism, and the
  new property (G-WALR-c): a mixed-class answer's genuinely-measured, resolvable sibling claim must still
  surface a `doc_id`, independent of the envelope's own derived class.
- **`gates/worthalook-resolve/g_walr_c_mixed_class_test.go`** — `//go:build gate` (the fast, deterministic
  scripted-model/fixture-corpus tier `gates/ask-dispatch`/`gates/record-wiring`/`gates/verbs-substance`
  already use — no real Ollama needed, since the property under test is the resolver's own class
  granularity, not grounding quality). Boots a real `SCD_BUILD_TAGS=gate` daemon from a clean clone,
  **seeds one real row directly into the daemon's own `corpus_chunk` table** (same "write the store FILE
  directly, never the product's door" idiom `gates/record-wiring/harness_test.go`'s `forge` already
  established for the `record` table) so the join under test is a genuine round-trip against the real
  store rather than a hand-built response fixture (`24COND-GATELIVE-1`'s own rule, applied literally: no
  fixture stands in for the endpoint). The scripted model's UNCONDITIONAL base claim set already IS the
  mixed shape needed (one clean citation, three that dangle and downgrade) — no topic keyword required.
- **RUN, twice, in the foreground:**
  ```
  CGO_ENABLED=1 go test -tags gate -run TestGWALRc_MixedClassAnswerStillResolvesDocID -v ./gates/worthalook-resolve/...
  ```
  Both runs: **FAILED (RED)** — `/v1/worthalook`'s row for the mixed-class answer carries `class=ungrounded,
  doc_id=""`, reproducing `R3-1-LIVE` deterministically without the operator's own corpus. (One earlier
  attempt failed to boot at all — a cold-Ollama-warmup timeout unrelated to this gate's logic, self-evident
  from the log: `scd never wrote .run/address` before the daemon ever reached the point of answering
  anything. Not counted as a measurement either way; the two RED runs after warmup are.)
- **No mutants yet** — per the CONTRACT's own §3/method rule, mutants are authored at ACCEPTANCE, after the
  builder's fix exists. Recording RED at authoring time is this round's obligation.
- **`OPEN-FINDINGS.md`** — corrected `R3-1-LIVE`'s own mechanism description in place (Status unchanged,
  still OPEN — builder work, not reviewer's to close) and added a short note to `24COND-GATELIVE-1`
  recording that its pattern was applied in practice this round; left its own ratification (whether it
  becomes standing reviewer-prompt text) unresolved — not this round's call alone. Line count unchanged
  (340→340, edits only); `sh scripts/citations.sh --check` re-run after, `violations=0`.
- Integrity checks after the round: `scripts/citations.sh --check` → `violations=0`;
  `scripts/lineage.sh --check` → `violations=0`; `go test -tags gate -run TestG09 ./gates/D0/` → `ok`.

## The builder's own note (existing, from `R3-1`'s original round) — still correct, not re-litigated

The prior builder round's WIRE fix (resolving `doc_id` from a claim's surviving citation against the live
corpus) was the right SHAPE — this round does not undo it or call it wrong. The gap is narrower than a
redo: the resolver asks the right question (does a claim have a citation that resolves) at the wrong
GRANULARITY (of the whole envelope, not of each claim). `keptCitations`/`AssembleAnswer` already compute
and preserve per-claim class faithfully (`grounding.Claim.Class`) — that value is sitting right there in
the same `[]grounding.Claim` `resolveWorthALookDocID` already unmarshals; the fix is checking `c.Class` per
claim inside the loop instead of `e.Class` once at the top. I name the shape because the CONTRACT's own
§0-adjacent discipline elsewhere in this unit permits naming a fix's shape when it is this narrow and this
directly evidenced — I do not write the fix itself.

## Errors, named

- My own first attempt to verify root cause used a live-server round-trip before I had confirmed the
  simpler, cheaper explanation; the disposable pure-function probe was faster and more precise, and I
  should reach for it first next time a defect is inside one small function rather than the wiring around
  it.
- The first `go test` invocation against the real gate failed for an unrelated environmental reason (cold
  Ollama warm-up); I did not immediately assume this indicted my test — I reproduced against an already-
  accepted sibling gate (`gates/ask-dispatch`) first to isolate environment from logic, which is the
  correct order of operations and worth repeating: isolate "is this normal for this tier" before trusting a
  single boot failure as a finding.
