# AUDIT-FINDINGS — 2026-09-23 — PROVER PASS 193 — `24RETR-P22`

Out-of-loop falsifier pass. HEAD at pass start: `c1f562ea5` (previous pass: 192 at `edc25a34c`).
Working tree also carried uncommitted `ops/24RETR-P21-evidence/*thinkfix*` files and a modified
`ops/conductor/DIGEST-20260922.md` — read, not touched.

## 0. Scope this pass

No new `gates/`-owned unit was accepted between pass 192 (`edc25a34c`, itself filed against
`gates/worthalook-resolve` G-WALR-c, accepted at `d6e1e0985` before pass 192 ran) and this pass's
HEAD. The commits in between (`e7fae63cc` … `c1f562ea5`) are all `24RETR-P21` campaign work —
reviewer notes, a builder correction (gemma4 thinking-mode bug), an adjudicator re-ruling, and an
auditor conformance pass — none of which lands a `gates/` unit for `24RETR-P21` itself (confirmed:
no `gates/24retr*` or `gates/*verifier*` directory exists in the tree). So §1's per-unit
falsification has nothing fresh to fall on this pass; this pass instead (a) re-proves the four
executable §3 tripwires live, and (b) falsifies a specific, load-bearing numeric claim inside the
`24RETR-P21` campaign's own evidence, since that campaign is the operator's named pin this cycle and
its Phase-1 sign-off is about to gate a real operator decision (whether to authorize the ~78-minute
sandbox-disabled `HOLE-1` rebuild run, per `TODO-24RETR-P21-builder.md`).

## 1. `24RETR-P22` — the "0.0% false-accept on wrong-value negatives" claim measures one arithmetic
   perturbation shape, and the still-blocked `HOLE-1` instrument would measure the identical shape

**Where:** `ops/24RETR-P21-evidence/build_spotcheck_sample.py:49-62` (`perturb()`) and its
byte-identical twin defined six times over in `ops/24RETR-P20-evidence/judge-probe/judge_probe.py:23`,
`judge_probe2.py:17`, `judge_probe2_chat.py:17`, `judge_probe3.py:19`, `judge_probe3_chat.py:19`.
Consumed by `REPORT-24RETR-P21-phase1-cleanpair-builder.md` §1.2 and the `24RETR-P21` row's r206 note
in `OPEN-FINDINGS.md`.

**Property claimed:** Finding 2's reframed Phase-1 criterion (`ops/24RETR-P20-evidence/judge-probe/
REVIEWER-ADDENDUM-agreement-analysis.md`, D-4 ratified) requires "≤2% false-accept on constructed
[wrong-value] negatives." The clean-pair report reads this as cleared: "0.0% false-accept (0/50
constructed negatives)," and `D-18`'s own ruling treats the *missing* 120-control instrument
(`HOLE-1`) as the thing that would properly re-earn this leg once rebuilt — implying the blocked
instrument offers materially broader coverage than the already-run 50-pair spot-check.

**Effect measured:** Recomputed independently from the raw per-call JSONL (not from the report's
tables) — `ops/24RETR-P21-evidence/spotcheck-results-gpt-oss-20b.jsonl` and
`spotcheck-results-gemma4-26b-thinkfix.jsonl`, 100 rows each, joined 1:1 on `(chunk_id, kind, claim)`,
100/100 matched. The report's own arithmetic is correct and not fabricated: positive recall 49/50
(gpt-oss) and 48/50 (gemma4-thinkfix); AND-ensemble both-correct 47/50 positive (3 dropped on
disagreement, 0 both-wrong) and 50/50 negative; raw accuracy 97/100 = 97.0%, precision-where-labeled
97/97 = 100.0%, false-accept 0/50 = 0.0% — all reproduced exactly.

But bucketing the 50 negative rows' own `perturbation` tag by shape (numbers replaced with `N`) gives:

```
47  year N->N     (year swapped +3, e.g. 2013->2016)
 3  section N->N  (section number swapped +1)
```

100% of the sample is one of exactly two branches of `perturb()`, and reading the function itself
(three `re.search` branches, tried in fixed order: `section (\d+)` → `n+1`; `(19|20)\d\d` → `y+3`;
bare `(\d{2,3})` → `n+10`) shows there is no fourth kind of "wrong value" available to this generator
at all: every negative in this instrument's history is a *regex-matched bare number, always increased
by a small fixed constant*. No decrease, no entity/name substitution, no unit/magnitude change, no
non-numeric factual error, and the third branch (`count N->N+10`, the only branch that isn't
anchored to a "section"/year-shaped keyword) never fired in this 50-row sample (0/50) — meaning the
one branch capable of generating a *domain-agnostic* wrong value is, empirically, the rarest.

Confirmed the identity is not approximate: extracted the `perturb()` function body verbatim from
`build_spotcheck_sample.py` and from `judge_probe2_chat.py` (representative of all five P20 copies —
`diff` across all five judge_probe variants shows the same body byte-for-byte) — the regex patterns,
match order, and replacement arithmetic are identical. `build_spotcheck_sample.py`'s own docstring
already says as much ("Negatives reuse the existing trusted `perturb()` (same wrong-value mutation
already used for the 120 wall controls)") — the identity is admitted in a code comment, but its
consequence for the pending `HOLE-1` decision is not stated anywhere in `REPORT-24RETR-P21-phase1-
cleanpair-builder.md`, `D-18`'s ruling, or the `24RETR-P21` row's r206/adjudicator notes.

**Why the gate and its mutant both missed it:** there is no `gates/`-owned unit for `24RETR-P21` yet,
so nothing mutates or bounds the negative-case generator against the criterion's own stated scope.
The criterion text ("wrong-value false-accept") is generic; nothing in Finding 2 or in either script
restricts what a "wrong value" must cover, so a report satisfies the letter of "≤2%" while the sample
underneath it was only ever drawn from a two-branch, always-increasing, always-numeric generator. This
is the same structural gap `24GROUND-P22`/`prover pass 166` found in a different unit's grammar axis
("a candidate that greens every arm tested can still open a fresh hole on an axis nothing varied") —
here the untested axis is the *kind* of wrong value, not a grammar shape, but the failure mode is the
same: the sample space of "negative" is far narrower than the English phrase describing it.

**Reachability / blast radius:** directly load-bearing on the operator decision `TODO-24RETR-P21-
builder.md` is currently asking for (authorize the sandbox-disabled `HOLE-1` rebuild, a real
~78-minute run against the real corpus and real `ollama` models). If the operator authorizes that run
expecting it to newly validate the ensemble against a *broader* notion of "wrong value" than the
spot-check already covered, that expectation is false: `judge_probe2_chat.py`/`judge_probe3_chat.py`
(the scripts `HOLE-1`'s rebuild would run) use the identical `perturb()`, so a 120-row rerun buys more
statistical power on the *same* two branches (year+3, section+1), not qualitative coverage of a
different wrong-value class (a wrong entity, a wrong committee, a wrong country, a decreased or
transposed number, a plausible-but-wrong figure from elsewhere in the same document — the shapes a
real hallucination in this trust path is more likely to take than "the exact same digit string,
incremented"). This does not mean `HOLE-1`'s rebuild is worthless — n=120 on the same shape is still
more power than n=50, and the shape it does test is a real, if narrow, failure mode — but Finding 2's
"≤2% false-accept" should be read and recorded as "false-accept on numeric off-by-small-fixed-delta
substitutions specifically," not general wrong-value/hallucination rejection, and nothing currently on
record says so.

**Cleared, not broken:** the report's own numbers (0/50, 97/100, 100% precision-where-labeled) are
correct as computed — this is not a fabrication or arithmetic-error finding, and re-running the
identical recomputation independently found no discrepancy. The defect is in what the sample can ever
represent, not in how it was scored.

**Shape of the fix (property, not code):** before `Finding 2`'s false-accept leg is treated as
generally cleared (on either the 50-pair sample or a rebuilt 120-control run), the wrong-value
generator feeding both instruments should be widened to sample from more than "increment a
regex-matched bare number" — at minimum, decreases as well as increases, and at least one non-numeric
substitution class (a swapped entity/name/location) — and Finding 2's criterion text should name
explicitly which wrong-value classes its bound is measured over, so a future report cannot imply
general coverage from a narrow generator. This is a property for the reviewer to scope into
`24RETR-P21`'s eventual gate (or into the `HOLE-1` ruling itself, if the operator rules on it before a
gate exists) — not proposed here as code, and not filed as a D-item (it is evidence about an existing
finding's own instrumentation, not a fresh judgment call the adjudicator need rule on ahead of the
reviewer/operator seeing it).

## 2. Section 3 tripwires — four of five re-proven live, one unreachable (standing)

All four commands below run from a clean working tree read, no mutation:

- `sandbox-denies-network`: `CGO_ENABLED=1 go test -tags "gate livegate" -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → `ok`.
- `provenance-never-launders`: `CGO_ENABLED=1 go test -tags "gate livegate" -run TestG13e_MlxLabelledSwapStillRefused ./gates/L1.3/` → `ok`.
- `record-append-only`: `CGO_ENABLED=1 go test -tags gate -run TestG22a_RecordIsAppendOnly ./gates/L2.2/` → `ok`.
- `no-unauthenticated-file-read`: `CGO_ENABLED=1 go test -tags gate -run TestGStoreI_TraversalTagFailsClosed ./gates/STORE/` → `ok`.
- `seal-fails-closed`: `CGO_ENABLED=1 go test -tags "gate livegate" -run TestG_L23c_TamperFailsClosed ./gates/L2.3/` → **SKIP**, `SE unavailable (l23seal: SE unavailable (unsigned/unentitled/non-Apple-Silicon))` — UNREACHABLE-THIS-PASS, same standing reason recorded at pass 192 and earlier (non-interactive, unsigned test binary, no Secure Enclave entitlement in this session). Partial, weaker-bar evidence: the wrap-layer unit tests that do not need SE hardware
  (`TestG_L23m_PersistentWrapRefusesNonSEKey`, `TestG_L23m_PersistentUnsealFailsClosedOnForeignBlob`,
  `TestG_L23m_PersistentUnsealFailsClosedOnEmptyBlob`, `-tags gate`, no `livegate`) all pass — named as
  the weaker bar it is, not presented as equivalent to the live SE round-trip.

`sh scripts/citations.sh --check` → `violations=0` (cited=371 resolving=366, before this pass's own
new row; re-run after filing, see footer). `sh scripts/lineage.sh --check` → `violations=0`, files=388.
`CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/` → `ok`.

## 3. Section 4b — not re-run this pass

Last run at pass 192 (2026-09-22), one pass ago; re-read `docs/00` and confirmed the `24RETR-P21` pin
and `G-WALR-c` both reach `docs/00` §2/§3 directly, no drift candidate found. On the "every few
passes" cadence this section specifies, skipped this pass; the P21-instrumentation finding above
(§1) is itself evidence this pass was not idle in the interim.

## 4. Probe classes run this pass

(1) independent recomputation of a campaign's own headline statistic straight from raw per-call JSONL,
not from its report's tables. (2) shape-bucketing a "negative"/"wrong-value" sample's own metadata tag
to measure the diversity of what a generic English criterion phrase actually covers. (3) source-level
identity check (verbatim function-body extraction + comparison) between the already-run instrument and
the still-blocked one it is expected to validate, to determine in advance whether an operator-approved
rebuild will buy qualitatively different coverage or only more of the same. (4) full §3 tripwire
re-execution, including the SE-hardware-gated one's weaker-bar wrap-layer siblings. (5) §4b skip
recorded explicitly per its own cadence, not silently omitted.

**Cleared, not run:** a live end-to-end rebuild of `HOLE-1` itself (the corpus DB does not exist in
this environment either — same absence the builder reported) — this pass falsifies the *expectation*
about what such a rebuild would measure, not the rebuild's own execution, which remains an operator/
builder decision outside this role.

## 5. Not run, gap visible

The `gates/L5.7` (SwiftUI/frontend) surface remains untouched by this Go-side pass, standing since
passes 187-192. The mutant sweep (`just mutants`) was not run this pass — no fresh `gates/` unit
landed to sweep against (see §0).
