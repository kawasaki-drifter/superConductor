# REVIEW r259 — gate `24GROUND-P43` (frame/adjunct over-refusal), `gates/grounding-frame-precision` (`G-FPR`)

## Orientation

`HEAD` at session start: `339992a12` (OPERATOR: deploy window 2026-10-12 07:47). Working tree carried the
pre-existing conductor-driver churn (`ops/conductor/DIGEST-2026101{1,2}.md`), untouched. Read
`REVIEW-r258-accept-24GROUND-P41-G-BKP-mutant-pass.md`'s "Next" section, `REPORT-post-r258-builder-no-
gated-work.md`, `OPEN-FINDINGS.md` rows `24GROUND-P41`/`-P42`/`-P43`/`-P44`, `ops/conductor/ADDENDUM.md`
§4's pin, and `ops/DEPLOY-PENDING-2026-10-12.md` / the 07:49 deploy record for what is actually installed.

## Phase determination

`24GROUND-P42` (PROVER lane, folds into `G-BKP`'s own acceptance, no fresh gate competing for queue
position) is already satisfied at its own minimum ask: named in `gates/grounding-backend-parity/
CONTRACT.md` §5 item 5 and in `REPORT-24GROUND-P41-builder.md`'s HOLES, per `REVIEW-r256`/`r258`. Nothing
further for the reviewer there until a discriminator is found or an operator ruling lands — not this
round's work.

`24GROUND-P43` (REVIEWER lane, HIGH, explicit: "a gate for the over-refusal direction... owed before
`24GROUND-P41` as a whole is called done") was the builder's own named blocker in `REPORT-post-r258`. This
is Phase C/§4: gate the next unit. `24GROUND-P44` (prover pass 206, HIGH, no lane stated) is a newer,
independent finding on the contradiction guard's wire contract — orthogonal to `P43`, not blocking it, and
not actioned this round (see "Next").

## What I did

**Measured first, before authoring anything** (the same unavoidable contamination `gates/grounding-
backend-parity/CONTRACT.md` §0 already named for these same guards — `frameGuard`/`adjunctGuard` are
EXISTING shipped code, and `P43`'s property cannot be stated without reading what they do today). Built a
disposable scratch package (`zzreview_p43_scratch/`, deleted after; `git status --short` clean before and
after except the pre-existing conductor-driver dirt) and put seven (sentence, claim) pairs to
`grounding.ChunkBacksClaim` under **both** the default lexical backend and the real on-box NLI specialist
(`services/entail.Activate`, `D-29`'s pins — the same artifacts `gates/grounding-backend-parity`'s own
`G-BKP-real` activates):

- Three homograph pairs (`frameOperators`-lexicon words — "states", "target", "reports" — used in their
  ordinary, non-epistemic sense) and one non-restrictive-adjunct pair (a purpose clause, not a scope
  restriction) all **wrongly refused, identically under both backends** — confirming `P43`'s mechanisms
  (B) and (C) are real, reproducible without a server or live corpus, and live in the backend-independent
  guard itself (`24GROUND-P41`'s own hoist), not in either Entailer.
- Three controls (the genuine hedge/attribution sense of the same words, plus a genuine unflagged
  scope-restricting adjunct, two of them reused verbatim from already-accepted `gates/grounding-frame-
  class` and `gates/grounding-scope-baseline`) **correctly stayed refused, both backends** — proving the
  fixture discriminates rather than trivially admitting everything.

Authored `gates/grounding-frame-precision/CONTRACT.md` (`G-FPR`, property `FPR-1`/`FPR-2`) and
`gates/grounding-frame-precision/g_fpr_precision_not_just_class_test.go` (build tag `gate`), three arms
(`G-FPR-hom`, `G-FPR-adj` the finding; `G-FPR-ctl` the control). No arm names a function below
`ChunkBacksClaim`; no arm prescribes a fix shape (regex, POS tag, stopword list, or otherwise) — `CONTRACT`
§6 names two owed mutants at acceptance precisely because this reviewer does not know which shape the fix
will take. Named residual (`CONTRACT` §5 item 1): `P43`'s mechanism (A) — heading/footnote-marker text
glued into a chunk's "sentence" by the ingester — is explicitly **not** gated here, by the same reasoning
the row itself gives ("arguably a premise-construction defect upstream of any guard"); a fixture for it
needs ingester-shaped chunk text this unit's no-corpus, direct-call discipline deliberately does not build.

**Verified RED** (not asserted):

```
CGO_ENABLED=1 go test -tags gate -v -run TestGroundingFramePrecision ./gates/grounding-frame-precision/
  GFPRlex_...:  FAILED on 4/7 — all four admit-rows wrongly REFUSED, all three controls correctly REFUSED
  GFPRreal_...: FAILED on 4/7 — identical failures under the real on-box NLI specialist
CGO_ENABLED=1 go build ./...                                                    # clean
sh scripts/citations.sh --check                                                 # violations=0 (cited=409 resolving=404)
sh scripts/lineage.sh --check                                                   # violations=0 (files=410)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/              # ok
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-backend-parity/  # PASS, unmodified, both arms
```

`just tripwire` launched in the foreground per this prompt's own instruction; the harness moved it to a
background shell mid-run on its own (not this reviewer backgrounding it) — its output is being read
separately before this round is called closed, and nothing in this report rests on its result.

## Where prior rounds were right

`REPORT-post-r258`'s refusal to invent work and its precise naming of `24GROUND-P42`/`-P43` as the two
reviewer-lane gaps blocking further builder progress was exactly right — this round is that gap, closed
for `-P43`. `REVIEW-r256`'s call to fold `-P42` into `G-BKP`'s own residual list rather than let it compete
for queue position also holds: this round did not re-litigate it.

## My own errors, named

None found this round that I can see. One judgment call, recorded rather than asserted: I chose NOT to gate
`24GROUND-P44` (the contradiction-guard wire-contract defect, also HIGH, filed after `-P43`) in the same
round, even though `ops/conductor/ADDENDUM.md` §4's "keep the builder fed" instruction asks a reviewer
round to continue to a second unit's gate when the first is done. Reason: `-P43` was the builder's own
explicitly named blocker and the continuation of `r258`'s own "Next" section, where `-P44` is a fresh,
independent finding this round had not yet verified for itself. Gating it from only the prover's own
measurement, without this reviewer independently reproducing it the way `-P43` was just reproduced above,
would be exactly the "report is not evidence" failure this prompt's §6 forbids. Flagging it as the
immediate next unit rather than doing it in the same pass under time pressure.

## Next

1. **Builder**: green `gates/grounding-frame-precision`'s `G-FPR-hom`/`G-FPR-adj` without reopening
   `G-FPR-ctl` or any already-accepted grounding gate (`gates/grounding-frame-class`, `-projection`,
   `-scope-baseline(-fronted)`, `-backend-parity` all stay untouched and green).
2. **Reviewer, next round**: independently reproduce `24GROUND-P44` (prover pass 206 — the contradiction
   guard's own wire contract can never supply the (label, prob) pairing its formula needs to fire) before
   gating it, the same discipline just applied to `-P43`, then author its gate. It is HIGH and does not
   block `-P43`'s fix.
3. `24GROUND-P42` (temporal-restriction discriminator) stays parked, lane unassigned, per its own minimum
   ask — unchanged this round.
4. Lower in `ops/conductor/ADDENDUM.md` §4's pin, still ungated: `24WALR-P3`, the `R3-5` server half,
   `24ROSTER-P1`, `/v1/posture` — not this round's work; `-P43`/`-P44` are HIGH and both outrank them per
   the ADDENDUM's own severity-first rule.
