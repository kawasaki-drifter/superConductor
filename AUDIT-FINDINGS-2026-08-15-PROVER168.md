# AUDIT — PROVER PASS 168 (out-of-loop falsifier)

**Pass:** 168, at `8b1ad83dc` (previous pass: 167 at `01c0395ef`; `AUDIT-LOG.md`'s last recorded sha).
**Delta audited:** `01c0395ef..HEAD` — `5f8294fcd` (prover's own pass-167 whole-tree census commit, no unit),
`4b2308487` ("token-efficiency: pin --model sonnet + archive 155 settled findings"), `b88a4b66f` (G-SWS
retired to a documented `t.Skip`), `8b1ad83dc` (gates: r139 — `24GROUND-P22` accepted, `G-NCT` 5/5 mutants
written and RED).
**Method:** `cp -R` to `/tmp/prover168` (git status clean at HEAD, so a plain copy is a faithful tree — the
`git archive` trap pass167 named does not apply here since nothing here clones itself). Probes and the
tripwire re-run happened there; the live tree was touched only by this file, the ledger row and `AUDIT-LOG.md`.
The copy has since been deleted.

---

## §1 — FINDING 1 (HIGH): the ledger archive split desynchronised from the two mechanisms that read it

**Where.** `scripts/citations.sh:92` (`ledger="${root}/OPEN-FINDINGS.md"` — one hard-coded path) ×
`gates/D0/g09_finding_routing_test.go:45` (`const ledgerFileName = "OPEN-FINDINGS.md"` — the same hard-coded
path, independently) × `4b2308487` (`OPEN-FINDINGS.md: split 155 settled rows … into
OPEN-FINDINGS-ARCHIVE.md`) — the commit that moved rows out from under both.

**The property claimed.** `gates/citation-routing/CONTRACT.md` §1 (quoted in `24LEDGER-P2`'s finding, still
live): *a citation of a finding id that has no ledger row is legitimate exactly when it is DECLARED
PROSPECTIVE at the site that makes it.* `gates/D0/CONTRACT.md`'s `G0.9` claims the same property independently
— two mechanisms built NOT to trust each other, by design (`REVIEW-r133`'s reasoning, restated in
`24LEDGER-P2`: *"THE CENSUS refusing what G0.9 admits is the census doing its job"*).

**The effect measured.** Both mechanisms answer FALSE for a citation this loop itself wrote, over ordinary
prose, no adversary, at HEAD:

```
$ sh scripts/citations.sh --check
CENSUS: cited=284 resolving=137 declared=0 violations=5807
error: recipe `citations` failed with exit code 1

$ go test ./gates/D0/ -run TestG09_CitedFindingIdsHaveLedgerRows -v
--- FAIL: TestG09_CitedFindingIdsHaveLedgerRows (0.34s)
`24TRIP-P8` cited in OPEN-FINDINGS-ARCHIVE.md, REPORT-frontier-dry-ad36030.md, REVIEW-24TRIP-P10.md, …
`24TRIP-P9` cited in OPEN-FINDINGS-ARCHIVE.md, REPORT-COMPLETION.md, REVIEW-24TRIP-P10.md, …
`24WAL-P1`  cited in FLIP-WORKSHEET-2026-07-28.md, OPEN-FINDINGS-ARCHIVE.md
`24ZERO-P2` cited in OPEN-FINDINGS-ARCHIVE.md, 45 other sites …
`24ZERO-P3` cited in OPEN-FINDINGS-ARCHIVE.md, 41 other sites …
```

**Bypassing `just tripwire`'s citation-gate abort (in the disposable `/tmp` copy only — a one-line override,
never committed) to see past it:** the deterministic block's OWN line for this reds too —

```
finding-routing-integrity (24LEDGER-P1 meta-gate) -> ./gates/D0/ TestG09_CitedFindingIdsHaveLedgerRows
  [g09-cite-a-finding-with-no-row]  RED (go test exit 1)
```

— and `just tripwire` therefore exits 1 at HEAD, `det=1`, for a reason that has nothing to do with the 5
product tripwires §3 is about (all 5 are separately confirmed GREEN below). `just gates` is also affected: `-c`
`gates/D0/` is in `./gates/...` and `TestG09…` fails there too, one more FAIL added on top of pass 167's
whole-tree `47 FAIL / 85 ok` (`5f8294fcd`, itself recorded BEFORE this regression landed).

**Root cause, exact.** `4b2308487` moved 155 rows with `Status` ∈ {CLOSED, RESOLVED, SUPERSEDED,
RETIRED-MOOT} out of `OPEN-FINDINGS.md` into a new `OPEN-FINDINGS-ARCHIVE.md`. Both row-lookup mechanisms —
`scripts/citations.sh`'s awk (`ledger="${root}/OPEN-FINDINGS.md"`) and `gates/D0`'s Go parser
(`ledgerFileName = "OPEN-FINDINGS.md"`) — read exactly one file, chosen independently, and neither was told
about the second one. A citation anywhere in the tree naming one of the 155 archived ids — and the tree is
FULL of them: every accepted unit's own `REPORT-*`/`REVIEW-*` cites the finding it closed — now resolves
against a ledger that no longer carries the row. The row still exists; it moved. The census does not know that
"moved" and "deleted" are different verdicts, because it was never told there are now two files.

**Blast radius, measured.** `violations=5807` over `cited=284` distinct ids, of which only `137` still
resolve. That is not confined to the 155 newly-archived ids — the multiplier is every SITE that ever cited one
of them, across the entire git history's worth of `REPORT-*.md`/`REVIEW-*.md`/`TODO-*.md`/`gates/*/CONTRACT.md`
prose, which this project does not delete. It is a governance-integrity regression, not a product-safety one:
nothing here reaches a served answer, an operator surface, or any of the 5 tripwires — but it is exactly the
class of thing `24LEDGER-P1` (the unit that FIRST built `G0.9`) was filed to prevent: *"an id with no row is
in no lane: no reviewer picks it up, no builder is blocked by it, the operator never adjudicates it."* Every
one of the 155 now-archived findings' historical citation sites is, mechanically, in exactly that state again,
and — because `PROSPECTIVE:` declarations are keyed to a NUMBER, not to "is this row live" — any future
citation of one of the 155 (a reviewer writing "see the fix for `24ZERO-P2`" in a new file) will ALSO red both
gates, forever, until this is fixed. The regression is not a one-time cost; it is now the tree's steady state.

**Why the gate and the archiving commit both missed it — and why `4b2308487`'s own verification could not have
caught it.** The commit's message states its verification precisely: *"0 open rows archived, 0 closed left
behind, all 85 OPEN + 27 RULED-OPEN preserved."* That is a census of `OPEN-FINDINGS.md`'s OWN row set —
correct, and answers "did I move the right 155 rows." It does not and cannot answer "does anything else in the
tree assume all N rows live in one file," because that assumption is not written down anywhere the archiving
change could have read it — it is implicit in two independent hard-coded constants three months and several
authors apart (`scripts/citations.sh` from `24TRIP-P20`, `gates/D0/g09…` older still). Neither script was
touched by `4b2308487`, so neither was in its diff, so neither was in its reviewer's or its own attention.
**A split that is locally correct (the row set partitions cleanly) can still break a global invariant (there is
exactly one file that answers "does this id have a row") that nothing states as an invariant until it is
gated** — the same shape as `24GROUND-P12` (a correct function on the wrong path) and `24LEDGER-P2` (a correct
row, wrong uniqueness), one level up: this time the defect is not in a check, it is in what the check reads.

**FIX SHAPE (property, not code, per this role's mandate).** *Every mechanism that answers "does finding id X
have a ledger row" must consult the SAME closed set of files, and that set must be declared in one place both
mechanisms read* — the file-list equivalent of the "one home" argument `services/agent/backing.go`'s own
header already makes for the grounding veto. Concretely for the reviewer to gate: either (a) both lookups
additionally read `OPEN-FINDINGS-ARCHIVE.md` (a row is a row regardless of which file currently holds it — the
simplest fix, and it matches operator intent: archiving was about READER token cost, not about un-routing
anything), or (b) a single shared manifest (`ledgerFiles = ["OPEN-FINDINGS.md", "OPEN-FINDINGS-ARCHIVE.md"]`)
both `scripts/citations.sh` and `gates/D0/g09_finding_routing_test.go` derive from, so a THIRD ledger file
someday cannot repeat this by the same mechanism. Gateable today: plant a row in
`OPEN-FINDINGS-ARCHIVE.md` only, cite its id from an ordinary file, assert both mechanisms resolve it —
mutant *"read only `OPEN-FINDINGS.md`"* → RED, which is the fix precisely reverted.

**Filed as `24LEDGER-P3`** (the `24LEDGER-P1`/`P2` family — routing-integrity mechanics — continues; this is
not `24TRIP-P20`/`P21` territory, those are about the DECLARATION form, not the ledger's file count).

---

## §2 — FINDING 2 (MEDIUM, escalates pass 167 §2 C1a from CLEARED to FILED)

**Where.** `api/grounding/support.go:888` (`negationCount`, ASCII-only `n't` suffix + membership test) ×
`:183` (*"A single-token claim has no bigram [check]"*) × `api/prompts/prompts.go:74-81` (the `ask` prompt:
*"State each factual claim separately … Draw a claim as `measured` only when it is taken from a cited corpus
chunk"* — no minimum length, no minimum content-token count) × `cmd/scd/verbs.go:86` (`p.Text` parsed straight
from the model's own JSON, no Go-side re-splitting) × `services/agent/backing.go:96,146` (the served door,
gated exactly on `Class == Measured`).

**The property claimed.** Pass 167 §2 C1a recorded, but explicitly did NOT file: *"`chunk="The interlock
isn't armed." ⊢ claim="armed"` is ADMITTED … I am not filing this: the witness requires a one-content-token
claim, which is not a shape the answer turn produces, and I did not reach it from any multi-token claim."*
That is a reachability judgement, and pass 167 did not trace it — it inferred non-reachability from not having
personally constructed a multi-token witness.

**The effect measured — reachability traced, not asserted.** `api/prompts/prompts.go`'s `ask` prompt instructs
the model to *"State each factual claim separately"* with no floor on a claim's length, and `cmd/scd/verbs.go`
parses each claim's `Text` directly from the model's own JSON — the MODEL decides claim granularity, not a
Go-side sentence splitter with a minimum-content floor. `contentTokens` drops stopwords (`is`, `the`, `it`,
…), so a claim does not have to be a bare single word to reduce to ONE content token — an ordinary,
grammatically complete short sentence does too:

```
chunk := "The interlock isn’t armed."   // U+2019, the PDF/Word-origin apostrophe pass 167 C1 named
ChunkBacksClaim(chunk, "armed")          = true
ChunkBacksClaim(chunk, "Armed.")         = true
ChunkBacksClaim(chunk, "It is armed.")   = true   // ordinary English, not a contrived bare word
ChunkBacksClaim(chunk, "the interlock isn't armed.")   // ASCII twin
ChunkBacksClaim("The interlock isn't armed.", "armed") = false   // ASCII control: correctly refused
ChunkBacksClaim(chunk, "the interlock armed") = false             // multi-bigram control: still defended
```

`"It is armed."` is the load-bearing result: it is not the hand-picked single-word witness pass 167 declined
to file, it is the direct, natural short answer to a yes/no factual question ("Is the interlock armed?"),
exactly the shape `docs/07`'s `/v1/ask` verb exists to serve, and it reduces to the single content token
`armed` for the same structural reason the bare word does — `contentTokens` was built to drop function words,
and a claim consisting of nothing else is not a hypothetical.

**Why the gate and the fix's own defence both miss it.** `negationCount`'s ASCII `n't`-suffix check does not
recognise `isn’t` (U+2019), so the corrupted marker becomes a CONTENT token instead of a negation marker
(pass 167 C1's finding, re-confirmed here, unchanged). For a MULTI-token claim that content token sits between
the claim's real content words in the chunk's token stream and breaks condition (3)'s bigram-adjacency check —
the defence pass 167 measured, 5 of 6 rows. But condition (3) is SKIPPED ENTIRELY for a claim with fewer than
two content tokens (`support.go:183`, by the file's own comment, unchanged since 167). A one-content-token
claim has no bigram for the corrupted marker to break, so the ONE defence this fix's own tokeniser offers
against its ASCII-only encoding gap does not fire for exactly the class of claim the `ask` prompt's design
produces most often — short, direct, factual answers.

**Reach / blast radius.** Gated on `Class == Measured` at `services/agent/backing.go:146`, the same served
call site pass 167 C2 already traced end-to-end (`keptCitations` → `AssembleAnswer`/`AssembleReport`). No new
seam is needed — this is the SAME veto, at the SAME door, on a claim shape the prompt already asks the model
to produce. Not measured this pass and left as a hole: whether Docling's actual PDF/DOCX extraction preserves
U+2019 (pass 167 asserted "a PDF/Word-origin corpus carries U+2019 overwhelmingly" without a citation to
Docling's own behaviour, and no Docling install was available to this pass to confirm against a real
document) — the code-level mechanism is measured; the corpus-encoding premise is inherited from 167,
unconfirmed twice now.

**FIX SHAPE.** Two independent properties, either alone closes the gap: (1) `negationCount` should recognise
the Unicode right single quotation mark (U+2019) as a contraction apostrophe alongside ASCII `'` — a narrow,
named, non-lexical fix (unlike the retired lexical-veto axis, this is normalising ONE typographic variant of
the SAME token, not adding meaning). (2) Condition (3)'s bigram check should not be the only structural
defence against a corrupted single-token content match — a claim with fewer than two content tokens could
instead require EXACT WHOLE-TOKEN membership against a chunk sentence's content-token SET at the position
implied, or (cheaper) `sentenceBacksClaim` could refuse when the claim's sole content token is immediately
ADJACENT (in the chunk's raw field stream, not just its content-filtered one) to an UNRECOGNISED token that
itself resembles a marker-bearing word (starts with a recognised negation-marker prefix and ends in a
non-alphanumeric suffix) — named as a property for the reviewer, not proposed as code.

---

## §3 — TRIPWIRES: all 5 confirmed by RUN this pass, independent of §1's regression

The `just tripwire` WRAPPER exits 1 at HEAD (§1), but the 5 properties themselves are unaffected — each proven
by direct execution, bypassing only the ledger-integrity lines (§1) which are not among the 5:

| # | tripwire | this pass |
|---|---|---|
| 1 | the seal fails closed | `seal-persistent-custody-decision`/`-fails-closed`/`-loader-fails-closed` GREEN (1/1, 3/3, 2/2 EXECUTED) — deterministic block. EPHEMERAL SE twins: `UNREACHABLE-THIS-ROUND` (screen locked), a SKIP is not a pass, unchanged from prior passes. |
| 2 | the sandbox denies network | `go test -tags 'gate livegate' -count=1 -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → **PASS, 0.09s** |
| 3 | provenance never launders | `go test -tags 'gate livegate' -count=1 -run TestG13e ./gates/L1.3/` → **PASS, 1.58s** (LIVE tier half); `provenance-never-launders` (computed-only half) GREEN in the deterministic block |
| 4 | the record is append-only | `record-append-only (surface)` + `(EFFECT)` + `record-tamper-EVIDENT (DDL)` all GREEN (1/1, 1/1, 5/5 EXECUTED) |
| 5 | no unauthenticated file read on the loopback API | `no-unauthenticated-file-read` GREEN (1/1 EXECUTED, `TestGStoreI_TraversalTagFailsClosed`) |

All measured in the disposable `/tmp` copy (tripwires 2/3 also independently re-run standalone, matching the
deterministic-block figures). Same as pass 167: #2 and #3 are printed as "unreachable-per-round" by the
target's own labelling but are green by direct RUN — sixth consecutive pass this has been true, a further data
point for the standing `24META-P2` question about that label, nothing re-filed.

---

## §4 — CLEARED / carried forward, not re-argued

- Pass 167's C2 (monotonicity of `24GROUND-P22` at the served door), C3 (`backing.backs` fail-closed), C4
  (markdown table over-refusal) — re-read, not re-measured, no change since 167 and none plausible from the
  intervening commits (none touch `api/grounding` or `services/agent`).
- `G-NCT`'s own claimed certification (`8b1ad83dc`'s message: 5/5 RED, `--apply-all` green, two rotted mutants
  re-authored) — spot-read, not independently re-run this pass; the effort this pass went to §1 (a regression
  the standing gates do not name) and §2 (tracing a reachability question 167 left open) rather than
  re-verifying a claim the accepting commit already measured and stated as measured.
- `G-SWS`'s `t.Skip` retirement (`b88a4b66f`) — read, not probed: it converts a properly-documented, already
  RED-by-design standing FAIL into a declared SKIP, and does not itself claim anything is fixed. Not a
  camouflage candidate in the shape `24TRIP-P16`/`P17` found (those were a gate reporting green over a
  regressed effect; this reports SKIP over an unchanged, still-open deferral) — but flagged here because it is
  the same MECHANISM class prover passes should watch: a `t.Skip` is invisible to `go test`'s pass/fail count
  the way `24TRIP-P16`'s camouflaged RED was invisible to `just gates`'s aggregate. Worth a future pass
  confirming no OTHER consumer (a coverage percentage, a "N gates green" dashboard line) counts SKIP as PASS
  for this unit specifically — not done this pass, named as a gap.

---

## §5 — WHAT I GOT WRONG / CORRECTED MID-PASS

Constructed `TestProver168_TrailingCorruptedNegation_MultiTokenClaim` from a hand-trace expecting ADMIT (a
multi-clause chunk with the corrupted negation trailing, away from the claim's bigram) — ran it, got REFUSE,
because the claim's two content tokens (`interlock`, `armed`) were adjacent in the chunk's own content-token
stream regardless of where the corruption sat, so condition (3) passed on ITS OWN MERITS (this really is a
valid partial-sentence projection) rather than being defeated by the encoding gap. Recorded as a wrong hand
trace caught by running it, not built into §2's claim — the same discipline pass 167 §5 named for itself.

---

## §6 — PROBE CLASSES RUN THIS PASS

(1) ⭐ **re-run the standing tripwire wrapper on the delta before probing anything new** — this is how §1 was
found: not a targeted probe, the ordinary per-pass tripwire re-verification catching a regression outside its
own 5-item scope. (2) ⭐ **trace a PRIOR pass's "not filed, not reachable" judgement instead of re-deriving the
underlying mechanism** — pass 167 measured the encoding gap and declined to file on a reachability guess; this
pass answered the guess by reading the prompt text and the claim-parsing path instead of asserting either way.
(3) drive the real served-prompt text (`api/prompts/prompts.go`), not an assumption about what the model is
asked to produce. (4) two independent hard-coded-constant readers of one logical resource, diffed against a
commit that changed the resource's shape without touching either reader — a general shape, not specific to
ledgers, worth re-applying wherever two files independently hard-code a path into a THIRD file. (5) bypass a
wrapper's own abort (disposable copy only) to learn whether the properties gated *underneath* it still hold,
so a broken wrapper does not blind the pass to everything behind it. (6) tripwire re-execution, 6/6 this
family, both directly and via the deterministic block.

**NOT RUN (gap named, not closed):** no live Docling extraction to confirm the U+2019 corpus-encoding premise
(inherited from 167, still unconfirmed); `G-NCT`'s 5 mutants not independently re-run (§4); whether any
dashboard/coverage consumer treats `G-SWS`'s new `t.Skip` as a pass (§4); no injection probe beyond the
negation-encoding axis (the standing gap named every pass since 163 continues — this pass's injection-shaped
work was reachability tracing of an EXISTING encoding gap, not a new injection surface).
