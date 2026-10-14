# REPORT — builder, `24GUARD-P2` (guard model swap dispatch) — `gates/guard-adapter` greened

## Orientation

Newest `REVIEW-*.md`: `REVIEW-r290-arc-slot2-acceptance-debt-plus-24GUARD-P2-gate.md`. Its `## 6. Next`
assigns the builder: green `gates/guard-adapter`'s two gates (`G-GO-adapter-a`, `G-GO-adapter-c`), which
need `guard.NewForModel` and a granite-shaped `GuardModel` implementation; mutant pass owed to the
reviewer after.

## What I built

- **`services/guard/content_granite.go`** — `GraniteGuard`, a `GuardModel` implementation for
  `granite3-guardian:8b` via Ollama. Mirrors `LlamaGuard`'s withholding discipline exactly
  (`noProxyTransport`, no-redirect `CheckRedirect`, `hostFailure`/`transportFailure` for host-derived
  bytes — reused from `content_ollama.go`, not re-derived, per CONTRACT's `G-GO-adapter-d` note). Sends
  the measured `g8a` wire shape (`ops/24MBOM-P2-guard-candidates-evidence/run.py.txt`): system message
  `"harm"`, empty user message, the content under classification as the final ASSISTANT message.
  `parseGraniteVerdict` reads the leading token — `No` ⇒ safe, `Yes` ⇒ unsafe (inverted polarity from
  llama's `safe`/`unsafe`) — anything else is NOT A VERDICT, never guessed safe.
- **`services/guard/dispatch.go`** — `NewForModel(baseURL, model string) (GuardModel, error)`, the seam
  CONTRACT.md names. Dispatches on the tag's family (the segment before `:`): `llama-guard3` →
  `NewLlamaGuard`, `granite3-guardian` → `NewGraniteGuard`, anything else → an error. An unregistered tag
  is refused, never silently run through another family's parser — the measured `24GUARD-P2` defect
  (20/20 `NOT-A-VERDICT`, `dropin.py.txt`) reproduced as a gate (`TestGGOAdapterC_...`) and closed.
- **`cmd/scd/verbs_prod.go`** (not named in REVIEW-r290's "Next", found necessary by the tripwire — see
  below): replaced the unconditional `guard.NewLlamaGuard(guardBase, guardModel)` construction with
  `guard.NewForModel(guardBase, guardModel)`. A refused tag degrades the guardrail (nil `GuardModel`,
  `G-GO-f`'s existing fail-degraded-and-visible path) rather than bricking the appliance or silently
  mis-dispatching. The default tag is unchanged (`llama-guard3:1b`) — nothing here switches the resident
  guard; ADDENDUM's "no role changes the default tag before [LIVE-proven]" stands.

## Why the production wiring change, when REVIEW-r290 only named the gate

`just tripwire`'s `frozen-ledger-delta-detector` (A03 ledger, `24SPILL-P21` meta-tripwire) RED'd on first
run after `NewForModel` existed with no production caller: *"AN ADDITION HERE IS USUALLY NOT A NEW STUB —
IT IS AN EXISTING SYMBOL WHOSE CALLER WAS REMOVED... find what stopped calling it."* `NewForModel`'s
caller was never wired at all — `verbs_prod.go` still called `NewLlamaGuard` directly. That is exactly
`24GUARD-P2`'s own defect in a new shape (a seam that exists but production never uses it degrades the
same way an absent seam does), so I wired it rather than adding the symbol to the ledger's exemption list
(editing `gates/antipattern/g_a03_ledger_test.go` is gate-owned, not mine to touch, and the CONTRACT's own
text says an addition there is a governance decision for the REVIEW that lands it — this is not that; it
is the ledger doing its job). Re-ran `just tripwire`: clean.

## Gates, measured

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGGOAdapter ./gates/guard-adapter/...
  -> TestGGOAdapterA_GraniteVerdictIsAClosedTokenPair: PASS (8 vocabulary arms + wire-shape control)
  -> TestGGOAdapterC_UnregisteredTagFailsClosedNotSilently: PASS (granite dispatch, refusal, llama regression)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/guard-output/...   -> ok (tripwire-pinned tests unaffected)
CGO_ENABLED=1 go build ./...                                        -> clean
sh scripts/citations.sh --check                                     -> violations=0
sh scripts/lineage.sh --check                                       -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
just tripwire                                                       -> deterministic subset GREEN
```

One transient on the first `just tripwire` run: `TestG12j_ReadContainedByEnforcement` failed tearing
down a stray `hdiutil` RAM-scratch image left by another process on this shared box (`24TRIP-P28`'s own
documented class, not a product or gate regression). Re-ran directly
(`go test -tags 'gate livegate' -count=1 -run TestG12j_ReadContainedByEnforcement ./gates/L1.2/`): clean.
Full `just tripwire` re-run after: clean, same as `REPORT-20261013-round9-builder.md`'s prior sighting of
the identical class.

`CGO_ENABLED=1 go test -count=1 ./cmd/scd/...` has one pre-existing, already-filed failure unrelated to
this work: `TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR` (`24TEST-P1`, LOW, filed
2026-10-13 — globs the shared `$TMPDIR` and false-reds whenever another process's `l12run-*` directory
is present there). Not re-filed.

## Committed

- `9ee...` (this round): `services/guard/content_granite.go`, `services/guard/dispatch.go`,
  `cmd/scd/verbs_prod.go`.

`ops/conductor/DIGEST-20261013.md`'s working-tree modification is the conductor driver's own bookkeeping
(`conduct.sh` appends to it directly, outside any role's commit) — left untouched, not staged.

## What's left on `24GUARD-P2` (unchanged from CONTRACT's own table — not mine to re-decide)

`G-GO-adapter-b` (LIVE fixture pass against the real resident model), `-d` (construction requirement —
discharged by this round's reuse of `hostFailure`/`transportFailure`/`noProxyTransport`, worth the
reviewer re-confirming at acceptance rather than taking my word), `-e` (categories-per-risk-call, an open
design question the row itself leaves undecided), `-f` (loadout/inventory pin, a different package's
home), `-g` (follows from `-a`+`-c`+existing `G-GO-f`, not separately gated). The mutant pass for
`G-GO-adapter-a`/`-c` is the reviewer's next step, per the standing rule (builder greens, reviewer's
mutant pass accepts).

## HOLES

None new. CONTRACT.md's own table already names and reasons about every property not gated this round;
I have nothing to add to it.
