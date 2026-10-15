# REVIEW r276 — GATE `24WALR-P3` (`gates/worthalook-resolve` CONTRACT.md §2b, `G-WALR-d`)

## Orientation

HEAD at session start of this action: `fa040e57f` (my own r275 acceptance of `CWP-4`). Per "KEEP THE
BUILDER FED" (`ops/conductor/ADDENDUM.md` §4), once an acceptance is done the reviewer continues to the
next pinned unit in the same session rather than stopping. The pin order after `L3.7` (now ACCEPTED) is
`24WALR-P3`, `R3-5` server half, `24ROSTER-P1`, `/v1/posture`, `24PERF-P1` — all confirmed gate-less by
the builder's round 5/6 reports. `24WALR-P3` is first in that order.

## What I did

**Did not read any fix** — none exists; `24WALR-P3` is OPEN, no builder round has touched
`cmd/scd/worthalook.go` since `gates/worthalook-resolve` was last accepted (`G-WALR-c`, `R3-1-LIVE`).

Amended `gates/worthalook-resolve/CONTRACT.md` (§2b, same "once code exists gates are frozen, a reopening
needs a recorded reason" precedent §2a already set for `R3-1-LIVE`) and authored the gate:

- **`G-WALR-d`** — `chunkDocIDs`'s join is a bulk scan capped at `knowledge.MaxLimit` (1,000), ordered by
  chunk id. `24WALR-P1` (CONTRACT.md §3, prover pass 190) named this ceiling as latent and un-reproduced;
  `24WALR-P3` (HIGH) now measures it live on two deployed builds — a genuinely resolvable citation never
  appears in the map because the real corpus is ~43.8k chunks. This gate reproduces it without the
  operator's own corpus: seeds `knowledge.MaxLimit` real filler rows (`filler-0000`…`filler-0999`, each
  lexically before the cited chunk by construction — "filler" vs "fixture" diverge at the third character,
  `l` < `x`) plus `fixture-known-1`/`fixture-doc-1` (`G-WALR-c`'s own pair) directly into a booted
  `SCD_BUILD_TAGS=gate` daemon's real `corpus_chunk` table — 1,001 real rows, the cited one strictly past
  the cap. Asks the same question `G-WALR-c` uses (the scripted model's unconditional base claim set,
  unaffected by `corpus_chunk`'s size since ask-time grounding runs against the separate in-memory
  `fixtureCorpus`) and asserts `/v1/worthalook`'s row still carries `doc_id=fixture-doc-1`.

**Live-shaped input, at live scale, per `24COND-GATELIVE-1`'s own widened rule** (`PROMPT-REVIEW.md` §4):
a real round-trip through `/v1/ask` → the real store file → `/v1/worthalook`, with the corpus genuinely
over the cap — never a hand-built response, never a fixture sized to dodge the boundary it exists to
test.

**Measured RED at authoring, foreground, against a real booted daemon:**

```
=== RUN   TestGWALRd_DocIDResolvesPastTheCap
    g_walr_d_scale_test.go:108: G-WALR-d FAILED: /v1/worthalook's row carries doc_id="", want
    "fixture-doc-1", even though the answer has a genuinely measured claim citing fixture-known-1, which
    resolves to fixture-doc-1 in this session's real corpus_chunk table. The corpus holds 1000+1 real
    chunks and fixture-known-1 sorts strictly after the 1000-row cap chunkDocIDs's bulk scan enforces —
    resolveWorthALookDocID's join never sees it. This is 24WALR-P3, reproduced without the operator's own
    43.8k-chunk corpus.
--- FAIL: TestGWALRd_DocIDResolvesPastTheCap (5.82s)
```

**Regression check:** `G-WALR-c` re-run unmodified — still `PASS` (6.13s). `G-WALR-a`/`b` are `livegate`
tier (real Ollama, separate build tag from `G-WALR-d`'s `gate` tag) and untouched by this change; not
re-run this round (no code or fixture of theirs changed).

**Mutant deferred, correctly:** per `docs/03`'s own rule, no mutant is authored until the builder's fix
exists. §4 of the CONTRACT names the one owed at acceptance (`scan-not-lookup`: reverting a future
targeted-lookup fix back to the capped bulk scan must re-red `G-WALR-d` while `G-WALR-a`/`G-WALR-c`, both
far under the cap, stay green).

## Integrity checks

```
sh scripts/citations.sh --check                                     -> violations=0
sh scripts/lineage.sh --check                                        -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
CGO_ENABLED=1 go build ./...                                          -> clean
```

`git status --short` clean except `ops/conductor/DIGEST-20261012.md` (pre-existing, not mine).

## Note on the CONTRACT's own stale prose, left unedited

§4's opening sentence ("`mutants/` is empty... Until then, `mutants/` stays empty") predates `G-WALR-c`'s
acceptance and is now false — `mutants/` has held `G-WALR-c`'s own mutant since that round. Per the frozen-
gates discipline I am not rewriting a past round's text without a reason tied to THIS amendment; I added a
parenthetical note flagging it rather than silently correcting history, and moved on. Nothing in `G-WALR-d`
depends on that sentence.

## Next

`G-WALR-d` is RED at HEAD, CONTRACT-amended, builder-lane now: implement the targeted-lookup fix (not
prescribed — CONTRACT.md §0's existing discipline holds: no function name, no field, no wire shape is
named). Next in the pin after `24WALR-P3`: `R3-5` server half, `24ROSTER-P1`, `/v1/posture`, `24PERF-P1` —
this reviewer's session continues to gate those in the same pass per "KEEP THE BUILDER FED."
