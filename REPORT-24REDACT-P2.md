# REPORT-24REDACT-P2 — builder: content block now covers the token channel

**Unit:** `gates/guard-output` — the reviewer's `OPEN · REVIEWER` row 24REDACT-P2, gated gate-first RED
in `REVIEW-24REDACT-P2.md` (HEAD 5d05bbe). Builder fix + a side-regression found and fixed.

## What I built

### 1. 24REDACT-P2 — screen before streaming provisional tokens (the assigned fix)

**The leak (prover pass 13, MEASURED):** `streamAnswer`/`streamReport` streamed the raw generation as
provisional `token` SSE events **before** `screenAndMaybeBlock`. A content block withheld the terminal
`result` envelope, but the answer of record had already crossed the wire on the token channel. The
`screened` note was a green-lie for content the operator already received. `G-GO-wire-b` never saw it —
it inspects event **names**, never `token` **payloads**.

**The fix (`cmd/scd/verbs.go`, commit `410a3f8`):** the finding's first sanctioned form,
*screen-before-stream*. In both `streamAnswer` and `streamReport`: assemble the answer of record →
`screenAndMaybeBlock` → **stream provisional tokens only when not blocked** → terminal `result`. A block
now emits `screened` and nothing else; no token carries the withheld content. The served path is
unchanged in effect (tokens still stream, after a passing screen), so the live-typing UX holds.

- `G-GO-wire-f` (ask block, no token leaks the withheld answer): **RED → GREEN**
- `G-GO-wire-g` (served control, tokens DO carry the content): **GREEN → GREEN**
- `G-GO-wire-h` (report block, no token leaks the withheld report): **RED → GREEN**

**Proven non-vacuous:** `bootScdVerbs` builds from the working tree. With the fix stashed, `-f`/`-h` go
RED and reproduce the exact leak (`token[0] = {"text":"Once provisioned, … air-gapped and serves only
over loopback."}`); `-g` stays GREEN. With the fix, all three GREEN. So the fix — not a fixture quirk —
closes the leak.

### 2. SIDE-FINDING (fixed): `gates/verbs-substance` was silently RED at HEAD

While confirming my change broke no sibling gate, I found `gates/verbs-substance` **RED at HEAD 5d05bbe**,
independent of my work (it boots a clean clone of committed HEAD; it failed identically before I touched
anything, and its boot never sees my working-tree change).

**Root cause — a builder regression in `scripts/run.sh`, not a wrong gate.** `43cc749` (the substance-gate
commit) added a build seam to run.sh that honored `${SCD_BUILD_TAGS}` (`go build -tags "$SCD_BUILD_TAGS"`),
so `just run` SCD_BUILD_TAGS=gate compiled the `//go:build gate` fixture engine — that is what greened the
gate. `867a6ea` ("one-command appliance launch — *the empty run.sh that just run already pointed at*")
**rewrote run.sh from scratch, believing it empty, and dropped the threading.** From then on, the gate's
`just run` built the **production** binary; on an Ollama-live box (this one) it provisioned a real
`olmo3-instruct:7b` loadout and served LIVE over an empty corpus, so the terminal envelope carried
`claims:[]` and G-VSUB-a (ungrounded downgrade) + G-VSUB-b (grounded survives) both RED.

The gate is **correct** — it caught a real regression, and its own comment predicted it verbatim
("run.sh must thread ${SCD_BUILD_TAGS}… Until it does, this is correctly RED"). The remediation is
builder-owned product code, so I fixed it (commit on `scripts/run.sh`): restore the conditional `-tags`
threading. Under `-tags gate`, `wireVerbs` (`verbs_gate.go`) wires the fixture engine and ignores the
provisioned `SC_LOADOUT`; no tag ⇒ production build unchanged (the NATSEC invariant: no fixture path in a
shipped binary). **Verified on box:** `/v1/ask` now serves `producer.model=fixture-reason` with one
`measured` + three `ungrounded` claims; `gates/verbs-substance` **GREEN** from a clean clone.

## Gate state (measured)

```
# 24REDACT-P2 fix (working-tree build via bootScdVerbs)
$ go vet -tags gate ./gates/guard-output/                                        # clean
$ go test -tags gate -count=1 -run 'TestGGOWireF_|TestGGOWireG_|TestGGOWireH_' ./gates/guard-output/
--- PASS: TestGGOWireF_BlockDoesNotLeakAnswerViaTokens
--- PASS: TestGGOWireG_ServedAnswerStreamsProvisionalTokens
--- PASS: TestGGOWireH_BlockDoesNotLeakReportViaTokens
$ go test -tags gate -count=1 ./gates/guard-output/                              # ok (A/B/C frozen unaffected)

# stash the fix -> the leak reproduces (non-vacuous)
--- FAIL: TestGGOWireF_… token[0] leaked "…air-gapped and serves only over loopback"
--- FAIL: TestGGOWireH_… token[0] leaked the withheld report content
--- PASS: TestGGOWireG_…

# side-finding fix (clean-clone boot)
$ go test -tags gate -count=1 ./gates/verbs-substance/                           # ok
$ go build ./cmd/scd                                                             # prod build OK
$ go test -tags gate -count=1 -run 'TestA01|TestA02|TestA04|TestA05' ./gates/antipattern/   # all PASS
$ just tripwire                                                                  # exit 0, deterministic subset GREEN
```

A03 ledger unchanged: 13 symbols, matching the measured floor. My changes neither added nor discharged
an A03 export.

## Commands run

- `go vet -tags gate ./gates/guard-output/`
- `go test -tags gate -count=1 -run 'TestGGOWire[FGH]_' ./gates/guard-output/` (and full package)
- stash-verify: `git stash push cmd/scd/verbs.go` → re-run → RED → `git stash pop`
- direct boot + curl `/v1/ask` (working tree) and clean-clone `SCD_BUILD_TAGS=gate just run` + curl
- `go test -tags gate -count=1 ./gates/verbs-substance/`
- `go test -tags gate -count=1 -run 'TestA0[1245]' ./gates/antipattern/`
- `just tripwire`

## HOLES

- **Screen-before-stream defeats TRUE incremental live-typing.** To screen you must buffer the full
  generation; you cannot stream token-by-token *and* guarantee no blocked token escapes. The fixture
  returns the full `proposed` synchronously, so there is no observable regression today, but a LIVE
  token-streaming provider would lose incremental display under this fix. The finding sanctions the
  tradeoff ("screen-before-stream, **or** screen provisional chunks at the graduated depth"); I took the
  simpler, unambiguously-safe first form. If the product wants incremental typing back, the second form
  (guard each provisional chunk before emitting it) is the path — more invasive, and it would need
  `G-GO-wire-g` to still see the served sentinel.
- **The guard screens the assembled answer of record (`answerText(ans)`), the tokens carry raw
  `proposed`.** In the block case no tokens stream, so no leak regardless. In the served case the guard
  passed, so streaming raw proposed is fine. But raw `proposed` ≠ answer of record: a hypothetical
  fixture where grounding downgrades unsafe *raw* text into a *safe* assembled answer would still stream
  the unsafe raw token. Out of scope for 24REDACT-P2 (which is the BLOCK leak), but named — it is the
  same "second delivery channel" shape one layer deeper.
- **`REPORT-COMPLETION.md`'s "Track A CONVERGED" rested on a silently-red accepted gate.** The
  verbs-substance regression sat unnoticed across ~6 commits because the frontier-DRY stop-check is a
  `-tags gate` *compile/scoped* sweep, and this gate only reds when actually *booted on an Ollama-live
  box* (elsewhere it dies at run.sh's Ollama preflight, a different failure). A boot-external LIVE gate
  that depends on run.sh has no cheap standing observer. Worth a tripwire/observer, but that is a
  reviewer/prover call, not mine to author.

## GATES.md / CONTRACT.md — anything wrong?

Nothing wrong. The `gates/guard-output` leak gate is exactly the right shape and its comment predicted
the run.sh dependency correctly. The `gates/verbs-substance` gate is likewise correct — it caught a real
regression the moment it was actually booted.

## This is NOT "done"

Per the loop's definition: green + a recorded RED mutant + `/v1/status` `exercised` + the reviewer's
mutant pass. I have green (both) and reproduced RED-without-the-fix, but the mutant pass and status
exercise are the reviewer's. **Next: reviewer acceptance — mutant pass over `G-GO-wire-f/-g/-h`**, and a
regression mutant on run.sh's tag threading (drop `-tags "$SCD_BUILD_TAGS"` → verbs-substance must red).
The leak gates are not wired into `just tripwire` (boot-external, was RED at HEAD); wiring is the
reviewer's acceptance-time decision now that they are green.
