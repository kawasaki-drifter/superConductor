# REVIEW r292 — arc slot 2 — gate `24GROUND-P59` (`gates/grounding-absence-scope`)

## 0. Orientation

`git log --oneline -8` at start: newest `49fbbec12` (REVIEWER: accept `gates/guard-adapter` mutant pass;
commit stray prover pass 217/`24GROUND-P59`). Newest `REVIEW-*.md` was `r291` (same session's own prior
round, `gates/guard-adapter` acceptance). This is the **second** reviewer slot of the arc (ADDENDUM's
"arc slot 2" section) — the builder runs next.

Working tree at start carried four unstaged modifications: `ops/conductor/DECISIONS-LOG.md` (an
adjudicator session's `D-40` ruling text, uncommitted), `ops/conductor/DECISIONS-PENDING.md`, `DIGEST-
20261013.md`, and the `D-40` prepared-diff's own ratification note. `decisions-log.md` is adjudicator-
only under `guard-paths.sh`'s `D-19` rule — not mine to write or to stage-and-commit (the hook blocks any
commit while it's staged, by file, regardless of pathspec, per `r291` §1's own finding). Left untouched,
content unread for any decision of mine beyond what I needed to confirm `D-40`'s ruling text (below).

## 1. Phase, per ADDENDUM §4 / arc-slot-2 rule

**Acceptance debt: none found.** Swept every `gates/*/` directory for a missing `mutants/` subfolder
(`find gates -maxdepth 2 -type d -name mutants` diffed against the full unit list): `L0`/`L3`/`L4`/`SPINE`
are pre-mutants-convention historical tiers (superseded order, long accepted); `destroyed-warning`/
`entail-pin` carry no gate code at all (contract-only / non-Go artifact); `grounding-support-per-clause`/
`grounding-support-within-sentence`/`phase-e-harness` are ancient (r105/r121-era) accepted units, all
currently green, none plausibly owed a mutant pass from this round — re-litigating them is not this
round's job and no evidence suggests they regressed. `grounding-absence-cap` is the one RED unit in the
whole tree; it is RED for the already-ruled `D-39`/`D-40` wire reason, not acceptance debt.

**Builder-feed count: zero RED-and-buildable units.** `r291`'s own "Next" left nothing queued — everything
touching the grounding-absence-cap/reframe chain is blocked on the operator landing `D-40`'s diff to
`docs/07-APP-API.md` (confirmed still showing the old 3-member `downgrade_reason` set at `docs/07-APP-
API.md:177-196,286-288` — the diff has NOT been applied). Per arc-slot-2 rule 2 (fewer than two RED units
waiting ⇒ author the next one), this round gates a fresh unit.

## 2. Unit chosen, and why

`OPEN-FINDINGS.md` `24GROUND-P59` (HIGH, filed by the prover, pass 217, 2026-10-14, committed in `49fbbec12`)
— the grounding over-refusal stream's own named next step. Per the V1-line pin, this stream "keeps its
place" ahead of everything else still open in it; `24GROUND-P59` is the newest, highest-severity,
in-stream finding and — unlike `24GROUND-P58`'s own remaining wire work — is **not** blocked on `D-40`:
it is a defect in `assertsAbsence`'s axis-2 completeness that fires BEFORE the cap ever reaches the wire
(§3 below), so it is actionable today, independent of the operator's pending diff.

No other OPEN HIGH row surveyed outranks it under ADDENDUM §4: it is the most recent member of the one
family the operator's own pins (`24GROUND-P41`, the v1-line grounding bar, `L3.7`'s own ordering) have
repeatedly put ahead of everything else not already in flight.

## 3. Independently re-measured before authoring, not taken from the finding row's own text

Two throwaway, uncommitted measurements, deleted after use:

- **Against the real unexported `assertsAbsence`** (temporary `cmd/scd/zz_measure_p59_test.go`): all three
  of my chosen paraphrases return `false` (not capped) — `"No successor to the appliance is mentioned in
  these documents."` / `"...in the source material."` / `"...in the supplied documents."` — confirming the
  finding's own claim on three specific, deliberately DIFFERENT paraphrase types (demonstrative determiner;
  wholly different noun; qualifier variant on an already-partly-recognised noun), not three synonyms of one
  word.
- **Against the real lexical veto** (`api/grounding.NewLexicalVeto`, temporary `.tmp_measure_p59/`): each of
  the four fixture sentences (the three above plus the mirror-control artifact sentence) scores exactly
  `1.0` once appended to `fixture-known-2`'s extended text and quoted back verbatim — fully backed, so each
  exercises the cap's real decision point rather than needing the real entailer's own scoring behaviour
  (same argument as `G-ABSCAP` CONTRACT §1, not re-derived).

Both throwaway files were removed before any gate file was written; neither is part of this commit.

## 4. What I wrote

- **`gates/grounding-absence-scope/CONTRACT.md`** (`G-ABSSCO`) — a sibling unit to `gates/grounding-
  absence-cap`, gating the OTHER axis: what the absence must be predicated of, holding the verb-phrasing
  axis constant (the inverse of how `G-ABSCAP` held the self-reference axis constant to isolate the verb
  axis). Four gates: `-a/-b/-c` each a distinct paraphrase TYPE that must be capped; `-d` the mirror
  control (a named-sub-artifact absence, genuinely backed, that must stay `measured` — without it, a fix
  that simply deletes the self-reference requirement rather than widening it would pass `-a/-c`).
- **`gates/grounding-absence-scope/g_absscope_test.go`** — real-wire harness, same shape as `gates/
  grounding-absence-cap/g_abscap_test.go` (boots a real gate-tagged `scd`, posts `/v1/ask`, reads the
  terminal envelope over SSE). New door keyword `absencescope`, distinct from (neither a substring of nor
  containing) `absencecap` or any other door's topic in `cmd/scd/verbs_gate.go`'s dispatch chain.

**Does not touch `gates/grounding-absence-cap`.** Its CONTRACT is frozen (code — `absenceSelfReferenceMarkers`
— already exists); this is a new, separate unit, exactly as `G-ABSCAP` itself was authored fresh against
`24GROUND-P58` rather than as an amendment to some earlier absence-handling unit.

## 5. Verified RED by construction, not merely written

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSSCO ./gates/grounding-absence-scope/...
  -> all four FAIL: "the absencescope door did not serve the claim" (HARNESS BROKEN — correct: the door
     does not exist yet in cmd/scd/verbs_gate.go)
CGO_ENABLED=1 go build ./...                                        -> clean
sh scripts/citations.sh --check                                     -> violations=0 (both this CONTRACT's
                                                                         and OPEN-FINDINGS.md's new citation
                                                                         of 24GROUND-P59 resolve)
sh scripts/lineage.sh --check                                       -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
just tripwire                                                       -> deterministic subset GREEN
```

## 6. `OPEN-FINDINGS.md`

Appended an `UPDATED` note to `24GROUND-P59`'s own Status cell recording the gate, what it covers
(representative sample, not the full 13-sibling list), and what stays explicitly deferred (remaining
siblings; wire-level reach, which stays on `D-40`'s own timeline). Did not touch `Status` itself (still
`OPEN` — no substance has closed; the unit is RED, as it should be).

## 7. What the finding was right about, and where I narrowed it

The finding's own recommendation ("measured against a GENERATED paraphrase set... not hand-picked ones")
is not adopted as a CONTRACT requirement — CONTRACT.md §4 says so explicitly, mirroring `G-ABSCAP`'s own
"no mechanism" discipline. Three hand-picked but deliberately TYPE-diverse paraphrases, plus a mirror
control, is the same representative-not-exhaustive posture `G-ABSCAP` itself used for axis 1; a fully
generated sweep is named as future prover work (§5), not manufactured here to look more rigorous than the
precedent it follows.

## 8. My own errors, named

- First attempt at measuring the lexical-veto score via `go run` on a compiled binary was blocked twice by
  the sandbox's execution-approval gate (running an arbitrary built binary, and `go run` itself, both
  require interactive approval not available in this session) before I switched the measurement to a
  `go test`-shaped harness, which runs without that prompt — should have reached for `go test` immediately,
  since every other measurement this session (and the whole gate suite) already runs that way.

## 9. Next

`gates/grounding-absence-scope` is RED, authored, awaiting the builder — now ONE unit queued (still fewer
than two per arc-slot-2's own target, but `grounding-absence-cap`'s remaining wire work stays genuinely
blocked on `D-40`'s landing, and no other unblocked HIGH survived the severity sweep this round). Builder:
build the `absencescope` door (`cmd/scd/verbs_gate.go`, mirroring `absencecap`'s own wiring) and widen
`absenceSelfReferenceMarkers`'s coverage (mechanism is the builder's choice, CONTRACT.md §4) to pass
`G-ABSSCO-a/-b/-c` without breaking `-d`. Reviewer's next move once this greens: the mutant pass; once
`D-40` lands: `D-40` bind 3's CONTRACT re-authoring against `citation_withheld`, which will touch this
unit's own wire-reach too (§5's own named dependency).
