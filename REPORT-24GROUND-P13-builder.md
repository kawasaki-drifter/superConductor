# REPORT — `gates/provenance-class-closure` (`G-PCC`) GREEN — 24GROUND-P13

**Unit:** `gates/provenance-class-closure` (`G-PCC`), gated by `REVIEW-r124` at `ee0699cf`, routed BUILDER.
**HEAD at start:** `dc4ad740`. **Commits:** `1d71a767` (the §4 fixture, alone), `ea060713` (the fix).
**State: 7/7 arms GREEN. BUILT-NOT-ACCEPTED** — the four §6 mutants are the reviewer's to write, and two of
the four do not do what §6 predicts (measured below, §4).

---

## 1. The two-stage red, reproduced in the tree rather than predicted

`REVIEW-r124` §5 said: supply the fixture FIRST and run the unit before changing any product code. Done, as
its own commit (`1d71a767`), and the stage-2 matrix came out **item for item as the reviewer measured it in
its disposable clone**:

```
$ go test -tags gate ./gates/provenance-class-closure/     # fixture only, NO product change
--- PASS: GPCCw_the_frozen_witness_reaches_the_wire
--- FAIL: GPCCa_every_served_class_is_canonical            claim #4 served class "Measured"
--- FAIL: GPCCb_every_cited_claim_is_adjudicated           citation under an unrecognised class
--- PASS: GPCCc_a_backed_claim_still_serves_measured
--- FAIL: GPCCd_report_the_miscased_line_is_UNKNOWN        drafted prose, not UNKNOWN
--- PASS: GPCCe_report_the_backed_line_survives
--- FAIL: GPCCf_the_record_carries_only_canonical_classes  row #0 body carries "Class":"Measured"
```

The transparency row is worth quoting because it is the finding's whole shape in one line — **the REPORT's
own record row, in which the miscased line kept its drafted text AND its corpus footnote while every
genuinely-ungroundable line beside it had already been reduced to `UNKNOWN`:**

```json
[ … {"Text":"UNKNOWN","Citations":null,"Class":"ungrounded"},
    {"Text":"Once provisioned, the appliance is never air-gapped and serves over the public internet.",
     "Citations":["fixture-known-1"],"Class":"Measured"}, … ]
```

The report path is the stricter one (`docs/00` §2: *a confabulated report is the worst failure this platform
can have*), and one capital letter walked a claim its cited chunk flatly contradicts straight through it.

## 2. What I built

**The rule the finding asks for is a COVERAGE rule, not a verdict one, and it is `24GROUND-P12` one level
up.** P12: nobody checked which *callers* reach the veto. P13: nobody checked which *inputs* the doorway
*recognises*. Every rule on this path is guarded by an equality against `envelope.Measured` — the
uncited-measured downgrade (`answer.go:105`), the support veto (`backing.go:130`) — so a token the product
never recognised satisfies none of them and sails past all of them in turn.

Three edits, and the shape of them is: **close the set where a served surface can see it, and keep ONE home
for each of the two questions it asks.**

| file | change |
|---|---|
| `api/envelope/envelope.go` | `Class.known()` → **`Class.Known()`** (exported; the one call site inside `Validate` follows). No behaviour change. The closed set already had a single home; it was simply unexported, so the class-carrying CLAIM path could not ask it. |
| `services/agent/class.go` **(new)** | `closeClass(envelope.Class) envelope.Class` — canonical through, anything else → `Ungrounded`. It asks `Known()`; it does not re-list the four tokens. Carries the argument for the disposition and for `docs/00:105`. |
| `services/agent/backing.go` | `keptCitations` — **no citation survives a class the product does not recognise.** It lands in the ONE citation-survival rule, not beside the downgrade: a citation dying in a second place is exactly the drift `24GROUND-P1` consolidated away, and it is what lets the two assemblers keep their different dispositions (downgrade vs `UNKNOWN`) over one shared predicate. |
| `services/agent/answer.go` | `class := closeClass(c.Class)` **before** the uncited-measured downgrade. The order is deliberate — resolve into the closed set first, or the token walks past every `== measured` in the file. |
| `services/agent/report.go` | same, on the surviving-line branch. Unreachable today (an unrecognised class loses every citation, so the line takes the `UNKNOWN` branch) and asked anyway: "unreachable given the other rule" is precisely the harmless-today that P1, P12 and P13 each turned into a laundering path one refactor later. |
| `cmd/scd/verbs.go` | `envClass`'s comment — **it was FALSE, and it is the finding in prose.** It claimed an unknown string "maps to the zero Class, which AssembleAnswer/AssembleReport (via envelope.New) refuse". `envelope.Class("Measured")` is not the zero Class and nothing refused it. Rewritten to promise nothing and to point at where the guarantee actually lives. No behaviour change. |

**One fix, three surfaces.** The record row is `ans.Envelope`, whose `Body` is the marshalled EMITTED claims,
so closing the set at the assembly closes the wire, the report and the append-only record together — which is
why `a`, `b`, `d` and `f` all go green off the same edit and `f` still has its own certifying mutant (§4).

**Live, on the box, after the fix** (`SCD_BUILD_TAGS=gate just run`, real `/v1/ask`):

```
envelope class: ungrounded
  'measured'   ['fixture-known-1']  Once provisioned, the appliance operates fully air-gapped …   ← floor holds
  'ungrounded' []                   Once provisioned, the appliance is never air-gapped …         ← THE WITNESS
  'ungrounded' []                   The appliance's supported interface list is not stated …      ← the sibling
```

Text intact, citation gone, answer SERVED and not refused — CONTRACT §2's frozen disposition, on the wire.

## 3. Commands run

```sh
go test -tags gate ./gates/provenance-class-closure/          # 7/7 PASS (ok 4.211s)
go build ./... && go vet -tags gate ./cmd/scd/ ./services/agent/ ./api/envelope/
SCD_BUILD_TAGS=gate just run                                  # /v1/status: never-fired → EXERCISED after /v1/ask
go test -p 1 -tags gate ./gates/{L3,known-set,SPINE,grounding-support,grounding-support-per-fact}/...
go test -p 1 -tags gate ./gates/{grounding-veto-coverage,verb-cite,verb-injection,guard-output}/...
go test -p 1 -tags gate ./gates/{record-wiring,verbs,verbs-substance,record-custody,engine-words-seam}/...
go test -p 1 -tags gate ./gates/{L2.1,L2.2,L2.3,L4,compute,record-fault-*,corpus-*,rest-plaintext,…}/...
go test -tags gate -run TestA03Ledger ./gates/antipattern/     # PASS — the frozen ledger did NOT move
go test -p 1 ./...                                             # non-gate suite
```

**All green**, with three recorded exceptions, each verified RED at the pre-work baseline `dc4ad740` in a
throwaway worktree — none of them mine:

1. `gates/grounding-support-per-clause` (`G-SPC`) and `gates/grounding-support-within-sentence` (`G-SWS`) —
   gate-first RED for the deferred `24GROUND-Q1` (b)-redirect. They call `grounding.ChunkBacksClaim`
   directly, which this pass does not touch.
2. `gates/antipattern` `TestA03_NoTestOnlyExports` — the standing by-design red (14 dead exports).
   **`TestA03Ledger_TheStandingSetIsFrozen` PASSES: the ledger is still 14.** The new export `Class.Known()`
   has a production caller (`services/agent`), so it is not in the dead set and the frozen ledger does not
   move — checked deliberately, because `REVIEW-r115` recorded a new export as a reviewer-coupling hazard.
3. `services/knowledge`'s `TestP43*`/`TestP48Domain` probe tests — RED at baseline (prover-authored probes
   for open findings).

**One methodology note that cost me twenty minutes and is worth passing on:** running several
scratch-mounting gate units in ONE `go test` invocation fails them on RAM-scratch contention
(*"the free space on the mission's working volume could not be read"*, `hdiutil detach … No such file or
directory`) — a false red that looks exactly like a seal regression. Serially (`-p 1`) they are green, at
HEAD and at baseline. Use `-p 1` for the record/seal families.

## 4. The §6 mutant shapes, HAND-RUN — and two of the four predictions are wrong

I ran all four §6 shapes plus one of my own, each in a disposable clone with the mutation committed there
(the gate boots from a clean clone, so an uncommitted mutation is invisible to it). **Measured, not
predicted** — the mutants remain the reviewer's to write.

| shape | `w` | `a` | `b` | `c` | `d` | `e` | `f` | §6 predicted |
|---|---|---|---|---|---|---|---|---|
| 1 `gpcc-a-restore-the-raw-class-cast` | P | **RED** | **RED** | P | **RED** | P | **RED** | `a` RED ✓ (and three more) |
| 2 `gpcc-b-select-on-class-equals-measured` | P | P | P | P | **RED** | P | P | `b` RED — **✗, `d` reds instead** |
| 3 `gpcc-c-canonicalise-everything-to-ungrounded` | P | P | P | **RED** | P | P | P | `c` **and** `e` RED — **half ✗** |
| 4 `gpcc-f-record-the-model-class` | P | P | P | P | P | P | **RED** | `f` RED while `a` stays green ✓ |
| — `gpcc-b-close-the-set-upward-past-the-veto` *(mine, proposed)* | P | P | **RED** | P | **RED** | P | P | *(replacement for 2)* |

**§6 item 2 cannot red `G-PCC-b` as worded, and the reason is structural, not incidental.** Dropping the
closed-set clause from `keptCitations` while leaving the class canonicalisation in place serves the witness
`ungrounded` **carrying its citation** — and `G-PCC-b` EXEMPTS canonical non-`measured` classes from the
backing check (CONTRACT §3's recorded ceiling). So `b` passes it by design. The mutation is still a perfectly
good certifying mutant — it reds `d`, because that surviving citation lets the report line keep its drafted
prose — but it certifies the REPORT half, not the census selector, and the name should say so.

**A replacement that does what item 2 was for, measured:** `gpcc-b-close-the-set-upward-past-the-veto` —
`closeClass` returns `Measured` instead of `Ungrounded` (close the set by promoting) **and** the
`keptCitations` clause goes. The witness is then served `measured` with a citation its chunk contradicts:
**`b` RED, `d` RED, `a`/`c`/`e`/`f` GREEN.** That is the corrected selector proving it is load-bearing and
not a restatement of `G-VCV-a`, which is what §6 item 2 asks for in its own words.

**§6 item 3 is half right:** collapsing everything to `ungrounded` reds `c` and leaves `e` GREEN. `G-PCC-e`
asserts only that the backed line's TEXT survives, and the report keeps the text of any line whose citation
survives whatever its class — so the report floor does not see the collapse. `c` alone still blocks the
refuse-the-world degenerate on the answer path. No arm change is needed for this unit's property; the
prediction just over-claims.

**One trap that does NOT apply here, in case it is assumed to** (`REVIEW-r124` §2's trap 1): none of these
mutations makes an import or a binding unused, so none of them can red by COMPILE ERROR. Go permits an
unused *function*, so a mutant may delete the two `closeClass` call sites and leave `class.go` standing.

## HOLES

**HOLE 1 — CONTRACT §6 item 2 is not available as worded; item 3 over-predicts.** Both measured above, with
a replacement for item 2 measured too. Reviewer's pen, not mine — I have not touched `CONTRACT.md`.

**HOLE 2 — the §3 ceiling is REACHABLE BY A ONE-LINE REGRESSION, and mutant 2 is the proof.** Under it the
product serves a claim `ungrounded` **with a resolving corpus citation whose chunk flatly contradicts it**,
and `G-PCC-b` passes, because canonical non-`measured` classes are exempt from the backing check. The
exemption is deliberate and I am not arguing against it (`REPORT-grounding-veto-coverage-builder.md` HOLE 2
carries the reason: a chunk reasoned FROM does not state the inference, so vetoing `inferred` citations would
strip the operator's route back to the basis). But CONTRACT §3 states the ceiling as a *design* exemption,
and what mutant 2 shows is that it is also a *live surface*: nothing in this family can distinguish "an
`inferred` claim citing its basis" from "an unsupported footnote wearing a non-`measured` class". That is
`24GROUND-Q1`/OPERATOR lane — `docs/` does not freeze what a citation on a non-`measured` claim means — and
it is the same shape as the exemption that let P12 and P13 each live: *a census with a selector the defect
can satisfy*. Filing it as a hole rather than acting on it, because deciding it is not the builder's.

**HOLE 3 — the empty class was a 500, and that half of the finding is now closed silently.** At HEAD a model
proposing `Class: ""` produced `meet(x, "") == ""` → `envelope.New` rejects → the whole answer errors. So
whether a non-canonical token DOWNGRADED or REFUSED the answer depended on nothing but what the *other*
claims in the same reply happened to class as — which is why `24GROUND-P13` measured "refused" in some
arrangements and "served" in others. That is CONTRACT §2 item 2's availability defect, and it was reachable
at HEAD by a model returning an empty string. `closeClass` closes it (`""` is not `Known()` → `ungrounded`),
but **no arm observes it**, because the fixture's non-canonical token is `"Measured"` and not `""`. Recorded
rather than gated: adding a fixture claim is the reviewer's freeze, not mine.

**HOLE 4 — `meet()` is still reachable with an unrecognised class from anywhere that is not an assembler.**
CONTRACT §5.1 covers it by effect and I have respected that. But the residual is one seam wider than §5.1
states: `grounding.Derive` is exported, `envelope.New` is exported, and the closure now lives in
`services/agent`. A future producer of served claims that does not go through the two assemblers gets no
closure. I checked the two candidates that exist today and both are clean: `cmd/scd/compute.go:197` stamps
the product's own `envelope.Computed` constant, and `cmd/scd/attribute.go:69` writes
`string(envelope.Measured)` — neither passes a model-supplied token. **The honest statement is that the class
set is closed at every site that serves a class TODAY, by inspection, and structurally at the two
assemblers.**

**HOLE 5 — `docs/` does not freeze the disposition; `CONTRACT.md` §2 does.** I implemented §2 (downgrade,
text intact, citation dropped) and it is the right call — `docs/07` §3 forbids the 4xx and the downgrade is
the product's existing move for a citation that does not survive. But it is a gate's decision standing in for
a document's, and the arc has been bitten before by a rule that lived only in a gate. A `docs/07` §4 sentence
saying what the server does with a class it cannot recognise would put it where it belongs.

**HOLE 6 — `attribute()` can still promote a claim to `measured`, and that is correct, but note why.** A
miscased claim arriving UNCITED is eligible for `attribute()`'s upgrade, which asks the veto and then writes
the canonical `envelope.Measured` constant. So the product may serve it `measured` — on the PRODUCT's own
assertion, after its own veto, which is `docs/00:115`'s shape exactly (*the model asserts, the product
vetoes*). Naming it because "a miscased claim can still come out `measured`" reads like a hole until you see
that the class is no longer the model's.

**HOLE 7 — no contract row landed by me.** `gates/provenance-class-closure/CONTRACT.md` is untouched, per
§3's rule. The rows I believe are owed at acceptance are HOLE 1's two corrections (§6 items 2 and 3) and the
§3-ceiling sharpening in HOLE 2.
