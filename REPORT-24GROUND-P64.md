# REPORT — `24GROUND-P64` (`G-ABSCAP-g/-h`, `G-ABSSCO-g/-h`) — builder

Gated r329 (`8b19ec11a`): amendment #2 to `gates/grounding-absence-cap/CONTRACT.md` and
`gates/grounding-absence-scope/CONTRACT.md` — the under-cap mirror of the `24GROUND-P63` clause-split fix.

## What I built

`cmd/scd/attribute.go` — `assertsAbsence`'s per-clause check (the `24GROUND-P63` fix) required BOTH axes
in the SAME clause, correct for the over-cap direction (`-f`) but silently assuming a corpus-silence claim
never splits its own self-reference out of the clause carrying the absence verb. Split axis-1 phrasings
into two groups by their own grammar:

- **`absenceActiveTransitiveMarkers`** (new var) — the 14 ACTIVE "`<subject> does/did not <verb>`"
  phrasings (`does not mention`, `did not provide`, …) that name their own subject in the SAME clause as
  the verb. For these, axis 2 stays clause-scoped exactly as `24GROUND-P63` left it — an unrelated
  self-reference clause elsewhere must not override the named subject (`-d`/`-f`'s own property,
  unchanged).
- **Every other axis-1 shape** — the remaining `absenceMarkers` entries (passive "was not mentioned", …)
  plus the three regexes (`absencePassiveNoMention`/`absenceBareNegMention`/`absenceExistentialNoMention`)
  — name no subject at all, so axis 2 may now be satisfied by a self-reference **anywhere in the claim**
  (any clause), closing `-g`/`-h`'s gap without touching `-d`/`-f`'s guarantee.

`assertsAbsence`/`absenceClauses` kept their existing shapes; added `clauseAbsenceShape` (axis-1
classification, three-valued: none/active-transitive/impersonal) and `clauseHasSelfReference` (axis-2
alone, factored out of the old `clauseAssertsAbsence`, which is removed).

`cmd/scd/verbs_gate.go` — appended the CONTRACT §2's eleventh/twelfth sentences (G-ABSCAP) and
thirteenth/fourteenth (G-ABSSCO) to `fixture-known-2`'s `Text`, in the frozen order; wired both new claims
into the `absencecap`/`absencescope` doors, self-cited, `Class: "measured"`, matching every existing claim
in both doors.

## Gates' state

```
$ CGO_ENABLED=1 go test -tags gate ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/... -v
--- PASS: TestGABSCAPa/b/c/d/f/g/h_...   (7/7, both units)
--- PASS: TestGABSSCOa/b/c/d/f/g/h_...   (7/7, both units)
ok   superconductor/gates/grounding-absence-cap     12.812s
ok   superconductor/gates/grounding-absence-scope   12.990s
```

## Regression

```
CGO_ENABLED=1 go test ./cmd/scd/... -run 'TestAssertsAbsence|TestAttribute_AbsenceCap' -v   all PASS (10 cases)
CGO_ENABLED=1 go build ./...                                                                clean
CGO_ENABLED=1 go vet ./cmd/scd/... ; go vet -tags gate ./cmd/scd/... ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/...   clean
CGO_ENABLED=1 go test ./... -skip TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR   all FAILs pre-existing, unrelated to this change
sh scripts/citations.sh --check                                                             violations=0
sh scripts/lineage.sh --check                                                               violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                           ok
```

The tree-wide run's FAILs (`TestGoldsetQuestions_WellFormed`, `TestP43Class_...`, `TestP43_...`,
`TestP48Controls_...`, `TestP48Domain_...`) are in `eval/` and `services/knowledge/`, named/open findings
unrelated to `cmd/scd/attribute.go`/`verbs_gate.go` — none reference the absence cap/scope mechanism or
either gate package, confirmed by reading each failure's own text. Not this unit's to fix.

## HOLES

Same residuals the CONTRACT itself names (§4, not newly discovered): the semicolon-separated
independent-preceding-clause arrangement, and the direct over-cap mirror of `-f` with the self-reference
clause trailing instead of leading, are not exercised by this amendment either — the classification split
built here (active-transitive vs. impersonal) generalizes to those arrangements too (same clause-scope
rule applies regardless of which delimiter separated the clauses), but that is not independently measured
here and the CONTRACT does not require it.

No objection to `GATES.md`/`CONTRACT.md` — the amendment's two new rows per unit were exactly what needed
building, nothing more.
