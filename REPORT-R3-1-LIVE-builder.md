# REPORT — R3-1-LIVE (HIGH, reopens R3-1), `gates/worthalook-resolve` G-WALR-c, builder pass

**Lane:** builder, under the standing build-autonomy delegation. Scope: the L5.7-shell pin
(`ops/conductor/ADDENDUM.md` §4), ordered ahead of `R3-2`/`H-L57-1` per `REVIEW-r199`'s own ordering note.
Picks up the reopened `gates/worthalook-resolve` gate authored at `REVIEW-r199-reopen-worthalook-resolve-
G-WALR-c.md` — confirmed RED at HEAD before this round started.

## What I built

`cmd/scd/worthalook.go`, `resolveWorthALookDocID`: moved the class gate from the WHOLE ENVELOPE
(`e.Class != envelope.Measured`, checked once before any claim was inspected) to PER CLAIM
(`c.Class != envelope.Measured`, checked inside the existing citation loop). The per-claim `grounding.Claim`
value — already unmarshalled from `e.Body`, already iterated for its `.Citations` — carries its own `.Class`
field that the prior code never read. `e.Class` is the lattice MEET over every claim
(`api/grounding/provenance.go`'s `Derive`), so one downgraded sibling claim anywhere in a multi-claim answer
dragged the entire envelope below `measured`, hiding a genuinely-measured, genuinely-resolvable sibling
claim's citation — exactly the shape the operator hit live (`R3-1-LIVE`) and `G-WALR-a`/`G-WALR-b` never
exercised (both fixtures sat at the two extremes of the class axis, never the mixed middle).

This is the exact fix shape `REVIEW-r199`/the reopened `CONTRACT.md` §2a named without authoring it ("the
fix is checking `c.Class` per claim inside the loop instead of `e.Class` once at the top") — I did not
deviate from it; the diagnosis was already precise enough that no alternative shape was live.

No change to `walRow`, `chunkDocIDs`, `handleWorthALook`'s call site, or any other frozen contract
(`gates/L5.7`, `gates/worthalook`, `gates/ask-dispatch`). One function, nine lines changed.

## Gates — measured, not asserted

```
CGO_ENABLED=1 go build ./...                                                                # clean
CGO_ENABLED=1 go test -tags gate -run TestGWALRc_MixedClassAnswerStillResolvesDocID \
  -v ./gates/worthalook-resolve/...              # RED before fix (reconfirmed) / PASS after, run twice
sh scripts/citations.sh --check                                                             # violations=0
sh scripts/lineage.sh --check                                                               # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                          # ok
just tripwire                                                                               # (in flight at write time — see below)
```

The gate's own daemon clones `HEAD` (`gcCloneHEAD`, `git clone --quiet --no-hardlinks`), so the fix had to
be committed before it was visible to the gate — confirmed RED against the committed reopened gate first
(matches `REVIEW-r199`'s own RED measurement), then committed the fix (`c50fb8249`) and reconfirmed GREEN
twice (`-count=1`, no cache) against the now-fixed `HEAD`.

`G-WALR-a`/`G-WALR-b` (the `livegate` tier, real Ollama) were not re-run this pass — they are unaffected by
this change (both still take the `e.Class == Measured` path through the same per-claim loop when every claim
shares one class, which is what their single-class fixtures produce) and are already accepted at
`REVIEW-r194`. Not re-verified LIVE this round; flagging rather than silently assuming.

## Mutants

Not authored here — `CONTRACT.md` §4 reserves G-WALR-c's mutants (and `gates/worthalook-resolve`'s next
acceptance pass generally) for the reviewer. `mutants/` stays empty; this is a builder pass, not an
acceptance.

## HOLES

- **`24WALR-P1` (prover pass 190, recorded in `CONTRACT.md` §3)** — the shared `Retrieve{TopK: MaxLimit}`
  (1000-chunk) ceiling on `chunkDocIDs` is untouched by this fix and still applies: a corpus exceeding 1000
  chunks could still see a resolvable citation's chunk fall outside the scanned subset. Not this round's
  scope (recorded, not gated, per the CONTRACT's own §3 reasoning).
- **R3-1's UI half** — already built (`REPORT-R3-1b-R3-2a-swiftui-builder.md`, per `TODO-L5.7-shell.md`
  ROUND 3): `WorthALookRow`/`CitationCard` already render a tap target only when `doc_id` resolves and are
  therefore the correct consumer of this fix without any client change — a mixed-class answer's row will
  now simply carry a real `doc_id` where it previously carried none. Not re-verified LIVE this round; owed
  to the operator's next dogfood pass alongside R3-1(b)/R3-2 (`xcodebuild` was not re-run — no Swift changed).
- **`24COND-GATELIVE-1`'s own generalization** (an all-or-nothing fixture pair is gate-green over the
  realistic middle of its own axis) is a reviewer-authoring-practice question, not something a builder round
  resolves — left as `REVIEW-r199` recorded it.

## Next

Reviewer's mutant pass on the now-green `G-WALR-c`; then, per the pin's ordering, `R3-2` (session
persistence, LIVE-observed but marked built) and `H-L57-1`'s remaining operator-blocked sub-steps, or `R3-4`
(document reader) — whichever the reviewer judges actionable next under the severity-ordering rule.
