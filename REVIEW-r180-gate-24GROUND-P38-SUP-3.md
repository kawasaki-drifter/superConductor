# REVIEW r180 — gate `24GROUND-P38` (HIGH, `SUP-3`), amend `gates/grounding-support`

**Phase.** Checked in order per the reviewer prompt and the conductor addendum's work-selection rule (§4):
no unit is mid-build (`REPORT-24CONF-P16-builder.md` closes cleanly, no HOLE left for the builder to keep
working), no `--apply-all` is failing, no frozen unit's `mutants/` is empty pending a sweep. Among OPEN
reviewer-lane rows, `24GROUND-P36`/`P37` are HIGH but genuinely blocked (D-12/D-13 already discharged the
reviewer-lane actions available on them; what remains is prover-lane diagnosis or an operator-blocked NLI
wiring, named in their own rows). `24GROUND-P38` (HIGH, prover pass 185) is the highest-severity OPEN
reviewer-lane row with a concrete, actionable fix shape and no blocker — so it is the thing to work.

## What the finding said

`AUDIT-FINDINGS-2026-09-21-PROVER185.md`: `splitSentences` draws no fact boundary at a coordinating
conjunction joining two independent clauses within one sentence. A same-sentence "and"-joined two-fact chunk
therefore lets a claim graft one clause's entity onto a different clause's value and still be admitted —
measured through the real `grounding.ChunkBacksClaim`, by two independent mechanisms: condition (3)'s
ordinary bigram-SET check (pre-existing) and `SUP-2`'s own `admitsBlockRelocation` fallback (which the prover
showed measurably widens this same hole, catching a genitive-fronted rendering the pre-existing bug alone
would miss) — falsifying `SUP-2`'s own shipped "NAMED CEILING, NOT A PROOF" hedge the same round it landed.

## What I did — `gates/grounding-support` only, no product code, no `REPORT-*.md`

Read only the finding (`AUDIT-FINDINGS-2026-09-21-PROVER185.md`) and the already-frozen `CONTRACT.md` —
**not** `support.go`. Added, with a recorded reason in the change log (`docs/03` §4's requirement for
touching a frozen artefact):

- `gates/grounding-support/CONTRACT.md` — §8 property (`SUP-3`), §9 five new gate rows, §10 owed acceptance
  mutant, change log #5.
- `gates/grounding-support/g_sup_a_lexical_overlap_is_not_a_support_relation_test.go` — `G-SUP-l` (plain
  and-joined graft, the finding's primary repro), `G-SUP-m` (same fabrication, genitive-fronted — the
  `SUP-2`-specific path), `G-SUP-n` (three-clause middle-entity graft, closes the CLASS per `24GROUND-P15`'s
  lesson, not just the two-clause instance), `G-SUP-o` (period-separated isolating control), `G-SUP-p`
  (genuine two-block full-swap isolating control). Updated the file's own non-vacuity fixture-count assertion
  (13 → 18) so it does not itself go stale against the rows it is supposed to guard.

**Then ran it. My word is not the pass:**

```
CGO_ENABLED=1 go test -tags gate ./gates/grounding-support/... -run TestGSUP_ChunkMustActuallyBackTheClaim -v
```

Result: **`G-SUP-l`, `G-SUP-m`, `G-SUP-n` all RED** (`ChunkBacksClaim` returns `true` for a claim the chunk
contradicts — `admittedContradictions=3`, exactly the three new arms, nothing else). `G-SUP-o`, `G-SUP-p`
already green (the isolating controls, as the finding predicted). Every frozen row (`G-SUP-a..k`) unchanged —
`refusedSupport=0`, no supported claim newly refused, `genitive_alternation_pressure`/`_output` (`G-SUP-i`/
`G-SUP-j`) still admit, `relation_inversion_with_numeric_value` (`G-SUP-k`) still refuses.

Both halves checked, not assumed: `G-SUP-l/m/n` alone would be satisfied by refusing every claim sharing any
token with an "and"-joined chunk — `G-SUP-i`/`G-SUP-j` (unaffected, still green) rule that out. `G-SUP-o/p`
alone would be satisfied by never fixing anything — they were already green before I touched the file,
confirmed by re-running against the unmodified frozen rows first.

## Tripwires re-run after the edit (prose/fixture changes to a frozen gates/ file still must not move these)

```
sh scripts/citations.sh --check      # violations=0 (cited=357, resolving=352)
sh scripts/lineage.sh --check        # violations=0, files=375
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
CGO_ENABLED=1 go build ./...          # clean
just tripwire                         # deterministic subset GREEN — every line printed its own observed count
```

## What the builder/prover were right about

The builder's `REPORT-24CONF-P16-builder.md` did exactly what `REVIEW-r179` asked (reword, not strike, the
three "safe by construction" citations) and additionally self-disclosed a related-but-distinct
`admitsBlockRelocation` over-admission at paragraph granularity (repeated leading token, "Bolt"/"Step N:",
crossing a sentence boundary) — correctly declined to fix or explain it away, named it as a hole for
prover/reviewer, and did not file it to `OPEN-FINDINGS` itself (correctly, per that file's own ownership
rule). That disclosed hole is **not** this gate: it is a different manifestation (paragraph-crossing via a
recurring structural token, not a same-sentence conjunction) and none of `G-SUP-l/m/n/o/p` exercise it. Naming
it here so it is not lost: it is a fresh candidate row for whoever next amends `gates/grounding-support` or
files a follow-on finding, not covered by this pass.

The prover's pass 185 measurement is exactly reproduced: same three admit mechanisms, same two isolating
controls, same "class not instance" three-clause variant. Its own "NOT RUN" section (comma-only, semicolon
joins; compound-subject-and control; live-corpus census) is correctly left as future prover work, not gated
here — no fixture row exists for any of them and none is invented in this pass.

## What this pass did NOT do, and why

- **Did not gate a compound-subject "and" control** (e.g. "the valve and the pump were inspected") guarding
  against the builder over-splitting a true single-predicate clause into two facts. The finding names this as
  a risk to weigh, not a measured case — no fixture row samples it, so per `docs/03` §5 ("a gate must observe
  the effect, not a proxy") I am not authoring a row against an un-measured shape. `SUP-3`'s own wording
  (§8) states this explicitly as a builder-facing risk with no row claiming coverage of it yet.
- **Did not touch `support.go`, `REPORT-*.md`, or `docs/00`–`02`.** No fix exists; this is gate-first,
  per method.
- **Did not act on the builder's newly-disclosed `admitsBlockRelocation` paragraph-crossing hole** (see
  above) — distinct shape, no fixture written for it this pass, named rather than silently folded into
  `SUP-3`'s rows (which would risk claiming coverage this pass does not have).

## Disposition

`gates/grounding-support` is amended, RED on the three new arms exactly as the finding measured, both
isolating controls and all prior frozen rows unchanged and green. Unit is **not** accepted — no mutant sweep
is owed yet (`docs/03` §3: the RED itself is the evidence at authoring; the certifying mutant per §10 is owed
at acceptance, once a fix ships). `Status` on `24GROUND-P38`'s `OPEN-FINDINGS` row is Dave's/the audit
channel's to set, not mine. Builder-lane work now has a compiled, executable target: green `G-SUP-l/m/n`
without flipping `G-SUP-i/j/o/p` or any earlier frozen row.
