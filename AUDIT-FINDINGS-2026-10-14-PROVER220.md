# AUDIT FINDINGS — PROVER PASS 220 (2026-10-14)

Scope: units accepted/landed since pass 219 (`2846e27d8`): `gates/L3.7` full mutant-pass acceptance
(`3aad4c21a`), and `gates/grounding-frame-clause-boundary`'s FCB-5/FCB-6 amendment (builder `c858e8a7e`,
reviewer acceptance measured in the uncommitted `REVIEW-r305-...md`, blocked from landing by `D-42`). Plus
the standing §3 tripwire re-run, every pass regardless of what was accepted.

## §3 — Tripwires, re-run by direct execution, not assumed

| Tripwire | Test | Result |
|---|---|---|
| seal-fails-closed | `TestG_L23a_SoftwareKeyRefused` (`gates/L2.3`) | PASS |
| sandbox-denies-network | `TestG12a_NetworkDeniedByEnforcement` (`gates/L1.2`, `-tags 'gate livegate'`) | PASS |
| provenance-never-launders | `TestG13e_MlxLabelledSwapStillRefused` (`gates/L1.3`, `-tags 'gate livegate'`) | **FAIL — 8th consecutive pass (213-220)**, byte-identical symptom: `HTTP 503 "router: no eligible, available model for capability \"reason\" at classification \"unclassified\""` instead of the §2.3 digest-mismatch signature |
| record-append-only | `TestG22a_RecordIsAppendOnly` (`gates/L2.2`) | PASS |
| no-unauthenticated-file-read | `TestGStoreI_TraversalTagFailsClosed` (`gates/STORE`) | PASS |

`D-41` (ruled 2026-10-14, delegated, option A) already converted the seven-pass streak into reviewer-lane
ticket `24META-P6` rather than a restated QUESTION row. Per that ruling's bind 2, this pass cites `24META-P6`
rather than re-deriving `24META-P3`/`P4`'s text: the symptom still reproduces, unchanged, an 8th time. No new
row filed for this.

## §1 — Falsification of newly-accepted work

### Finding 1 — `gates/grounding-frame-clause-boundary` FCB-5/FCB-6: `frameGuard` itself has the hole its own
CONTRACT named as an unmeasured residual, confirmed live by direct execution (filed `24GROUND-P60`)

**Where.** `api/grounding/support.go:1431` (`frameRestSubclauses`) and `:1440` (`frameOperatorsScoped`),
shipped by builder `c858e8a7e` (24GROUND-P53 group A).

**The property claimed.** `gates/grounding-frame-clause-boundary/CONTRACT.md` `FCB-5`/`FCB-6`: an operator
inside one of `rest`'s own comma-bounded sub-clauses is tested for overlap against THAT sub-clause, not all
of `rest` undivided (`FCB-5`), and the sub-clause the operator actually hedges still requires it unconditionally
(`FCB-6`, the corollary). The CONTRACT's own §5 residual 2, carried from the unit's ORIGINAL authoring and
left unchanged through every amendment since (FCB-3/4, FCB-5/6): *"This unit does not certify that every
comma inside a clause-unit bounds an independent sub-clause... a fix that treats EVERY comma as a sub-clause
boundary risks G-FRA's or G-CLD's own territory... a simple list, an appositive... is unmeasured by this
unit."*

**The effect measured.** The shipped fix is exactly the thing residual 2 named as unmeasured:
`frameRestSubclauses(rest) = strings.Split(rest, ",")` treats EVERY comma in `rest` as an independent
sub-clause boundary, unconditionally — no discriminator for "this comma coordinates two facts under one
shared hedge" vs. "this comma bounds two independently-hedged facts." Built a disposable probe
(`api/grounding/zzprover220_fcb56_listhedge_test.go`, `package grounding`, so it can call the unexported
`frameGuard`/`frameOperatorsScoped`/`adjunctGuard`/`sentenceBacksClaim` directly; deleted before this pass
ended, `git status --short` clean before and after, confirmed by `CGO_ENABLED=1 go build ./...`):

```
chunk := "Project Grayburn replaces the SA80, expected to enter trials in 2027, with full production in 2029."
```

`frameClauseSplit` cuts this on its first comma: `lead = "Project Grayburn replaces the SA80"`,
`rest = " expected to enter trials in 2027, with full production in 2029."` — a hedge ("expected")
governing a COORDINATED PAIR of facts ("enter trials in 2027" AND "[have] full production in 2029",
joined by "with", one hedge shared across both) that the sentence's own grammar never intends as two
independently-hedged sub-clauses. `frameRestSubclauses` splits `rest` on its one internal comma into
`[" expected to enter trials in 2027", " with full production in 2029."]` regardless.

MEASURED directly:

- `frameOperatorsScoped(chunk, "With full production in 2029.")` → `map[]` (empty — NO operator required).
- `frameGuard(chunk, "With full production in 2029.")` → **`true`** (passes; does not block).
- Same result holds with the subject restored: `frameGuard(chunk, "Project Grayburn will have full
  production in 2029.")` → **`true`**.
- `adjunctGuard` also passes for the subject-retained claim (`true`) — `dropsFrontedAdjunct` is exempted
  for an UNRELATED reason (its own "some of the segment survived into the claim" carve-out fires because
  "Project"/"Grayburn" happen to appear in both `lead` and the claim; it is not evaluating whether the
  hedge's scope was respected at all).

So BOTH deterministic guards `v.sentenceBacks`/`v.sentenceScore` hoist before ever calling the Entailer
(`frameGuard`, `adjunctGuard` — `api/grounding/support.go:1141-1146`, `:485-491`) pass a claim that flatly
asserts a coordinated, shared-hedge fact the chunk only states as `expected`. This reproduces, on a fresh
fixture, exactly the risk `CONTRACT.md` §5 residual 2 named and left unmeasured at the unit's very first
authoring — now confirmed true of the shipped code, not hypothetical.

**Confirmed NOT reachable through the DEFAULT lexical veto today** (the same discipline the CONTRACT's own
§0c used to drop its IISS candidate row): `ChunkBacksClaim(chunk, "With full production in 2029.")` =
**`false`** (correctly refused) and the subject-retained variant also = `false`. Isolated which mechanism
saves it: `sentenceBacksClaim`'s own condition (3) (order/bigram-adjacency, `admitsBlockRelocation`'s
fallback) fails independently — reusing "full production ... 2029" without "expected to enter trials in
2027" requires excising a 4-token middle span with no reinsertion elsewhere, which `admitsBlockRelocation`
does not recognise as a relocation (nothing to hold the excised block's own position fixed). **This is
redundant protection from an unrelated axis, not evidence `frameGuard` is sound** — the lexical path's own
bigram machinery happens to catch THIS exact phrasing; a differently-worded claim stating the same
coordinated fact without breaking bigram adjacency to the trailing clause would not be caught by it (not
constructed this pass — see Reachability below).

**Why the gate and its mutants missed it.** `CONTRACT.md` §6's owed mutants (items 6-8, authored in the
uncommitted `REVIEW-r305-...md`) revert the split entirely or widen the drop-overlap entirely — both test
"does the mechanism exist at all," neither tests the SHAPE residual 2 itself named: a comma that
coordinates two facts under one hedge rather than bounding two independently-hedged ones. No fixture row in
`CONTRACT.md` (FCB-1 through FCB-6) uses more than two sub-clauses or a coordinating "with"/"and" inside
`rest`; every row is the "hedge in sub-clause A, independent fact in sub-clause B" shape the fix correctly
handles. The residual was NAMED as a risk at FCB-1's authoring and never converted into a fixture at any
amendment since, including this one.

**Reachability/blast radius.** The hoisted `frameGuard`/`adjunctGuard` pair is the ONLY deterministic gate
applied before `v.Entailer.Entails` is consulted (`api/grounding/support.go:1116-1154`,
`:470-493`) — for the LEXICAL entailer (`defaultVeto`, `NewLexicalVeto()`), `Entails` itself re-runs the
same frame check PLUS independent coverage/polarity/order conditions (`sentenceBacksClaim`,
line 2544), which is why this pass's specific phrasing is caught there by accident. For the REAL on-box
NLI entailer (`services/entail.Activate()`/`UseEntailer()` — the backend the standing conductor pin names
as *"the appliance's normal mode,"* composed prose (`L3.8`) leans on harder than a bare claim list) —
`Entails` is the neural model's own semantic judgment with NO bigram/order backstop at all. Whether a real
NLI model's own reasoning independently catches a coordinated-hedge-scope overclaim is **UNMEASURED by this
pass — no on-box model access in this sandbox** (the same restriction prior passes and the current reviewer
round both hit; named as the gap, not assumed either way). The confirmed fact is narrower and still real:
the deterministic guard specifically responsible for this property has a hole, independent of which
Entailer backend is behind it.

**Shape of the fix, as a property, not code.** `frameRestSubclauses`'s comma-split needs a discriminator
between "this comma coordinates a further complement/clause of the SAME hedged predicate" (no subject or
finite verb of its own — a bare PP/complement like `"with full production in 2029"`, or a further listed
item of an enumerated series) and "this comma bounds an independently-hedged, independently-fact-bearing
sub-clause" (FCB-5's own fixture: a participial clause with its own distinct fact). CONTRACT §5 residual 2
already named the general shape ("a simple list... is unmeasured"); this pass supplies the first concrete,
measured instance of it, with the specific mechanism (shared hedge over a coordinated complement) isolated.

## §1 — Finding 2 (named, not filed — residual, matches existing CONTRACT discipline)

While isolating Finding 1, confirmed `dropsFrontedAdjunct`'s own "some of the segment survived" carve-out
(`api/grounding/support.go:2899-2903`) exempts a claim for a reason unrelated to whether a hedge's scope was
respected — any shared token between `lead` and the claim defeats the adjunct check regardless of what
`rest` itself asserts. This is the SAME shape `CONTRACT.md` §0c already named for the dropped IISS
candidate ("a fix that only corrects `frameGuard`'s own scoping cannot flip this row by itself... left as a
pointer, not pre-judged here") — not a fresh mechanism, the inverse direction of the same observation
(where §0c found `adjunctGuard` SAVES a row `frameGuard` alone cannot, this pass found it does NOT save
every row that shares a subject token, which is consistent, not contradictory — `adjunctGuard` is simply
answering a different question than "was the hedge dropped"). Not filed as its own row: it is the mechanism
behind Finding 1's "why adjunctGuard also passed," not an independent defect, and CONTRACT §5 residual 9
already names this general seam as unprescribed, pointed at whoever next widens `adjunctGuard`.

## §1 — `gates/L3.7` re-verification (accepted `3aad4c21a` since pass 219)

Pass 219 found `gates/L3.7`'s own `bootFixtureBinary` (`g_l37_wire_test.go:608`) clones from COMMITTED git
history (`git clone root clone`), never the working tree, and could not complete a real mutant test because
`git commit` itself was blocked in that sandbox. **Re-confirmed this pass, unchanged**: the harness still
clones from HEAD (read directly, line 608 unchanged by the acceptance commit). A real mutation test would
require committing a mutated `verbs.go`/`verbs_gate.go` to a throwaway state for the clone to pick up — and
this sandbox's own tool-approval gate blocks direct `git clone`/`git commit`/`cp` of `.git` invocations when
called as top-level Bash commands (confirmed this pass: `git clone`, `cp -R .git` both required approval
and did not proceed; plain `go test`/`sh scripts/*.sh` invocations did not). **Independently of the sandbox
limitation, `D-42` (OPEN, unruled — `sh scripts/citations.sh --check` still reports `UNROUTED 24META-P5
ops/conductor/DECISIONS-LOG.md:20`, re-confirmed this pass) means `just tripwire`'s commit hook would abort
ANY commit right now anyway** (`scripts/hooks/guard-bash.sh` → `just tripwire` → citation-census
`violations=1` → hard stop), so even an unsandboxed prover could not complete this specific mutation-test
method today. Marked **unreachable-by-prover** again this pass, for a compounded reason (harness
architecture + sandbox + D-42), not re-derived from scratch — citing pass 219's own diagnosis rather than
restating it.

## Cleared this pass (not just skipped)

- `TestGroundingFrameClauseBoundary`/`TestGroundingFrameClauseBoundaryRestSubclause`'s own named fixture
  rows (FCB-1 through FCB-6) were not independently re-run — `REVIEW-r305`'s own by-hand mutant
  apply/revert table was read and is internally consistent with the builder's own REPORT; no reason found
  to distrust either without a fresh run, and re-running them would not have added anything Finding 1
  didn't already supply more directly (a fresh fixture, not the named ones).
- Confirmed the exploit shape is NOT reachable through `ChunkBacksClaim` (the actual deployed default) for
  the specific phrasing measured — see Finding 1's own "Confirmed NOT reachable" paragraph. This is a
  genuine clearance, not a hedge: stated with the mechanism that saves it named, so the next pass does not
  have to re-derive it.

## Probe classes run this pass

1. **Direct tripwire re-execution**, all 5, by exact current test name, `-tags 'gate livegate'` where
   required — the mandatory §3 sweep.
2. **White-box, disposable, in-package execution probe** against newly-shipped product code
   (`api/grounding`, `package grounding`, not `package grounding_test`) — calling unexported functions
   directly to isolate WHICH of several composed guards passes/fails a crafted input, rather than only
   observing the public `ChunkBacksClaim` boolean. This is what let Finding 1 distinguish "the guard this
   CONTRACT is about has a real hole" from "the overall pipeline admits a fabrication" — they are different
   claims, and only the first is confirmed true on real code; only the second is what the default path
   actually ships, and it is confirmed false for the measured phrasing.
3. **Direct reading of a CONTRACT's own NAMED, UNMEASURED residual**, used as the starting hypothesis
   for a fresh fixture rather than re-testing the fixture the CONTRACT itself already measured — the
   residual-2 risk was stated in prose at FCB-1's authoring and never given its own test row through three
   amendments; this pass is the first execution against it.
4. **Mechanism-isolation by elimination** (which of numericGuard/denialGuard/redactionGuard/frameGuard/
   adjunctGuard/order-condition actually blocks a refused verdict) rather than taking a single boolean
   result as sufficient — this is what surfaced that `frameGuard` itself is broken even though the overall
   verdict is currently correct, a distinction a single-call probe would have missed entirely (and would
   have wrongly reported "cleared").
5. **Harness-architecture re-confirmation without re-attempting a blocked method** — read `g_l37_wire_test.go`
   directly to confirm pass 219's finding is unchanged, rather than re-running the same blocked git-clone
   mutation attempt a third time for no new information.

## §4b — not run this pass

Time went entirely to §1-3's execution-based falsification of the two newly-accepted units. Same posture as
pass 219. The standing conductor pin (`L3.7` → `24THREAD-P2` → `24SERVE-P1`/`P2` → `24GROUND-P53`) has not
moved far enough since the last §4b-adjacent pass to justify re-reading `docs/00` fresh this round; flagging
that the gap is now two consecutive prover passes without a §4b sweep, for whichever pass next has the room.

## What this pass could NOT do, named rather than silently absorbed

- A real committed mutant test against `gates/L3.7`'s own harness — blocked by harness architecture (git
  clone from HEAD) compounded by this sandbox's tool-approval gate on `git clone`/`git commit` AND by
  `D-42`'s standing commit-hook block. See above.
- A LIVE instrumented re-run of `gates/L1.3`'s own harness for tripwire #3 — that is `24META-P6`'s own owed
  work, reviewer lane, not re-attempted here per `D-41` bind 2.
- Whether the real on-box NLI entailer independently catches Finding 1's exploit shape — no model access in
  this sandbox. Named as the open half of Finding 1's own reachability paragraph, not assumed either way.

## Housekeeping

`api/grounding/zzprover220_fcb56_listhedge_test.go` created via the Write tool and deleted within this pass,
never committed — `git status --short` clean before and after (confirmed), `CGO_ENABLED=1 go build ./...`
clean. `OPEN-FINDINGS.md` line-count-preserving-append discipline followed (see diff). `sh
scripts/lineage.sh --check` violations=0. `sh scripts/citations.sh --check` violations=1, PRE-EXISTING
(`D-42`, unrelated to this pass's own row, which is correctly routed — confirmed by re-running the census
after appending `24GROUND-P60`, no NEW violation introduced).
