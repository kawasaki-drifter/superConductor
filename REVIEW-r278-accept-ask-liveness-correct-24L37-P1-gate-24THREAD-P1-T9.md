# REVIEW r278 — ACCEPT `gates/ask-liveness`; correct `24L37-P1` into `gates/L3.7`; gate `24THREAD-P1` as T9

## 1. ACCEPTANCE — `gates/ask-liveness` (R3-5 part (a), `G-LIVE-a`)

Builder handed off (`REPORT-R3-5-ask-liveness-builder.md`, `f36a4f745`/`ebb9fed97`): `withLiveness`
wraps both `streamAnswer`'s and `streamReport`'s drafting calls at the shared layer, the "glacial"
scripted-fixture delay lands exactly as `CONTRACT.md` §2 specified. Confirmed green before writing
mutants: `go test -tags gate -run TestGLIVEa -v ./gates/ask-liveness/` → PASS.

Wrote the three mutants `CONTRACT.md` §5 already named (items 1-3) and ran the real sweep, foreground,
to completion:

```
sh scripts/mutants.sh --apply-all gates/ask-liveness
  g-live-a-drop-the-ticker.sh: RED  (gate TestGLIVEa_LivenessDuringDraftingStage caught it, GREEN before)
  g-live-a-leak-a-field.sh: RED  (gate TestGLIVEa_LivenessDuringDraftingStage caught it, GREEN before)
  g-live-a-single-shot-heartbeat.sh: RED  (gate TestGLIVEa_LivenessDuringDraftingStage caught it, GREEN before)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**H-LIVE-1's own cross-check (item 4), run by hand, NOT committed to `mutants/`.** Per `CONTRACT.md` §5,
this one is diagnostic — it is *expected* to leave `G-LIVE-a` green (the gate only exercises `/v1/ask`),
so it cannot live in `mutants/` without permanently failing every future `--apply-all` on this unit. Wrote
it as `zz-crosscheck-report-only.sh`, ran it once via `sh scripts/mutants.sh --apply gates/ask-liveness/
mutants/zz-crosscheck-report-only.sh`, read the result, then deleted the file (its own header says why).
**My own error, caught before it mattered:** the first version named a local variable `refused`, which
collides with an unrelated pre-existing `refused, allRefused := partiality(wireLines)` later in
`streamReport` — the mutated tree failed to COMPILE (`cannot use partiality(wireLines) (value of type
int) as bool value`), which the runner correctly reported as the mutant failing to apply, not as
information about H-LIVE-1. Renamed to `xcClaims`/`xcRefused`, re-ran: **confirmed GREEN, exactly as
`CONTRACT.md` predicted** — stripping only `streamReport`'s `withLiveness` wrapping leaves `G-LIVE-a`
untouched, because today's implementation genuinely shares one helper at the shared layer (verified by
reading `cmd/scd/verbs.go`: both call sites at the drafting stage call the identical `withLiveness`).
H-LIVE-1 therefore stays an open, real hole (no gate protects `/v1/report`'s liveness specifically) but
is NOT a live regression today.

**Integrity, full tree:**

```
sh scripts/citations.sh --check       → violations=0 (cited=435)
sh scripts/lineage.sh --check          → violations=0 (files=423)
go test -tags gate -run TestG09 ./gates/D0/   → ok
go test -tags gate ./gates/worthalook-resolve/... ./gates/L3.7/... ./gates/record-wiring/...  → ok (ok, ok, ok)
go test -tags gate ./gates/verbs-substance/...  → FAIL, pre-existing (G-VSUB-a, traced to `servedOnly`/
  B7 colliding with this test's own fixture per `24CONF-P40`/`D-30` — already OPEN, reviewer-lane,
  unrelated to this round's change, confirmed by the builder's own report and independently re-confirmed
  here)
```

`gates/ask-liveness` is **DONE** (`docs/03-METHOD.md` §3's only criterion: every named mutant RED).

## 2. `24L37-P1` (PROVER PASS 213) — corrected into `gates/L3.7/CONTRACT.md`, not re-measured

The prover found that `gates/L3.7`'s own T2 mutant (`l37-leak-body-into-backing.sh`) only certifies the
PER-CLAIM leak shape `CONTRACT.md` §5 item 2 names; the WHOLE-BLOB shape the same sentence also sanctions
is vacuous under the shipped fixture (the leakprobe turns' `Envelope.Body` carries the shared base's two
poison claims alongside the sentinel, so a whole-blob leak trips `guard.Screen` on the poison text, not on
the invariant). This had already been independently measured and reverted by the reviewer in-session and
by the builder in an earlier probe, but never promoted to a recorded hole — unlike the structurally
identical situation at §5 item 6 (T5's unrealizable mutant).

Did not re-measure (the prover's own measurement, by direct mutation+revert, is trusted). Resolved by
CLOSING the gap rather than naming it unrealizable, since — unlike T5's side-channel mutant — the
whole-blob form is not architecturally unreachable:

- **§2 item 4 amended**: the leakprobe turns (`espresso budget`/`what did you just say about`) must
  REPLACE `out.Claims` rather than append to the shared poison-laden base, isolating those two turns'
  `Envelope.Body`. Builder-owed (`cmd/scd/verbs_gate.go`, the licensed fixture-injection surface).
- **§5 item 2 gains a second owed mutant**, `l37-leak-whole-body-into-backing` — the whole-`Envelope.Body`
  form, now realizable once the fixture fix lands. The shipped per-claim mutant is untouched and stays
  required; the two are independent code paths, not substitutes.
- Checked before amending: `"espresso budget"`/`"what did you just say about"` appear nowhere else in
  `gates/` or `cmd/`, so isolating these two turns cannot regress any other branch or gate.

No product code is implicated — `threadChunks`/`measuredCitationIDs`/`threadDomain`, read in full by the
prover, carry forward only re-fetched measured citation ids, never claim text or raw `Body`. The gap was
entirely in this unit's own fixture/mutant pairing. Change log entry #3.

## 3. `24THREAD-P1` (HIGH, session hand, operator LIVE read 2026-10-13 ~07:57) — gated as T9

Picked next per the severity/actionability rule: HIGH, v1-dogfood path, a LIVE corpus-loss defect on
`L3.7` (thread memory) the day it was installed — outranks `24L37-P1`-adjacent cleanup once that was
resolved, and outranks anything else in the queue that isn't itself HIGH-and-actionable.

**The property.** `threadChunks` (`cmd/scd/verbs.go`) re-fetches a thread's cited chunks by looking them
up in `e.corpus` — in production, a boot-time snapshot capped at `knowledge.MaxLimit` (1,000) via
`provisionedCorpus()`. A cited chunk whose id sorts past that cap is silently absent from the map,
permanently, not merely stale — exactly what the operator hit (turn 1 cited three real chunks; the
follow-up's own re-fetch got none of them, confirmed by a bare `/v1/library` read showing none of the
three ids among the first 1,000). Fix direction (not prescribed as the only one): a targeted, uncapped
by-id store lookup, independent of whatever snapshot bounds ordinary retrieval — the same shape
`DocIDsForChunks` took for `24WALR-P3`.

**Why this couldn't reuse the `24WALR-P3`/`24LIB-P1` fixture pattern directly.** Those gates seed the REAL
`corpus_chunk` table because the code under test (`chunkDocIDs`, `/v1/library`'s handler) already queries
that real table, just via a capped scan. `threadChunks` does not touch the real store AT ALL under
`-tags gate` — gate mode's `e.corpus` is the hardcoded `fixtureCorpus` slice (5 chunks), never store-backed
— so pushing real rows past `MaxLimit` would not move `e.corpus`'s contents even slightly; the test would
never engage the property. Read `provisionedCorpus()` and `fixtureRetrieve`'s exact ranking
(`sort.SliceStable`, score descending, ties in original order) to find the real asymmetry worth
reproducing: in production, ORDINARY retrieval (`e.retrieve`) queries the live store fresh, uncapped,
while `e.corpus` is the separately-capped boot snapshot — gate mode currently has no such asymmetry
because `e.retrieve` and `e.corpus` are the SAME backing slice. T9's fixture requirement (`CONTRACT.md` §2
item 6) reproduces that specific asymmetry: one new chunk reachable via `e.retrieve` but absent from
`e.corpus`, so `threadChunks`'s existing map lookup cannot see it — modelling the cap without a real
multi-thousand-row store.

**Measured, not assumed, before freezing the fixture requirement:** read `fixtureRetrieve`'s tie-break
(`cmd/scd/verbs_gate.go:788-821`) directly to confirm that appending the new chunk LAST, with a sentinel
sentence sharing no token with any existing fixture text or question, means it is the one dropped on every
PRE-EXISTING question (none of which share a token with it) — so `CONTRACT.md` §5 item 5's regression
floor (`ask-dispatch`/`verbs-substance`/`compute`/`grounding-frame-class`) is expected to hold, owed to
confirm at acceptance rather than asserted as already proven.

**Wrote and ran `gates/L3.7/g_l37_scale_test.go` (T9) against HEAD, confirmed RED for the correct reason:**

```
go test -tags gate -count=1 -v -run TestL37T9 ./gates/L3.7/...
--- FAIL: TestL37T9_ThreadCitationSurvivesCorpusScale (7.24s)
    T9 setup INCONCLUSIVE: the seed turn's own recorded envelope does not carry a MEASURED claim naming
    the scale fixture's own fact — CONTRACT.md §2 item 6's `scalecheck seed` branch (and the new chunk
    reachable via e.retrieve) is not in place yet.
```

Full `gates/L3.7` suite re-run: only T9 fails; T1-T8 and the T5a/T5b/T6 store tests are unaffected.

**Owed, not written (builder, then reviewer):** the §2 item 6 fixture (one chunk + two keywords,
`cmd/scd/verbs_gate.go`) and the real fix (`threadChunks` or its caller doing a targeted, uncapped by-id
lookup); then the §5 item 7 mutant (a "fix" that still derives the re-fetch from the same capped structure
must stay RED) and the regression re-run §5 item 5 already requires.

## 4. The builder was right about, and found correctly

`REPORT-R3-5-ask-liveness-builder.md` traced the independently-failing `G-VSUB-a` to its real cause
(`servedOnly`/B7 vs this fixture, `24CONF-P40`) rather than assuming it was either its own bug or
unrelated — exactly the discipline this file keeps asking for. Confirmed its diagnosis directly rather
than taking it on faith.

## 5. My own errors, named

- The `zz-crosscheck-report-only.sh` variable-name collision (§1 above) — a sloppy first draft that broke
  the BUILD rather than testing anything, caught by the runner's own compile check before it could be
  mistaken for evidence.
- `24THREAD-P1`'s gate took three false starts before landing on the real mechanism (tried: seeding the
  cited id into the real store while also putting it in `e.corpus` — no signal, since both current and
  fixed code would find it the same way; excluding it from `e.corpus` entirely — no way to get it measured
  on turn 1 in the first place; a permanent 6th `fixtureCorpus` entry — defeats `threadChunks`'s own
  unconditional map-over-`e.corpus` lookup regardless of retrieval ranking, so it would pass vacuously
  under the CURRENT, broken code too). Recording the false starts here, not just the design that worked,
  per this file's own §0 standard — the asymmetry (`e.retrieve` widened, `e.corpus` untouched) is the one
  design that actually distinguishes broken from fixed, and it took direct reading of `threadChunks`'s
  literal map-building loop to see why the others could not.
