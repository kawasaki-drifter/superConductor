# REVIEW-L0 — gate the recovery decision core (L0.1 · L0.2 · L0.3)

**Phase C (gate the next unit).** State read first: every built unit (D0, L2.1, L2.2, SPINE S.1–S.6, L3
skeleton, L1.1) is accepted with a recorded mutant pass; no unit has an empty `mutants/` awaiting acceptance;
no builder REPORT is outstanding. The gating queue (reviewer prompt §4: SPINE → L3 → **L0** → L5 → L4) puts L0
next. **No L0 implementation exists** — confirmed: no `core/supervisor`, no `core/repair-broker`, no
`gates/L0/`. So I gated it blind, which is the point.

## What I did — gates added

Gated the **detect → classify → repair** core, the three L0 sub-units with crisp mechanical gates each tied to
a named v1 defect. Homed to the frozen layout (`docs/05` §2): `core/supervisor/`, `core/repair-broker/`.

- **`gates/L0/CONTRACT.md`** — frozen signatures I own (no implementation to learn from). References `docs`,
  does not restate it. Scope, homes, and the invented L0.2 home all recorded with their reasons.
- **`gates/L0/l01/g_l01_canary_test.go`** — L0.1 supervisor canary. G-L01a: a degenerate response ("port
  responds", garbage text) must be rejected (docs/04 #8 — a predicate that cannot say "no"; docs/01 §5.1 —
  catch loaded-but-degenerate). G-L01b: the golden answer must pass (a canary never healthy is useless — the
  other half). G-L01c: an over-latency-bound golden answer is not healthy (a throttled-but-correct model).
- **`gates/L0/l02/g_l02_classify_select_test.go`** — L0.2 classification + selection. G-L02a: a canary failure
  *with* thermal pressure classifies as `DegenerateByThrottle`, not `Down` (the distinction is where the
  defect hides on the classifier side). G-L02b: `Select(DegenerateByThrottle)` must never be `Restart`
  (`docs/02` L0.2 verbatim). G-L02c: `Select(Down)` *is* `Restart` (a selector that never restarts is the
  over-correction — the other half).
- **`gates/L0/l03/g_l03_broker_test.go`** — L0.3 repair-broker allow-list. G-L03a: an id **PRESENT in the
  playbook map** but not on the allow-list is refused **and does not run** — the map is deliberately non-empty
  so this bites the allow-list, not the missing entry (the exact fix for v1's vacuous empty-map test, docs/04
  #9; the refusal is observed as a non-fired side effect, not just a returned error, docs/04 #14). G-L03b: an
  allow-listed id runs (a broker that refuses everything guards nothing — the other half).

**No mutants written.** Correct for Phase C: a mutant patches an implementation and cannot precede one
(`docs/03` §3, `gates/README.md`). Mutants land at acceptance, once the builder has built.

## `--apply-all` result

**N/A — no mutants at gate-authoring time.** What I verified instead, verbatim:

```
$ go test -tags gate ./gates/L0/...
# superconductor/gates/L0/l01
gates/L0/l01/g_l01_canary_test.go:19:2: package superconductor/core/supervisor is not in std (...)
FAIL	superconductor/gates/L0/l01 [setup failed]
# superconductor/gates/L0/l02
gates/L0/l02/g_l02_classify_select_test.go:19:2: package superconductor/core/repair-broker is not in std (...)
FAIL	superconductor/gates/L0/l02 [setup failed]
# superconductor/gates/L0/l03
...FAIL	superconductor/gates/L0/l03 [setup failed]
FAIL
```

Red for the **right reason**: the gate imports the real (unbuilt) package, so a signature drift *is* a compile
failure and a compile failure *is* red (`gates/README.md`). `gofmt -l` clean; all three parse. `just gates`
(`go test -tags gate ./gates/...`) discovers them automatically — the gate is live, not orphaned.

## Builder HOLES

None outstanding — L0 has no builder REPORT (it is unbuilt). The holes here are mine, recorded in `CONTRACT.md`
and repeated so they are not buried:

- **`docs/` names no home for the L0.2 failure classifier** (`docs/05` §2 lists only `capability/`,
  `supervisor/`, `repair-broker/`). I split it to follow the §5.2 mechanism: `Classify` with the supervisor,
  `Select` with the broker. **The builder may argue this back** — the gate observes the effect
  (throttle ≠ Down; throttle ↛ Restart), not the package boundary, so any home that preserves those effects
  passes.
- **The third failure state (canary fails, no thermal pressure) is not frozen.** `docs/01` §5.2 names only
  `down⇒restart` and `throttle⇒governor`. I fold the third into `Down`; the gate does **not** bite there.
- **`Golden`/`LatencyBound` as package vars are my shape**; a `Canary` type with fields is equally fine so
  long as the gate can reference production's own golden (never inject its own — docs/04 #1) and vary latency.
- **L0.4/L0.5 deferred to a later pass; L0.6 (thermal) is LIVE and hardware-gated (Dave's).** Recorded so the
  absence reads as *deferred*, never as *covered*.

## Anything the builder was right about

Nothing this round — no builder interaction on L0 yet. The channel stays open: if any signature above is
wrong, bring the argument; do not route around it.

## My own errors / caveats, named

- I am **inventing package homes and signatures** for an unbuilt unit — unavoidable in Phase C, and exactly the
  surface where the builder has corrected the reviewer before (L1.1's blob seam, the missing helpers). The
  three holes above are where I am least certain; I flagged them rather than presenting invention as spec.
- **Observation, not acted on:** the working tree carries untracked files outside the five-file spec
  (`PROMPT-BUILD.md`, `PROMPT-REVIEW.md`, `docs/06-AUDIT.md`, `docs/reviews/`, `drive.sh`). `docs/README.md` is
  explicit that nothing outside `docs/00–05` is a source of truth and that a reviewer steering from scratch
  files outside the spec is a named failure mode. They are untracked, so they do not affect the build or the
  gates; I did not read them as direction and did not commit them. Flagging only.
