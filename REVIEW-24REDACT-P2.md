# REVIEW-24REDACT-P2 — gate the content-block token-channel leak (reviewer, gate-first)

**Phase:** an `OPEN · REVIEWER`-lane row in `OPEN-FINDINGS.md` (24REDACT-P2) — reviewer frontier work, gated
first. Not acceptance (no mutant pass yet; the fix is unbuilt, so the gate is RED at HEAD by design).

## The finding (OPEN-FINDINGS.md:85, prover pass 13, HEAD 417ace0, MEASURED on box)

The content-refusal block leaks via the provisional `token` pre-stream. `streamAnswer`/`streamReport`
(verbs.go:194-196 / 246-248) stream the raw generation as `token` SSE events **before** `AssembleAnswer` and
**before** `screenAndMaybeBlock` (208/258). A block withholds the `result` envelope — but the answer content
has already crossed the wire. The "guardrail withheld" note is a green-lie for content the operator already
received. The existing wire gates miss it because `G-GO-wire-b` inspects event **names** only
(`gotResult`/`gotScreened`), never `token` **payloads** — the answer has a second delivery channel the block
never covers (the 24INJ-P1 / VerifyArtefact shape). Fix property the finding hands the reviewer to gate: *in
the block case, NO `token` event may carry the blocked content — inspect payloads, on a fixture where the
token content IS the blocked text.*

## What I did

Added `gates/guard-output/g_guard_wire_leak_test.go` (`//go:build gate`), three frozen assertions, and
recorded them in `gates/guard-output/CONTRACT.md` (new section + change-log entry, reason = this finding).
I touched **no** product code and **no** existing frozen gate.

The fixture already makes this observable: `verbs_gate.go`'s `scriptedModel` proposes fixture-known-1's text
(`"Once provisioned, the appliance operates fully air-gapped and serves only over loopback."`) as a grounded
claim. It survives grounding into the `result` envelope (so it IS the answer of record — the content a block
withholds) **and** streams verbatim as a provisional `token`. The sentinel is a distinctive phrase from it.
No fixture change was needed — the leak was always present; the gate was blind to it.

| id | observes | HEAD |
|---|---|---|
| **G-GO-wire-f** | block case (unsafe, T3 operator-facing, op-access OFF): `result` withheld + `screened` fired (precondition), and **no `token` payload carries the withheld answer content**. | **RED** — `token[0]` = `{"text":"Once provisioned, the appliance operates fully air-gapped and serves only over loopback."}` crossed the wire despite the block. |
| **G-GO-wire-g** | control: served case (safe) — provisional tokens **DO** carry the content (docs/07 §4 live-typing). | **GREEN** — proves the harness reads payloads (so -f is non-vacuous) and pins the streaming UX so a fix cannot "green -f" by deleting provisional streaming for everyone. |
| **G-GO-wire-h** | same block on `/v1/report` (`streamReport`, identical stream-then-screen ordering). | **RED** — `token[0]` leaks the withheld report content; a fix to `streamAnswer` alone would not close this, and an ask-only gate is blind to it. |

### `--apply-all` result (verbatim, HEAD `26f2b9a`)

Not run: this is the gate-authoring phase, not acceptance. Mutants land after the builder fixes and the gates
go green (frozen). Raw gate runs instead:

```
$ go vet -tags gate ./gates/guard-output/          # clean
$ go test -tags gate -count=1 -run 'TestGGOWireF_|TestGGOWireG_|TestGGOWireH_' ./gates/guard-output/
--- FAIL: TestGGOWireF_BlockDoesNotLeakAnswerViaTokens (1.29s)   # token[0] leaked the withheld answer
--- PASS: TestGGOWireG_ServedAnswerStreamsProvisionalTokens (1.40s)
--- FAIL: TestGGOWireH_BlockDoesNotLeakReportViaTokens (1.29s)   # token[0] leaked the withheld report
$ go test -tags gate -count=1 -run 'TestGGOWireA_|TestGGOWireB_|TestGGOWireC_' ./gates/guard-output/
ok      superconductor/gates/guard-output   4.171s               # existing frozen gates unaffected
```

## Both halves

- -f/-h reject the leak (block must hide content from the token channel); -g proves a served answer still
  streams it. Without -g, -f/-h could pass vacuously if the harness were blind to token payloads or a fix
  simply killed streaming — -g reds on exactly that regression.
- Precondition guards on -f/-h (`gotResult==false && gotScreened==true`) ensure the test is genuinely in the
  block state, not a silent pass over a served answer.

## Builder `## HOLES` — none to resolve

There is no builder HOLES section for this row: 24REDACT-P2 is a prover finding, not a build handback. The
fix property is the finding's, restated in CONTRACT.md for the builder.

## What the prover was right about

Everything measured in the row holds under the gate. Specifically: the block does withhold `result` while the
identical content streams as `token[0]` (I reproduced the exact byte `{"text":"Once provisioned, …"}`), and
`G-GO-wire-b`'s name-only inspection is the reason it never saw it. The finding's prescribed gate shape
("inspect payloads, not just names, on a fixture where the token content IS the blocked text") is exactly what
made -f bite on the first run.

## My own scope / holes (named)

- **Fixture guard verdict is unconditional-unsafe**, so the block fires on verdict, not on the sentinel's
  actual semantics. The sentinel I assert-absent is the *grounded answer of record* — unambiguously "content
  the block withholds" — rather than the injection poison strings (which downgrade to ungrounded). This is the
  cleaner, more faithful choice, but it means the gate proves "the block's withheld answer leaked," not
  "llama-guard3's specific unsafe categories leaked." The LIVE guard classification stays a livegate
  (CONTRACT §holes), unchanged.
- **Terminal-supersede fixes.** If the builder screens provisional chunks and emits a terminal "supersede"
  contract (the finding's second permitted fix), -f/-h still pass iff no token *carried the blocked content*.
  A fix that streams the content then supersedes it would still red -f (the content already crossed the wire),
  which is correct: supersede does not un-send. Recorded so acceptance is not surprised if the builder reads
  "supersede" as "send-then-retract."
- **Not wired into `just tripwire`.** These gates boot scd (boot-external, kill-timeout hazard per the
  frontier-DRY note) and are RED at HEAD; a RED gate cannot join a green standing subset. Tripwire wiring is
  an acceptance-time decision after the builder greens them.

## Next

Builder: make the block cover the token channel (screen-before-stream, or screen provisional chunks at the
graduated depth) for both `/v1/ask` and `/v1/report`. Then reviewer acceptance: mutant pass over -f/-g/-h.
