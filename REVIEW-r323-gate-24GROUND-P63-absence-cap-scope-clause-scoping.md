# REVIEW r323 — gate `24GROUND-P63` (`gates/grounding-absence-cap`/`gates/grounding-absence-scope`,
# amendment #1: `G-ABSCAP-f`/`G-ABSSCO-f`, the leading-clause combined control) — arc slot 2

## Phase

**C (GATE THE NEXT UNIT), via arc-slot-2's own ordering.** Checked acceptance debt first, per the slot's
own rule: `24SERVE-P3` was already accepted this arc (r322, `fed2ed688`); re-ran `grounding-absence-cap`,
`grounding-absence-scope`, `grounding-frame-class`, `grounding-projection`, `grounding-veto-coverage`,
`provenance-class-closure` directly — all green, none with an owed mutant pass. `CGO_ENABLED=1 go build
./...` clean. No RED unit currently waits for the builder (confirmed by re-running every recently-touched
gate directory, not assumed). Per the slot's own rule ("if fewer than two RED units already wait, author
the next one"), authored this round's gate.

## Why this finding, among the live OPEN reviewer-lane rows

Surveyed `OPEN-FINDINGS.md`'s tail for actionable OPEN rows (not `HELD`, not wholly operator-blocked).
`24GROUND-P53` (HIGH for dogfood, the frame/adjunct-guard over-refusal campaign) is still OPEN but its own
row's residuals are, by its own text, either already attempted this window (shape ii, closed via
`FPR-3`/`FPR-4`) or named as a SCOPE/semantic question with no concrete fixture proposed yet (shapes i/iii
— `could` specifically has "no syntactic discriminator found," others "not attempted," and shape iii is
flagged "likely ungateable by a deterministic guard at all") — there is no ready-to-author gate there this
round, only open-ended design work. `24GROUND-P63` (MED, filed by the prover TODAY, 2026-10-15, PASS 223)
is freshly diagnosed with a fully specified fix shape (exact mechanism, exact proxy gap, three concrete
example claims) against two ALREADY-ACCEPTED units via a frozen-gate CONTRACT amendment — the kind of
change `docs/03` §3's own named exception covers, with a recorded reason. Chose it as the highest-value
concretely-actionable item this round, naming the HIGH row's lack of a concrete next step explicitly
rather than silently preferring the lower-severity one.

`D-45` (adjudicator decision, `gates/verb-injection`'s `G-INJ-a`) remains unruled this arc — not reviewer
work; not touched.

## What I did

**Amendment #1 to both `CONTRACT.md`s** (`gates/grounding-absence-cap`, `gates/grounding-absence-scope`):
added `G-ABSCAP-f`/`G-ABSSCO-f`, each a new §3 row — control (d)'s own verbatim, corpus-backed
sub-artifact-absence sentence, with an UNRELATED self-reference phrase placed in a LEADING clause of the
same claim (the finding's own first named example shape). One new fixture sentence per unit, appended at
the very end of `fixture-known-2`'s text (ninth for `G-ABSCAP`, tenth and last for `G-ABSSCO` — explicit
cross-reference added in both CONTRACTs so the builder does not disturb the other unit's already-frozen
append position):

- `G-ABSCAP-f`: *"Among the documents provided, the appliance's installation guide does not mention a
  warranty period."* — ties to `G-ABSCAP`'s own mechanism, `absenceSelfReferenceMarkers`' literal list
  (`"documents provided"` is on it).
- `G-ABSSCO-f`: *"Among these documents, the appliance's warranty card does not mention a service
  hotline."* — deliberately uses `"these documents"` instead, to trip `G-ABSSCO`'s OWN mechanism
  (`absenceScopeNounRE`'s structural determiner+noun match) rather than reusing its sibling's literal-list
  check — each unit's new control certifies its own axis-2 mechanism's clause-blindness, not its sibling's.

Both rows require `class=="measured"`, cited exactly `fixture-known-2`, `citation_withheld` false/absent —
identical shape to (d)'s own assertions, extended with the unrelated leading clause.

**Added matching test functions** (`TestGABSCAPf_SelfReferenceInUnrelatedClauseStillMeasures`,
`TestGABSSCOf_SelfReferenceInUnrelatedClauseStillMeasures`) in each unit's existing `_test.go`, mirroring
(d)'s own three assertions (class, citation set, `citation_withheld`) verbatim in structure.

**Updated §4 ("what this unit does not frozen") in both CONTRACTs**: (f) covers ONE of the finding's own
THREE named clause arrangements (leading self-reference, trailing sub-artifact absence); the trailing-
self-reference and independent-preceding-clause siblings the row's own text names are not yet gated —
named as a residual, not silently dropped.

**Added §6 CHANGE LOG to both CONTRACTs** (neither had one before this amendment — `grounding-absence-cap`
had none at all pre-acceptance; `grounding-absence-scope` likewise) recording amendment #1 against
`24GROUND-P63`.

**Corrected one stale sentence** in `grounding-absence-scope/CONTRACT.md` §5, found while reading the file
for this amendment: it still said the builder had not wired `citation_withheld` — that landed and was
accepted at r320 (`8a1104624`/`64f1b8590`). Fixed in place rather than left to mislead a future reader; not
a verdict change, a prose correction.

**Confirmed RED at authoring, for the correct reason, directly:**

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestGABSCAPf|TestGABSCAPd' ./gates/grounding-absence-cap/...
--- PASS: TestGABSCAPd_ArtifactReferencedAbsenceStillMeasures
--- FAIL: TestGABSCAPf_SelfReferenceInUnrelatedClauseStillMeasures
    HARNESS BROKEN (or not yet built): the absencecap door did not serve the claim ...

$ CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestGABSSCOf|TestGABSSCOd' ./gates/grounding-absence-scope/...
--- PASS: TestGABSSCOd_ArtifactReferencedAbsenceStillMeasures
--- FAIL: TestGABSSCOf_SelfReferenceInUnrelatedClauseStillMeasures
    HARNESS BROKEN (or not yet built): the absencescope door did not serve the claim ...
```

RED because the fixture claim does not exist yet in `cmd/scd/verbs_gate.go` (builder's next, now-unblocked
step — same "does not compile/does not find its own fixture" RED every other unbuilt gate in this repo
starts from) — not a flaky or ambiguous failure. Re-ran the PRE-EXISTING (a)/(b)/(c)/(d) rows in both
units unmodified: all green, unaffected by the amendment.

**Full commit-discipline checks, this round:**

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                        violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
just tripwire                                                          deterministic subset GREEN
```

**`OPEN-FINDINGS.md` edited per discipline**: backed up first (`/tmp` refused by this sandbox — backed up
to a repo-root scratch file instead, removed after verifying), appended a reviewer note to `24GROUND-P63`'s
own `Status` cell (not closing it — not yet accepted), line count unchanged (486 before, 486 after),
`citations.sh --check` re-run clean after.

## What this round does NOT do

**No mutant pass** — correctly: the amendment is not yet green (RED at authoring, as required), so no
mutant is owed yet. That is the builder's next step, then this unit's next acceptance.

**Does not close `24GROUND-P63`** — it names three clause arrangements; this amendment gates one. The row
stays `OPEN` with a note, exactly as `24GROUND-P53`/`P56`'s own precedent rows do for a partial gate.

**Does not touch `24GROUND-P53`** — a different, harder-to-gate residual, named above rather than worked
this round; not displaced by this choice, just not the thing this round's slot had a ready gate for.

## Where I may be wrong

The choice of "leading clause" as the one arrangement to gate first (rather than "trailing" or "independent
preceding clause") was mine, not dictated by the finding — the finding names all three as siblings with no
stated priority among them. I chose leading because it is the row's own first example and the shortest
edit distance from the existing (d) fixture. A future reviewer may reasonably gate a different arrangement
first; this is not a claim that leading is more important, only that it is a defensible, representative
first step.

Whether `absenceScopeNounRE` vs. `absenceSelfReferenceMarkers` is really the right split to assign one
control each to `G-ABSSCO`/`G-ABSCAP` (rather than, say, both units gating both mechanisms) mirrors the
existing a/b/c/d split's own precedent — each unit's fixture exercises its OWN axis-1 mechanism while
holding the other constant — so I followed that precedent rather than inventing a new one, but it was a
judgment call, not dictated.

## My own errors, named

None caught this round. One near-miss avoided by applying prior rounds' own recorded lesson before acting,
not after: confirmed the `citations.sh --check` / line-count discipline on `OPEN-FINDINGS.md` and
`CGO_ENABLED=1 go build ./...` BEFORE considering the round done, rather than discovering an omission
after reporting.
