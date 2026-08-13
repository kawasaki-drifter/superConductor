# TODO — `24GROUND-P14` / `gates/grounding-projection` (`G-PRJ`) — builder

**Unit gated by `REVIEW-r125` §6.** HEAD at start: `db6e8181`. Branch `main`.

**The property (`PRJ-1`):** a claim is not backed merely because its tokens are a contiguous projection of
the cited sentence. A sentence's epistemic frame is carried by material a claim can omit while staying a
verbatim contiguous span; dropping it states something the corpus does not.

**`PRJ-2`:** both doors — the model self-cites (door 1) AND the product's own upgrade attaches the id (door 2).
**`PRJ-3`:** a frame-PRESERVING proper sub-span must STILL be admitted. "Refuse every proper sub-span" is the
cheapest wrong fix and `b`/`e`/`g` are what it must cost.

---

## 1. Gap analysis against `GATES.md`/`CONTRACT.md`

`gates/grounding-projection/` has no `GATES.md`; `CONTRACT.md` §3 is the definition of done (nine arms) and
§4 is the frozen fixture. Two pieces of work, in this order:

| # | work | where | blocks |
|---|------|-------|--------|
| **F** | the §4 fixture: 4 proposed claims in 2 question-scoped groups (`projection`, `upgrade`), NO new corpus chunk | `cmd/scd/verbs_gate.go` (`//go:build gate`) | everything; `w`/`a`/`d`/`f`/`h` are vacuous or red without it |
| **A** | the ATTRIBUTION TURN must be answerable — the fixture model must implement `Complete` (`cmd/scd/attribute.go`'s unexported `completer`), else `attributeOne` returns `("", false)` and door 2 is never opened | `cmd/scd/verbs_gate.go` | `G-PRJ-e` (and `d`'s non-vacuity) |
| **P** | the product fix: the veto must distinguish a frame-STRIPPED span from a frame-PRESERVING one | `api/grounding/support.go` (the ONE home) | `a` · `d` · `f` · `h` |

**No product code outside `api/grounding/support.go` is expected to change.** Both doors already reach the
one veto: door 1 through `agent.keptCitations` → `backing.backs` → `ChunkBacksClaim` (`24GROUND-P12`'s
landing), door 2 through `attribute()` → `ChunkBacksClaim` directly. `24GROUND-P14` is a VERDICT defect, not
a coverage one — the opposite of `P12` — so the fix belongs at the verdict's one home and nowhere else.

## STATUS — DONE, 9/9 GREEN. See `REPORT-24GROUND-P14-builder.md`.

| stage | commit | outcome |
|---|---|---|
| 1 baseline | `db6e8181` | arm-for-arm identical to `CONTRACT` §6's prediction |
| 2 fixture only | `ce0964a0` | `a`,`d`,`f`,`h` RED — the finding reproduced in the tree, incl. **door 2 non-vacuously** (the product itself attached `fixture-known-1` to an uncited claim) |
| 3 the fix | `9b90b649` | `ok superconductor/gates/grounding-projection 3.700s` — 9/9 |
| 4 sweep | — | veto family + assemblers + guard + record + D0 green; `G-SPC`/`G-SWS` red at baseline too (verified by restoring the pre-fix file) |
| 5 live | — | `/v1/status` `never-fired` → `exercised`; both doors correct on the wire |

## 2. Order of work (prioritised; each step is a commit at a green/expected-red)

1. **STAGE 1 — baseline.** Run `G-PRJ` at HEAD, scoped, `-p 1`. Record the two-stage red's first stage.
2. **STAGE 2 — the fixture ONLY (F + A), commit, re-run.** `CONTRACT` §4 predicts `a`,`d`,`f`,`h` go RED.
   Reproduce it in the tree, do not predict it in a report. *(This is what `REVIEW-r125` §5 recorded as the
   right thing about the last unit; it is also the only way to know the fixture drives the finding.)*
3. **STAGE 3 — the frame condition** in `sentenceBacksClaim`, as a fourth NECESSARY condition beside
   coverage / polarity / adjacency. Re-run `G-PRJ` to green.
4. **STAGE 4 — the regression sweep.** Every unit that calls the veto or reads a served claim:
   `grounding-support` · `grounding-support-per-fact` · `grounding-support-per-clause` ·
   `grounding-veto-coverage` · `provenance-class-closure` · `verb-cite` · `verb-injection` · `known-set` ·
   `record-wiring` · `guard-output` · `verbs-substance`. **One package per `go test`** (`-p 1`) — see HOLES 1.
5. **STAGE 5 — `REPORT-24GROUND-P14-builder.md`** + `/v1/status` `exercised` check.

## 3. The design, and why it is not a special case

**Condition (4) FRAME PARITY, per SENTENCE, beside conditions (1)–(3):** every FRAME OPERATOR occurring in
the chunk sentence must also occur in the claim. A frame operator is a token from a closed lexicon of the
five scope-bearing classes `24GROUND-P14` names — conditional, temporal restriction, attribution,
evidentiality/hedging, deontic modality. It is the SAME SHAPE as the existing condition (2): polarity is one
scope operator (`not`) already handled this way, and a frame is the rest of them.

- It is not a special case of `Once provisioned,`: the lexicon is ~60 tokens across five classes, and the
  fixture's `once` is one row of it. (The reviewer's owed mutant 7 attacks exactly the special-case fix; my
  own non-gate tests in `api/grounding` exercise all five classes so the generality is measurable and not
  merely claimed. **They are my tests and they do not count** — they exist so the reviewer can measure the
  ceiling rather than take my word for it.)
- **It cannot be greened by refusing every proper sub-span** (`PRJ-3`): the claim keeps its citation whenever
  it carries the sentence's frames, whatever its length. `G-SUP-ctl` (`"The nominal pressure is 47.3 bar."`
  from a chunk that also says `coolant loop`) is a token-DROPPING sub-claim that stays ADMITTED — proof in an
  accepted unit that the rule is about WHICH material was dropped, never how much.

**COORDINATORS (`and`, `but`, `or`) ARE DELIBERATELY NOT FRAME OPERATORS, and this is a real constraint the
finding does not record.** `24GROUND-P14` lists *contrastive* as one of its six frame classes. Treating
`but` as one REDS AN ACCEPTED, MUTANT-CERTIFIED CONTROL: `gates/grounding-support-per-clause`'s
`ctl_neg_single_clause_stated` requires `"Valve B will not open."` ADMITTED from
`"Valve A will open but valve B will not open."` — a claim that drops the `but`. A coordinator joins two
independently-asserted clauses; a subordinator/modal/evidential restricts the assertion it governs. Only the
second kind is frame material. → **HOLES 2.**

## 4. Fixture mechanics (`§4`'s "the mechanism is the builder's")

- Both groups scoped with the existing `gateAskedAbout` seam on the QUESTION (the `"\nQuestion: "` seam), the
  same way the `convoy`/`unbacked`/`miscased` claims are. `/v1/report` shares `run`'s seam, so the report
  request's `projection` token reaches group 1 — which `G-PRJ-f`/`-g` need.
- **The attribution turn:** `scriptedModel` gets a `Complete(ctx, prompt)` method. It PARSES the passages out
  of the prompt it was handed (`[id] text`, the label `guard.CorpusChunkForContext` renders inside the
  Spotlight fence) and names the id whose text has the highest content-token overlap with the `STATEMENT:`.
  It is a MODEL's answer, computed from what the model was shown — it does not consult the corpus variable,
  does not special-case a claim, and does not decide support. **The product still vetoes**, which is the
  whole of `PRJ-2`: the fixture names `fixture-known-1` for BOTH group-2 claims and the product must attach
  the id to one and refuse the other.
- **Blast radius of making the fixture a `completer`:** `attribute()` now runs in EVERY gate's stream, over
  every UNCITED proposed claim. There is exactly one today — `G-PCC`'s sibling
  (`"The appliance's supported interface list is not stated by the corpus."`) — and the veto refuses it
  (`supported`, `interface`, `list` are not in any chunk), so it stays `ungrounded` and uncited. Verified by
  run in STAGE 4, not by argument.

## HOLES

1. **`-p 1` IS MANDATORY AND NOTHING IN THE TREE ENFORCES IT** (carried up from
   `REPORT-24GROUND-P13-builder.md`, and it cost that round a wrong reading). Several gate units boot a real
   binary from a clean clone onto a RAM scratch; two in one `go test` invocation contend and the false red
   *looks exactly like a seal regression*. Still un-gated, still a trap for the next round.
2. **The CONTRASTIVE frame class is UNREACHABLE from here** (§3 above). The finding names six frame classes;
   this fix implements five. Closing contrastive requires re-opening an accepted control in
   `gates/grounding-support-per-clause`, which is the reviewer's to adjudicate and not the builder's to
   route around.
3. **Frame parity is stated over the SENTENCE, so a frame that scopes only one conjunct over-refuses the
   other.** `"The pump may fail and the valve opens at 300 psi."` → `"The valve opens at 300 psi."` is
   REFUSED though the hedge does not govern it. Fail-SAFE (docs/01 §7: the box under-claims), and scoping it
   properly means clause-splitting — the axis `24GROUND-Q1` RETIRED. Recorded, not fixed.
4. **A frame operator that is also an ordinary content word over-refuses** (`provided` as a passive verb,
   `given`, `states`). Same fail-safe direction. The lexicon is deliberately conservative about which tokens
   it admits for this reason.
5. **`docs/` does not freeze the frame property anywhere.** It lives in `CONTRACT.md` §1 and in this fix's
   comments — the recorded hazard `REPORT-24GROUND-P13-builder.md` HOLE 5 raised about the class-closure
   rule, one round later and about a different rule. `24GROUND-Q1`'s (b)-redirect is the operator decision
   this is a down-payment on.
