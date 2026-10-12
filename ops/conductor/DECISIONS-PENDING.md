# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

(No items open — D-30 ruled 2026-10-12, see DECISIONS-LOG.md.)

<details>
<summary>D-30 — closed, text preserved for the record</summary>

### D-30 — `cmd/scd/verbs.go`'s `servedOnly()` (B7, `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`) strips every `class=ungrounded` claim's TEXT from the served wire; `gates/grounding-projection`'s `G-PRJ-w` and `gates/grounding-frame-class`'s `G-FRC-w` (both accepted BEFORE B7 landed) require exactly the opposite for a downgraded frame-strip claim. Both are RED on HEAD, unmutated, right now. Which invariant yields?

Measured directly (`go test -tags gate -run 'TestGroundingProjection/GPRJw'`/`'TestGroundingFrameClass/GFRCw'`,
both FAIL on HEAD with no mutation applied — not a mutant-rot finding, filed separately as `24CONF-P34`):
`servedOnly` (`cmd/scd/verbs.go:281`, `class == string(envelope.Measured)` or drop) removes the G-PRJ/G-FRC
frame-stripped witness claim from `Claims[]` entirely once it is correctly downgraded to `ungrounded` — the
witness never reaches the operator, not even as a labelled-ungrounded line. `G-PRJ-w`'s own CONTRACT §2
("downgrade, never delete, never refuse... the witness must still reach the operator AS TEXT") and
`G-FRC-w`'s identical §2 clause were both frozen and accepted (r126/r128, 2026-08-14) BEFORE B7 landed
(2026-09-10, per `servedOnly`'s own doc comment citing the rifle glass-drill FAIL — a VERIFIER-refused
sentence displayed as if it were the answer). Nobody re-ran `gates/grounding-projection`/`grounding-frame-class`
against B7's change; `24CONF-P33` found the mutant-file half of this general class (anchors rotting) but its
`--verify-applies` sweep does not run the gates themselves, so it could not see that these two are actually
FAILING, not merely uncertified.

Both properties are real and both cite `docs/00`: anti-laundering (a refused claim's drafted text must not
ride in the one array rendered as the answer — the exact incident B7 fixed) versus anti-refusal (a claim
must never be dropped, only downgraded, text intact — `docs/00` §2, `docs/01` §7's over-refusal wall). They
cannot both hold for the SAME claim on the SAME field as currently specified. This is a scope/policy
collision between two already-accepted invariants, not a bug either lane can unilaterally pick a side on.

**Options:**
1. Narrow `servedOnly`'s B7 claim (`verifier-refused, model-asserted, no citation ever offered`) and give a
   downgraded-but-ATTEMPTED claim (one that WAS cited, then refused by the veto/frame rule) a different,
   still-visible disposition on the wire — e.g. extend L3.8's X8 `unverified`-state handling (already built
   for the SPAN layer, `services/agent/explain.go`) down to the base `Claims[]` field, or add a field
   `servedOnly` does not strip. Reopens B7's own CONTRACT/REVIEW record with a recorded reason
   (`docs/03-METHOD.md` "never weaken a gate... fix it and record why").
2. Amend `gates/grounding-projection`/`grounding-frame-class`'s CONTRACT §2 to accept COUNT-only visibility
   for a downgraded claim (matching B7), i.e. the anti-refusal floor is satisfied by `refused_claims`
   incrementing, not by the claim's text appearing — reframes what "never dropped" means for this unit,
   same shape as `23F2`'s historical class-closure reframes elsewhere in this ledger.
3. Keep both as-is and accept `G-PRJ-w`/`G-FRC-w` as permanently RED / DEFERRED-with-reason until option 1
   or 2 is chosen — i.e. explicitly un-accept these two arms rather than leave their gate green-by-skip.

**Recommendation:** option 1. B7's own stated target (`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`'s glass-drill
FAIL) was a MODEL-ASSERTED, never-cited sentence riding along as if answered — not a claim that DID carry a
citation and was downgraded only because the veto refused the frame it was wrapped in. `L3.8`'s X8 already
drew exactly this line at the span layer (`SpanUnverified`: "resolved but refused... carrying the ATTEMPTED
claim's own words... never measured, never dropped") for the identical reason; extending the same
distinction to `Claims[]` closes the gap B7 opened without reopening B7's own fix. But this changes a
wire-visible field two already-accepted gates assert against, so it is not the reviewer's to pick alone.

**Proposer:** reviewer, 2026-10-12.

</details>

(D-30 ruled 2026-10-12 — the substance of option 1 adopted, corrected to route through the `docs/07`
prepared-diff channel `D-15` already established for wire-shape growth rather than built directly by the
reviewer; option 2 rejected outright on `24CONF-P35`'s own permanent-vacuity finding; option 3 retained
only as the honest interim state. Blast radius corrected to three arms (`G-PRJ-w`, `G-PRJ-a`, `G-FRC-w`)
per `24CONF-P35` — see DECISIONS-LOG.md)

<details>
<summary>D-29 — closed, text preserved for the record</summary>

### D-29 — gates/L3.8 X10(f)/(j)'s frozen honest-merge canary text cannot certify under the LEXICAL veto the gate's own harness actually exercises (no entailer active); should the harness activate the NLI entailer, or should CONTRACT.md's §2a frozen reply change?

`gates/L3.8/CONTRACT.md` §2a froze the scripted composer canary's "clean case" reply, including the exact
honest-merge sentence `l38HonestMergeText` ("The appliance, once provisioned, serves only over loopback
and operates fully air-gapped."), with a note that this text was "measured directly against the real
on-box entailer (`grounding.ChunkBacksClaim`, activated with `ops/24RETR-P19-evidence/loadout-entail.json`'s
pins)" and certifies (`backed=true`).

Measured, this session, in the SAME execution shape `gates/L3.8/harness_l38_test.go`'s `l38Boot` actually
drives (`just run` under `SCD_BUILD_TAGS=gate`, no `SC_LOADOUT`, no `SC_ENTAIL_*`): `cmd/scd/main.go`'s
`activateEntail()` only wires the NLI specialist from a signed loadout's entail block or from
`SC_ENTAIL_BIN`/`SC_ENTAIL_ORT_LIB`/`SC_ENTAIL_MODEL`/`SC_ENTAIL_TOKENIZER`; neither is ever set by
`l38Boot`, by `run.sh`, or by the `justfile`, so `activateEntail()` returns immediately and the LEXICAL
veto (`api/grounding/support.go`'s `ChunkBacksClaim`/`ChunkBacksClaimWithFallbackDocScoped`) governs every
`backing.backs` call the gate's real `/v1/ask` round trip makes — confirmed directly: `os.Getenv` for all
four `SC_ENTAIL_*` names returns `""` in this session's shell, and calling
`ChunkBacksClaimWithFallbackDocScoped(fixture-known-1's text, "", "", l38HonestMergeText)` returns
`backed=false`. The cause is `support.go`'s own condition (3) (bigram/adjacency order check, the rule that
catches an INVERTED relation): the honest-merge text reorders `fixture-known-1`'s own two clauses
(`"...operates fully air-gapped and serves only over loopback."` → `"...serves only over loopback and
operates fully air-gapped."`), which breaks enough of the chunk's own adjacent-token pairs that
`admitsBlockRelocation`'s single-contiguous-block exception does not cover it either (two clauses swap,
not one block relocated) — so the lexical veto refuses ANY honest reordering of this pair, by design (it
exists specifically to catch reorderings), while a literal CONCATENATION of the same two texts WOULD pass
(no broken bigram at the seam) but is exactly what X10(f)'s own check forbids ("not the concatenation of
any claims' texts") and what its own acceptance mutant names as the thing that must turn it RED. So no
text is both (a) not-a-concatenation and (b) lexical-veto-admissible for this same-passage pair, which
means X10(f) cannot be satisfied by ANY correct composer implementation under the environment the gate
itself drives — not a defect in the composer, in `backing.backs`'s wiring, or in the per-sentence-veto
mechanism, all built per `docs/design/L3.8-explainer.md` X10 MECHANISM item 2 exactly as specified. The
bait sentence (X10g) and the garbage-tag case (X10h) are unaffected — both are refused/discarded for
reasons the lexical veto (content-coverage, tag-validity) already handles without any entailer, confirmed
green. X10a and X10j fail as a DIRECT, documented consequence of the same root cause (X10a's own
cardinality check and X10j's own canary-leak check both read the SAME "did composition happen"
observable, which is false here only because X10f's one mergeable pair never certifies).

**Options:**
1. The gate harness (`gates/L3.8/harness_l38_test.go`'s `l38Boot`) is amended (reviewer lane) to activate
   the NLI entailer at boot — e.g. setting `SC_ENTAIL_BIN`/etc. in the clone's env from a fixed, checked-in
   or operator-provisioned artifact path — so the gate's own round trip matches what the reviewer's
   probe measured. Risk: ties a CONTRACT.md §0-declared "No real Ollama needed... not generation quality"
   unit to a resident, box-specific NLI artifact set (`/opt/homebrew/var/sc-entail/...`), which is not
   portable and is exactly the kind of LIVE dependency §0 says this unit's gates do not need.
2. CONTRACT.md §2a's frozen honest-merge reply text is amended (reviewer lane) to a rewording that the
   LEXICAL veto's own rules (coverage, polarity, bigram-order-with-block-relocation, frame) can certify —
   e.g. a single relocated contiguous block rather than a two-clause swap — while still not being a literal
   concatenation. Needs a reviewer-measured candidate; this builder does not author gate text.
3. Accept that X10(a)/(f)/(j) are NOT satisfiable by this fixture under the lexical-only veto and park them
   as a recorded, lexical-veto-scoped limitation — X10(b)/(c)/(d)/(e)/(g)/(h)/(i) accepted now, X10(a)/(f)/(j)
   reopened once either the box's standing NLI entailer is wired into the gate tier generally (a larger,
   likely HIGH-severity cross-unit question — every other `gates/grounding-*` unit's own "measured under
   today's veto" comments would need the same re-check CONTRACT.md §2a's own "X10 fixture note" already
   found stale once for the floor-witness claims) or a certifiable reword is found.

**Recommendation:** option 3, narrowly, with option 1 as the real fix once scoped: this builder's own
measurement is that the gate's PREMISE (an NLI entailer backs this exact reordering) does not hold in the
environment the gate itself runs in, which is the same shape of defect `REVIEW-r249` itself found and
fixed in X10b days ago ("this gate could not be satisfied by correct code, measured, not assumed") — except
here the fix is not a filter correction inside one test file, it is a choice about whether this UNIT's
gates get to assume the NLI entailer is resident, which is an operator-tier environment question, not a
reviewer-pen correction.

**Proposer:** builder, 2026-10-11.

</details>

(D-29 ruled 2026-10-11 — option 1 adopted, AGAINST the proposer's own recommendation (option 3): the
reviewer lane wires `l38Boot` to activate the real NLI entailer from `ops/24RETR-P19-evidence/
loadout-entail.json`'s already-hash-pinned artifact paths, rather than parking X10a/f/j as unsatisfiable
or rewording the frozen canary text. CONTRACT.md §2a's own authoring-time numbers (the honest-merge
`backed=true`, the four-claim count) were already measured against this exact real-entailer environment
— the harness not activating it is the gap, not a design choice §0's "No real Ollama needed" covers (that
sentence scopes the DRAFTING model, not the entailment veto). A real portability cost is accepted, not
hidden: this one package now needs a resident NLI artifact set, unlike the rest of `gates/`; the broader
"should the whole `gates/grounding-*` tier assume NLI" question is explicitly left open, not decided here
— see DECISIONS-LOG.md)

(D-28 ruled 2026-10-11 — a refined option 2 adopted, AGAINST the proposer's own recommendation (option
3): the harness seeds the fixture rows directly into the sqlite file by raw SQL before/alongside boot —
mirroring `ingestion/corpus.py`'s own insert, done while "the system is not serving" exactly as
`store.go`'s own doc already describes — rather than adding any new insert method to `knowledge.Store`
under any build tag. This avoids extending `docs/08 §3`'s reviewer-authored, component-scoped
`ModelProvider` carve-out to a second, structurally different component (the store `docs/01 §8`'s
read-only invariant protects against sandboxed generated code) without a dedicated decision — unneeded,
since a fully in-delegation alternative exists that never raises the question. Also avoids literal
option 2's problem (a real `--corpus`/`SC_LIVE=1` ingest, which would wrongly promote X4 out of
CONTRACT §0's scripted-fixture tier). Bound to the reviewer lane: implement in
`gates/L3.8/harness_l38_test.go`. `knowledge.Store`'s exported surface is untouched — see
DECISIONS-LOG.md)

(D-27 ruled 2026-09-25 — option 3 adopted, AGAINST the proposer's own recommendation (option 1): a
fully in-delegation path exists and does not need to park on "access only the operator has" — the
gate's own CONTRACT §0 already names generator-side exclusion as an acceptable fix, and `eval/
phase2_corpus_pairs.py` already runs successfully against the reachable `HOLE-1`-rebuilt `CORPUS_DB`
with no `D-26`-shaped tooling gap. Builder regenerates a corrected sample (excluding the 8 eval-case
chunk ids) under a path OUTSIDE any `*-evidence/` directory; the contaminated `ops/24RETR-P21-evidence/
phase2-corpus-pairs-sample4000.txt` is NOT edited or deleted, staying an honest record of the leaked
run; reviewer lane repoints `gates/retrieval-corpus-disjointness`'s CONTRACT/test at the new artefact
and re-verifies `G-RCD-a` green. Option 1 rejected: hand-editing frozen evidence to green a red gate is
the exact failure `guard-paths.sh`'s own message names ("falsifies the record"), not merely a wall to
route around via the operator's hand, and no operator access was actually needed once checked. Option 2
foreclosed (tool-permission grant, not a docs/ call). Option 4 rejected (never stall). `24RETR-P25`
stays OPEN pending both binds landing — see DECISIONS-LOG.md)

(D-26 ruled/split 2026-09-25 — option 4 REJECTED (never stall); option 3 REJECTED, D-25 not reopened (the
tooling gap is an execution fact, not new grounds against D-25's process reasoning); the tooling-bootstrap
choice (options 1/2) PARKED to `AWAITING-OPERATOR.md` under this id, recommending option 1 — same "access
only the operator has" shape as `D-7`/`D-22` Part B/`D-24`; the named-but-unresolved student-architecture
question RULED, delegated to the builder lane as ordinary build-phase judgement, bound by the full-lineage
invariant (the distilled student is a trust-path component, so its base checkpoint's own backbone/teacher
lineage must be sighted clean before fine-tuning spend) and a recording obligation in
`TODO-24RETR-P21-builder.md` — the bake-off's own closing note (`eval/verifier-bakeoff/BAKEOFF-RESULTS.md`,
"Phase 1 has no shippable candidate") confirms no bake-off candidate is a pre-validated base to default to
— see DECISIONS-LOG.md)

(D-25 ruled 2026-09-24 — option 2 adopted (a new corpus-scale claim-generation pipeline over
`corpus-deploy-flat` in full), the proposer's own tentative recommendation, independently re-weighed rather
than defaulted to; option 4's concern checked and found not to hold — `corpus-deploy-flat` is already the
standing real corpus every prior leg of this campaign used, so "the whole corpus" names nothing hidden.
Five bindings: (1) full-corpus scope, no subset without a reason; (2) the false/negative arm MUST reuse the
existing, already-gated `perturb_classes()` rather than a forked generator, same shared-generator discipline
as `D-22`; (3) the `retrieval_text`-never-a-premise invariant enforced BY the script, not trusted to caller
discipline; (4) per-row JSONL persistence from the first run, closing the folded-in sub-finding; (5) no new
`gates/` unit for the generation pipeline itself (matching this campaign's other one-off `eval/` harnesses),
but the already-standing requirement that the eventual model swap into `services/entail`/`cmd/scd-entail`
needs its own gated unit is restated, not relaxed. The illustrative "30-80k pairs" figure is NOT bound as a
target — traced to a chat-lane reviewer note never adopted as a spec by `D-4`'s ratification — the builder
measures real corpus-walk yield and reports it. A short pointer note appended to the `24RETR-P21`
OPEN-FINDINGS row — see DECISIONS-LOG.md)

(D-24 parked 2026-09-23 to `AWAITING-OPERATOR.md`, recommending option 1 (operator runs the one `git reset`
command interactively) as the immediate unblock. Option 2 (widen `.claude/settings.json`'s allow-list as a
standing fix) NOT ruled either way — independently reproduced the same permission-layer refusal a fourth
time, then re-derived `D-7`'s own precedent that a tool's permission grants are "the harness's consent
model, not a docs/ authorization I can issue by ruling," so option 2 is left for the operator's own word,
not decided or deferred as a bound task — see DECISIONS-LOG.md)

(D-23 ruled 2026-09-23 — the priority question ruled MOOT: the builder lane independently landed the real
fix same-round, before this ruling was written (`38e4158d6`, `set -m` before the backgrounding line),
independently re-verified green (`TestGEV7_SurvivesGroupKill` now PASSES). The docs/00 prepared-diff
question ruled to APPLY (same shape as `D-20`/EV2, re-derived independently, option 3 rejected); staged at
`ops/conductor/prepared-diffs/D-23-docs00-eval-runner-ev7-correction.md`, awaiting the operator's apply,
no separate `AWAITING-OPERATOR.md` row added (matches `D-20`'s own precedent). `24EVAL-P3` stays OPEN in
OPEN-FINDINGS.md — green tests are not acceptance; the reviewer's mutant pass against the new mechanism is
still owed — see DECISIONS-LOG.md)

(D-22 ruled 2026-09-23 — SPLIT verdict. Part A (RULED): the proposer's option 3 adopted for its unblocked
half — reviewer lane widens the shared `perturb()` negative-generator (decrease branch + a non-numeric
substitution class) now, gate-first with a recorded mutant, in parallel with Part B, before the `HOLE-1`
live pipeline re-runs it. Part B (PARKED to `AWAITING-OPERATOR.md`, same id): the sandbox-exception /
operator-run request (options 1/2) for the actual `corpus-p19-copy.db` rebuild — same shape as `D-7`, no
`docs/` grounds to prefer 1 over 2, recommending option 1 sequenced after Part A lands. Option 4 NOT
adopted — `D-18` stands, not reopened, no new grounds supplied — see DECISIONS-LOG.md)

(D-21 ruled 2026-09-23 — option 1 adopted, the proposer's recommendation, independently re-weighed and
executed directly: `ops/CONDUCTOR-RUNBOOK.md`'s "Interactive use without the driver" section corrected in
place to state that Agent-tool subagent delegation is not a substitute for a true `conduct.sh`-spawned
process for any `guard-paths.sh` role-scoped write. Option 2 (derive role from `subagent_type`) REJECTED
outright, not deferred — a caller-supplied persona label is not a verified identity and trusting it would
turn the rail's fail-closed defect into a fail-open bypass of the exact shape `D-19` exists to prevent —
see DECISIONS-LOG.md)

(D-20 ruled 2026-09-23, landed in DECISIONS-LOG.md 2026-09-23 by a correctly-labelled adjudicator session
(this one) — option 3 adopted, the proposer's own tentative recommendation, independently re-weighed
rather than defaulted to: `gates/eval-runner/CONTRACT.md` §3 and `docs/design/eval-runner.md` corrected in
place (reviewer-owned, not constitution, not `gates/**`-write-denied to reviewer) from "mechanically
impossible" to the true, narrower claim — EV2 proves the input set was committed at HEAD before grading,
not that the committing actor/session differs from the grading one. `docs/00-PRODUCT.md` §6's 2026-09-23
row (constitution, mechanically denied to every conductor role) is staged as a prepared-diff at
`ops/conductor/prepared-diffs/D-20-docs00-eval-runner-ev2-correction.md`, still awaiting the operator's
apply. A bounded commit-age-gap predicate (option 1's mechanism) is named as optional, separately-scoped
follow-on work, not required to close this D-item — see DECISIONS-LOG.md)

(D-19 ruled 2026-09-23 — option 2 adopted, the proposer's own tentative recommendation, independently
re-weighed rather than defaulted to: `ops/conductor/decisions-log.md` becomes adjudicator-write-only in
`guard-paths.sh` (role-scoped allow-list of one, alongside the existing constitution/gates/markdown-only
rails), bound to the reviewer lane to implement gate-first with a mutant; a census of the file's own
15-commit history confirmed option 2's precondition (no lane has ever written legitimate non-ruling
content there) — see DECISIONS-LOG.md)

(D-18 ruled 2026-09-23 — option 2 adopted, independently re-derived by a fresh adjudicator context after
the original working-tree draft was found compromised (written by a builder-role session, filed as
`24CONF-P21` HIGH) and discarded in full: the spot-check's 50-pair negative arm does NOT satisfy
Finding-2's leg (a) on its own; `24RETR-P21` Phase 1 stays open on that leg until the 120-control
wrong-value instrument is re-run on the clean pair (`HOLE-1`'s `corpus-p19-copy.db` rebuild via a P19
`goldrun-v2` re-run — ordinary, if heavy, builder-lane work, not a reserved-set act) or an explicit
operator waiver is separately ruled; Phase 2 does not start on Item 1 alone — see DECISIONS-LOG.md)

(D-17 ruled 2026-09-22 — option 1 REJECTED; a scoped option 2 adopted: all seven `a03Ledger` rows stay,
reviewer lane corrects the citation from `docs/04` #11/#12 to the ledger's own `24HOME-P1` convention
(already correct at the file's own line 21, wrong at lines 92/118/180/215); `PremisesCertified` specifically
is not to be deleted on this finding — see DECISIONS-LOG.md)

(D-16 ruled 2026-09-21 — option 1 adopted, the proposer's recommendation, executed directly rather than
merely bound to a lane: `OPEN-FINDINGS.md`'s rules section amended in place to state the 2026-07-28
Status-closure delegation's actual terms, superseding the stale 2026-07-23 "Dave sets `Status`" line that
caused the drift — see DECISIONS-LOG.md)

(D-15 ruled 2026-09-21 — option 2 adopted, AGAINST the proposer's recommendation (option 1): `H-L57-1`
(P2/P7/P8/P9's undeclared backend fields on `/v1/status`, `/v1/roster`, `/v1/library`, the provision
verbs) stays out of `gates/L5.7`'s scope, named holes, ships absent/placeholder; the wire-contract
question routes to a `docs/07`-style amendment, prepared-diff staged for operator commit, the same
channel that resolved H2 — see DECISIONS-LOG.md)

(D-14 ruled 2026-09-21 — option 1 adopted, the proposer's recommendation: reviewer lane extends `SBL-1`'s
baseline/exceptional discriminator into `dropsFrontedAdjunct` (the fronted+comma site's separate, untouched
gatekeeper), gate-first, mutant-proven, restoring `FPS-1`/`FPP-1` by construction; `b1T_trailing_shipped`,
`b1N`, `c5` stay honestly red and named until it lands; `G-SBL` not reopened — see DECISIONS-LOG.md)

(D-13 ruled 2026-09-21 — option 2 adopted, AGAINST the proposer's recommendation (option 1): the residual
stays OPEN, reassigned from prover to reviewer lane, which owes a fresh gate-first unit testing whether
condition (6) should carve out a nominal-value/baseline-condition-qualifier class distinct from its own
canonical exceptional-condition shape; `b1T_trailing_shipped` untouched — see DECISIONS-LOG.md)

(D-12 ruled 2026-09-21 — option 1 adopted (trim the trailing scope-adjunct clause from `G-SUP-i`/`G-SUP-j`),
bound to the reviewer lane; binding note that this does NOT by itself close `24GROUND-P36` — see
DECISIONS-LOG.md)

(D-11 ruled 2026-09-20 — option 1 adopted, top-priority prover work, filed as `24GROUND-P36` in
OPEN-FINDINGS.md; option 2 foreclosed outright as a reserved-set collision — see DECISIONS-LOG.md)

(D-10 ruled 2026-09-20, see DECISIONS-LOG.md)

(D-4 and D-5 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)

(D-3 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-6 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-7 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)
