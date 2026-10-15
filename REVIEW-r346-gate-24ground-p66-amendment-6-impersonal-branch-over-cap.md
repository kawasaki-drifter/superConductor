# REVIEW r346 — gate `24GROUND-P66` amendment #6 (`G-ABSCAP-n`/`-o`/`-p`/`-q`, `G-ABSSCO-n`/`-o`) — the
IMPERSONAL branch's own over-cap mirror

## Phase

Read state fresh at session start: HEAD `e7cbe2512` (`REVIEW-r345`, accepting `gates/report-scoped-retrieval`
— `24REPORT-P1`'s retrieval-layer sub-scope), `git status` dirty only on `ops/conductor/DIGEST-20261015.md`.
This is arc slot 2 (`ops/conductor/ADDENDUM.md` §4): acceptance debt first, then keep the builder fed.

**Acceptance debt: none.** r345 already accepted the one unit that was green-and-waiting
(`gates/report-scoped-retrieval`); no other unit's gates are green with an empty `mutants/` directory, and
no mutant script is broken (`git status --short` showed nothing under any `gates/*/mutants/` needing repair).

**Keep-the-builder-fed count: zero RED-and-waiting units after r345's acceptance.** Per the arc-slot rule
("with fewer than two RED-and-waiting units, author the next one"), this round authors a new gate.

## What I checked before choosing this finding

Surveyed `OPEN-FINDINGS.md`'s HIGH rows for one that is actionable this arc (per `ADDENDUM.md` §4, highest
severity first). Several read OPEN but resolve to stale bookkeeping or genuine blockers on inspection:
`24GROUND-P53`'s remaining shape-(i)/(iii) operator words (`may`/`could`/`can`/`likely`/`shall`) have no
syntactic discriminator found yet (r344's own note) and need more read-before-write care than this round's
budget affords without rushing; `24L38-P3` (the composer-channel regression gate — a stub engine host
proving `ComposeText` never schema-locks via `Turn`) is genuinely open and HIGH, but is a NEW unit requiring
a from-scratch harness (an on-disk fake Ollama-layout store plus an `httptest` fake engine plus a real `scd`
boot, the `gates/artefact-binding` pattern) — substantially larger than a single round's worth of
"author, measure, confirm RED" discipline without rushing the harness design; several `24BUS-*`/`24SELF-P2`/
`24DISP-P4` HIGH rows are explicitly "Not pinned this cycle" per the 2026-10-11 pin. `24GROUND-P66` (MED,
over-refusal, filed by the prover PASS 226 against the just-closed `24GROUND-P65` arc) is genuinely live,
well-scoped, already has four/two concrete candidate sentences the prover measured, and sits on the SAME
mechanism (`assertsAbsence`) the last five amendments gated — exactly the arc-slot's own "gate the
mechanism, not one row at a time" instruction, extending a live arc rather than starting a new one.
Documenting `24L38-P3`'s scope here rather than silently dropping it: it is the standing largest HIGH
candidate and should be the next unit a reviewer round with more budget picks up.

**Measured before writing anything**, per this family's own established discipline: two disposable
in-package probes (`cmd/scd` package `main`, calling `assertsAbsence` directly; `api/grounding` package
`grounding`, calling `NewLexicalVeto().ChunkEntailmentScore` directly), both deleted before anything was
staged (`git status --short` clean before and after, modulo the pre-existing `services/knowledge/*.go` +
`ops/conductor/DIGEST-20261015.md` builder-in-progress edits). All six of the prover's candidate sentences
(four for `grounding-absence-cap`'s literal marker list, two for `grounding-absence-scope`'s structural
regex) scored `ChunkEntailmentScore == 1.0` (verbatim-backed) and `assertsAbsence == true` (wrongly capped)
against the real, unmodified function — confirming the finding, not assuming it. The two known-good
active-transitive controls (`G-ABSCAP-j`/`G-ABSSCO-j`'s own sentences) measured alongside, correctly
`false` — confirming the gap is isolated to the IMPERSONAL branch specifically, not a regression.

## What I gated

Both sibling units, amendment #6, reusing the prover's own measured sentences verbatim (same discipline
`gates/grounding-frame-clause-boundary`'s FCB-5 amendment used — "reusing the prover's own disposable-probe
wording verbatim"):

- `gates/grounding-absence-cap/CONTRACT.md` — added `G-ABSCAP-n`/`-o`/`-p`/`-q` (§3): the IMPERSONAL
  branch's own over-cap mirror across all three axis-1 shapes it covers (passive ×2, bare-negation,
  existential), each a genuinely-backed named-sub-artifact absence with an unrelated trailing self-reference
  phrase. Four new fixture sentences (§2, twenty-seventh through thirtieth overall), §4 residual noted
  (trailing-self-reference layout only; fronted/semicolon arrangements not exercised), §6 change-log #6.
- `gates/grounding-absence-scope/CONTRACT.md` — the same mechanism's own instance on the structural-regex
  axis (`absenceScopeNounRE`, "these documents"), two of the four shapes (passive, bare-negation) —
  representative, not exhaustive, same posture every amendment in this unit has used. §2/§4/§6 mirrored.
- `cmd/scd/verbs_gate.go` — six new sentences appended to `fixture-known-2`'s `Text` (never a sixth
  chunk — the corpus is still exactly five chunks), plus six new `proposedClaim` entries on the
  `absencecap`/`absencescope` doors, this unit's new sentences first, the sibling's after (same relative
  order every prior amendment used).
- `gates/grounding-absence-cap/g_abscap_test.go` + `gates/grounding-absence-scope/g_absscope_test.go` —
  `TestGABSCAPn_.../-q_...`, `TestGABSSCOn_.../-o_...`, each unit growing its own
  `assertImpersonalArtifactMeasures` helper (named distinctly from the existing `assertArtifactMeasures`,
  since a regression here points at `claimHasSelfReference`'s claim-wide OR, not at
  `activeTransitiveSubject`'s clause cut — a different mechanism, worth a different name even though the
  assertion body is structurally identical).

## Confirmed RED at authoring (not a fix — this amendment measures the gap, builder work owed)

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestGABSCAP' ./gates/grounding-absence-cap/...
  (a)-(m): PASS, unmodified — 13/13
  (n)/(o)/(p)/(q): FAIL — each served class=ungrounded, exactly the IMPERSONAL over-cap this row measures

CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestGABSSCO' ./gates/grounding-absence-scope/...
  (a)-(m): PASS, unmodified — 13/13
  (n)/(o): FAIL — same shape, on the structural-regex axis
```

Sibling regression, units that share `assertsAbsence`/`frameGuard`/`frameOperatorsIn` or the attribution
path generally:

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-clause-boundary/... ./gates/grounding-frame-precision/...
  ./gates/grounding-frame-class/... ./gates/grounding-frame-position/... ./gates/grounding-frame-punctuation/...
  ./gates/grounding-fronted-redundancy/... ./gates/grounding-coordinated-disjunct/... ./gates/grounding-projection/...
  ./gates/verb-injection/... ./gates/verbs-substance/...
  all ok, unaffected
```

`git status --short` after both sweeps: clean apart from this round's own staged files (no stranded
`temp-mutant` residue — no mutants were run this round, only authored and measured RED, same posture as
amendments #1/#2/#4 of this same arc).

## Integrity checks (commit discipline)

```
CGO_ENABLED=1 go build ./...                                         clean
CGO_ENABLED=1 go build -tags gate ./...                               clean
sh scripts/citations.sh --check                                       CENSUS: cited=476 resolving=470 declared=11 violations=0
sh scripts/lineage.sh --check                                         LINEAGE: files=428 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    ok
just tripwire                                                         TRIPWIRE: deterministic subset GREEN
```

`OPEN-FINDINGS.md` edit: appended a reviewer note to `24GROUND-P66`'s own status cell (delegated, `docs/00`
§6 2026-07-28), same convention every prior amendment in this arc used — row body text, not the `Status`
column semantics Dave owns. Diff line count unchanged (499 before and after); `citations.sh --check`
re-confirmed violations=0 after the edit.

## Where the finding was right, and where this round corrects a gap in the prior five amendments

`24GROUND-P66` is exactly right that the active-transitive branch's clause-scoped fix (`activeTransitiveSubject`,
amendment #4) was never extended to the impersonal branch, and that every control row across five amendments
happened to use "does not mention" — an unexamined selection, not a deliberate scope decision. The prover's
own diagnosis (the code comment at `attribute.go:330-336` conflates "has no grammatical subject" with "names
no sub-artifact referent") is confirmed directly: an impersonal passive routinely does name its own
sub-artifact via a prepositional object ("mentioned IN THE WARRANTY CARD"), and the shipped code never checks
for it.

## My own uncertainty, named

Same residual every amendment in this family has named: the real on-box NLI entailer's own independent
judgment on these six exact phrasings is unmeasured — this sandbox has no on-box model access. All six new
fixtures are verbatim-backed (score 1.0 under the lexical veto), so the property measured here (does the
impersonal branch's axis-2 check correctly recognize a genuinely-backed sub-artifact absence) is the right
instrument regardless, consistent with every prior amendment's own argument.

Only the trailing-self-reference layout is gated (four shapes on `grounding-absence-cap`, two on
`grounding-absence-scope`) — a fronted or semicolon-separated self-reference clause on the impersonal branch
(the direct mirror of (g)/(h)/(i), but on an impersonal rather than active-transitive verb) is named as an
open residual in both CONTRACTs' §4, not gated this round.

## HOLES

None from a builder this round — this is gate-first work, RED by construction, builder work owed next
(implementing the referent-aware fix CONTRACT §4 names as a possible direction, never a requirement).

## Keep-the-builder-fed check (arc slot)

RED-and-waiting after this round: `gates/grounding-absence-cap` amendment #6 and `gates/grounding-absence-scope`
amendment #6 (one mechanism, two sibling units, same as every prior amendment in this arc — counted as the
arc's own convention has counted every preceding amendment). This satisfies the "fewer than two" trigger for
this round; a second, independent unit was considered (`24L38-P3`, named above) and deferred with its scope
stated rather than attempted at a rush.
