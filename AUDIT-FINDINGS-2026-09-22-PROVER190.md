# AUDIT-FINDINGS-2026-09-22-PROVER190 — out-of-loop falsifier pass

**Pass 190. Previous pass: 189 at `bf7290a22` (`AUDIT-FINDINGS-2026-09-22-PROVER189.md`).**
**This pass's HEAD: `1a52a0cf4`.**

---

## Units accepted since pass 189

Walked `git log bf7290a22..HEAD` (topology confirmed with `git merge-base --is-ancestor`, not just
grep order):

1. **`24SCAN-P3` / `gates/scan-destination` G-CELL-a/b** — builder-greened `ff8b25c10`/`0f8b72c36`,
   confirmed-holding `dbb71f3b7`. Product fix to `services/knowledge/dense.go`+`store.go`; gates
   frozen, not reviewer-edited. **Re-measured this pass — see "Confirmed, not new" below.**
2. **`gates/worthalook-resolve` G-WALR-a/b (R3-1 wire half)** — gated r193 (`b5dba5d0a`), built
   `b4a49cb6b`/`0ec3a4469`, accepted r194 (`3f2895e8a`). **Probed this pass — see finding below.**
3. **`gates/ask-dispatch` G-DISP-f** — narrowing round against this pass's own predecessor's finding
   `24DISP-P1` (pass 189). Gated r195 (`cc89dc792`/`a779db3ad`), built `2704336fd`/`164c1ccb2`/
   `1a52a0cf4`. **Probed this pass — see finding below.**

---

## Finding: `24DISP-P2` (proposed ID) — G-DISP-f's narrowing fixed its own 15 rows, not the axis

**Where:** `cmd/scd/verbs.go` `calculationSignal` (the whitespace-bounded digit-operator-digit clause
and the calculate/compute-near-digit clause), post-`24DISP-P1` fix at `2704336fd`.

**The property claimed:** `gates/ask-dispatch/CONTRACT.md` §1a / §2 — G-DISP-f pins a 15-row realistic
census and its own text states plainly: *"a future implementation could in principle overfit these
exact 15 strings and still misroute a 16th realistic phrasing this exam never tries."* This pass
supplies that 16th (and 17th through 21st) phrasing, disjoint from G-DISP-f's own fixture set.

**The effect measured:** disposable in-package probe (`cmd/scd`, same package as `classifyAskKind`),
`CGO_ENABLED=1 go test ./cmd/scd/ -run TestZZProver190AskDispatchFresh`, deleted before this pass ended
(`git status --short cmd/scd/` confirmed clean). 8 fresh rows, none overlapping G-DISP-f's 15, all
ordinary non-adversarial appliance-corpus phrasing:

```
CENSUS: 6/8 fresh rows misrouted (all to computation; 0 to report)
MISROUTE got=computation want=answer  "What's the difference between pages 12 - 13 of the manual?"
MISROUTE got=computation want=answer  "Compare revision 4 - 2 against the current build."
MISROUTE got=computation want=answer  "What changed between build 12 - 13?"
MISROUTE got=computation want=answer  "Compute node 7 rebooted at what time?"
MISROUTE got=computation want=answer  "Is compute node 3 still provisioned?"
MISROUTE got=computation want=answer  "Node 7's compute usage looked high last night, right?"
OK       got=computation want=computation "What is 47 times 12?"                          [control]
OK       got=computation want=computation "Calculate 47 times 12 plus the square root..." [control]
```

**Two distinct residual causes, both siblings of the mechanism `24DISP-P1` already named:**

1. **Spaced hyphen still reads as subtraction.** `24DISP-P1`'s fix added required whitespace around the
   operator specifically to exclude the *bare* hyphenated-identifier form (`"3-1"`, `"220-14"`). It did
   not consider a hyphen used as a range/dash WITH surrounding whitespace (`"12 - 13"`, `"4 - 2"`) —
   equally ordinary for page ranges, revision ranges, build-number ranges in prose, and it satisfies the
   new regex's own whitespace requirement, so the fix's exclusion condition doesn't apply to it at all.
2. **`compute`/`calculate` near ANY digit, not near an arithmetic object.** `24DISP-P1`'s fix required a
   digit within 25 chars of `calculate`/`compute` to exclude the pure intransitive/passive case with no
   digit anywhere ("What time did the compute node reboot?" — no digit in the sentence). It does not
   distinguish a digit that is the verb's arithmetic OBJECT from a digit that merely co-occurs as a
   hardware identifier — "compute node 7", "node 7's compute usage" — which is exactly the appliance's
   own domain vocabulary (the product's compute pipeline literally runs on numbered nodes/sensors in
   this corpus's register).

**Downstream consequence:** identical structural shape to `24DISP-P1`'s own grading — all 6 misroutes
this pass landed on `computation`, none on `report`. Per `verbs.go:288-300`, the Computation branch is
masked while `s.compute` is unprovisioned (today's default bundle, per the L5.7 deploy-window record)
and falls through harmlessly to `streamAnswer`; the Report branch (LIVE unconditionally) was not hit by
this sample but `24DISP-P1` already established it as the higher-severity branch and nothing in this
pass's sample rules it out for other phrasing.

**Why the gate and the fix both missed it:** the CONTRACT already names the reason in its own words
(quoted above) — this is not a fresh structural gap, it is the SAME gap the CONTRACT disclosed as
un-closed, now measured with fresh vocabulary instead of re-argued. G-DISP-f constrains the *15 rows it
enumerates*; a regex narrowed against those 15 rows only has to stop matching those 15 strings, not stop
matching the underlying shape (bare-or-spaced hyphen; digit-adjacency vs. digit-as-object), and that is
exactly what happened — the narrowing correctly targeted the reported rows and left the general shape
in place one step over.

**Reachability / blast radius:** same class and grading as `24DISP-P1` — Report branch reach is LIVE
today (not resampled by this pass's 8 rows, but structurally unchanged since `24DISP-P1`); Computation
branch reach is LATENT, gated on `SC_LOADOUT` compute provisioning. Grading this as the SAME finding's
continuation (a MED narrowing-incompleteness, not a fresh HIGH) is the reviewer's call — the CONTRACT's
own §2 explicitly priced this outcome in as expected, not surprising, which argues against re-grading it
HIGH the way `24DISP-P1` itself was graded when the hole was still unknown-shaped.

**Shape of the fix, as a property (not code):** the two residual gaps are each narrower than the
original — (a) a hyphen/dash between two digit groups, spaced or bare, needs an arithmetic-context
requirement broader than whitespace alone (e.g. require an explicit operator word, or require the digit
groups NOT look like a page/revision/build/date pattern — page ranges and revision pairs are typically
small-int, low digit count, and immediately preceded by a countable noun: "pages", "revision", "build",
"lines"); (b) `calculate`/`compute` should require the nearby digit to be governed as the verb's direct
object (a following numeric expression: "compute 12 + 4") rather than merely co-occurring within 25
chars, which a noun-phrase like "compute node 7" or "node 7's compute" satisfies incidentally. As
`24DISP-P1` itself recommended and the CONTRACT's own hole (§2, last bullet) anticipates: widen
G-DISP-f's fixture set with these 8 rows (or their equivalents) rather than expect one narrowing round
to close an open-ended phrasing space in one pass.

---

## Finding: `24WALR-P1` (proposed ID) — `chunkDocIDs`'s corpus read inherits `Retrieve`'s TopK=MaxLimit cap, which can produce a false HONEST-ABSENCE at scale

**Where:** `cmd/scd/worthalook.go`'s `chunkDocIDs` (added `b4a49cb6b`) calling
`st.Retrieve(ctx, knowledge.RetrieveQuery{TopK: knowledge.MaxLimit})`; `knowledge.MaxLimit = 1000`
(`services/knowledge/store.go:50`, "hard cap on any query... bounded means the bound is real, not
advisory").

**The property claimed:** `gates/worthalook-resolve/CONTRACT.md` §1's RESOLVES half — "when the
record's claims carry at least one surviving citation, the row's `doc_id` is that citation's resolved
document id" — stated as an unconditional guarantee whenever a real citation exists, with no corpus-size
caveat. The HONEST ABSENCE half is explicitly reserved for records with NO surviving citation.

**The effect (confirmed by code read + a scoped agent's independent trace of `Store.Retrieve`, not yet
reproduced live against a >1000-chunk corpus — see Reachability):** `chunkDocIDs` builds its
chunk-id→doc-id map from a single `Retrieve{TopK: MaxLimit}` call. `Retrieve` is bounded — it never
returns more than `MaxLimit` (1000) rows regardless of how many chunks the corpus actually holds
(`store.go:822-823` caps `q.TopK` at `MaxLimit`; `gates/L2.2` already gates the cap itself, not this
consumer of it). If a corpus exceeds 1000 chunks, any citation whose chunk falls outside whatever subset
`Retrieve` returns on an empty-text call is invisible to `docIDByChunk`, so
`resolveWorthALookDocID` returns `""` for a record that DOES have a real, resolvable citation — the
exact case the CONTRACT's RESOLVES half says must never fall back to absence. This is not a fresh defect
introduced by R3-1: the SAME `Retrieve{TopK: MaxLimit}` idiom is already used at ask-time
(`cmd/scd/main.go:1252`, `:1262`, `cmd/scd/verbs_prod.go:360`) to build the equivalent map, so the cap is
pre-existing and shared, not novel to `chunkDocIDs` — but `gates/worthalook-resolve/CONTRACT.md` makes an
unconditional RESOLVES promise with no reference to this shared ceiling, and G-WALR-a's own fixture
corpus (small, deterministic) cannot exercise the boundary either way.

**Why the gate and the fix both missed it:** G-WALR-a/b both run against a small fixture corpus (the
`gates/L1.3/fixtures/grounding-corpus`), which sits nowhere near 1000 chunks — the gate's own tier
(`livegate`, real store) makes it observationally sound for the corpus size it tests, but a live corpus
observation at one scale is not a proof at another (the same `docs/06`-named "measurement of one
implementation is not a measurement of an interface" shape `24SCAN-P2`'s own row names, applied to scale
rather than code path this time). Because the cap is shared with the pre-existing ask-time resolver,
nobody had reason to look at it freshly while reviewing `chunkDocIDs` — it reads as "the same pattern
already used elsewhere," which is true and is also exactly how a pre-existing limitation quietly becomes
a NEW unconditional contract's unstated exception.

**Reachability / blast radius:** LATENT, and graded lower than `24DISP-P2` for a concrete reason: the
mission corpora this pass has visibility into (e.g. `24GROUND-P33`'s own measurement: "mission chunks
62 -> 261") sit two to three orders of magnitude below the 1000-chunk cap, and `docs/00`'s own framing
(a single MacBook, one mission's corpus, not a fleet-scale index) argues against a >1000-chunk corpus
being the common case. Not reproduced live this pass (constructing and ingesting a >1000-chunk corpus
was out of this pass's time budget) — **NOT RUN, named as a gap, not silently skipped.**

**Shape of the fix, as a property (not code):** either (a) `gates/worthalook-resolve/CONTRACT.md`'s
RESOLVES half should name the shared corpus-size ceiling explicitly as a recorded hole (matching how §2
already records other boundaries), so a future reader does not read the promise as unconditional, or (b)
if the property is meant to hold unconditionally, `chunkDocIDs` needs a direct chunk-id→doc-id lookup
that isn't mediated by a capped ranked-retrieval call — e.g. resolve each citation's chunk id
individually (a targeted lookup, not a bulk top-K scan) rather than pre-building a map from a bounded
enumeration. Either way this is the reviewer's call, not a code fix this pass proposes.

---

## Cleared / Confirmed (not broken, or independently re-verified against an existing ledger row)

- **`24SCAN-P3`'s own HOLE (`TestGCELLc2` RED at HEAD despite `24SCAN-P2`'s row and `REVIEW-r191`
  claiming closure) — independently re-measured this pass, confirmed still true, no new finding filed
  (already tracked in `OPEN-FINDINGS.md`'s `24SCAN-P3` row, builder-surfaced 2026-09-22):**
  `CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCELLc2 ./gates/scan-destination/...` → FAIL,
  `cDrivenReads` still `{Retrieve, Query, VerifyRecord, Append, InstallAnchorKey}`, missing
  `AllPrimaryTexts`/`DistinctDocIDs`/`RetrieveDense` exactly as the ledger row states. This is a
  RUN-not-READ confirmation that the existing OPEN row is accurate, not a rediscovery — recorded here so
  the next pass does not have to re-run it blind.
- **`G-DISP-a` through `G-DISP-e`, `gates/scan-destination` G-CELL-a/b** (the two newly-accepted units'
  OWN fixture sets): reproduced GREEN this pass (`go test -tags gate -run TestAskDispatch -v
  ./gates/ask-dispatch/`, and the builder's own re-verification of G-CELL-a/b taken as read + spot-checked
  via `TestGCELLc2`'s adjacent run in the same package). The gates are not lying about what they test —
  the gap in both findings above is scope, not falsity.
- **`worthalook-resolve`'s multi-document-citation choice** (first resolvable citation, in claim then
  citation order, wins — `resolveWorthALookDocID`): read, not a defect — the CONTRACT does not specify a
  tie-break rule for a record whose claims cite more than one document, so "first resolvable" is a
  reasonable, documented choice, not an unstated gap. Not pursued as a finding.

---

## Section 3 — tripwires, re-proven by execution this pass

- `sandbox-denies-network` (LIVE, `gates/L1.2` `TestG12a_NetworkDeniedByEnforcement`, `-tags "gate
  livegate"`): **PASS**.
- `provenance-never-launders` (LIVE, `gates/L1.3` `TestG13e_MlxLabelledSwapStillRefused`, `-tags "gate
  livegate"`): **PASS**.
- `record-append-only` (`gates/L2.2` `TestG22a_RecordIsAppendOnly`): **PASS**.
- `no-unauthenticated-file-read` (`gates/STORE` `TestGStoreI_TraversalTagFailsClosed`): **PASS**.
- `seal-fails-closed`: **UNREACHABLE-THIS-PASS** (non-interactive sandboxed session, no SE/keychain
  access — standing, consistent with every recent pass including 188/189).

`sh scripts/citations.sh --check`: `violations=0` (`cited=364 resolving=359`, +1 row over pass 189's
`363/358`). `sh scripts/lineage.sh --check`: `violations=0`, `files=388`. `CGO_ENABLED=1 go test -tags
gate -count=1 -run TestG09 ./gates/D0/`: `ok`.

---

## Section 4b — intent check

Re-read `docs/00-PRODUCT.md` §1–§3 fresh, this pass, before judging (not from working memory). Both
findings above reach it directly and by a short chain: `24DISP-P2` reaches §2's ANSWER invariant ("get an
answer grounded in the onboard corpus, cited to the source... never a silent guess") — a plain factual
question misrouted off the answer path IS a silent-guess risk in exactly the register that clause exists
to prevent, whether the misroute lands on Report or (once provisioned) Computation. `24WALR-P1` reaches
the same §2 ANSWER clause from the other side — "cited to the source" implies the citation is actually
openable, and a false honest-absence at scale quietly breaks that for the tail of a large corpus. Neither
is scope creep introduced by the loop: both are direct continuations of `H-L57-2`/`R3-1`, which are
themselves direct responses to operator LIVE findings against the shipped shell, not units that invented
their own justification. No drift candidate this pass.

---

## Probe classes run this pass

1. **Direct execution against fresh, disjoint adversarial input** for both newly-accepted units —
   deliberately NOT reusing either gate's own fixture rows, per this pass's own predecessor's stated
   recommendation ("widen the fixture set... a future narrowing attempt has more than one row to hold the
   line") and per this project's standing law (`docs/03-METHOD.md` §0, gate-learns-the-code).
2. **Structural comparison across scale** for the worthalook finding — reading the SAME code idiom
   (`Retrieve{TopK: MaxLimit}`) used at two call sites (ask-time, worthalook-time) and asking whether a
   property proven true at fixture-corpus scale is proven true at the CONTRACT's own stated (unconditional)
   scope, rather than accepting "same pattern as existing code" as clearance.
3. **Direct reproduction of a prior finding's own diagnosis** (`24SCAN-P3`'s self-reported ledger-drift
   HOLE) to confirm it is still true rather than trusting the builder's report or the ledger row at face
   value — RUN, not READ.
4. **Full §3 tripwire re-execution** (four of five, live).
5. **§4b re-check** against the freshly re-read `docs/00` file.

**NOT RUN, gap visible:** `24WALR-P1`'s corpus-scale claim was traced through code and one scoped
sub-agent's independent read of `Store.Retrieve`/`MaxLimit`, not reproduced live against an actual
>1000-chunk ingested corpus (time budget). This pass's own grading (LATENT, not HIGH) already reflects
that it is a traced-not-driven finding, per `docs/03-METHOD.md` §8.2's "a census clears a name, only a
drive clears a behaviour" — named as an open gap for whoever picks this up, not asserted as measured.
L5.7 SwiftUI canvas-fidelity remains untouched by this Go-side pass — standing gap, carried forward
(named in passes 187/188/189 too).
