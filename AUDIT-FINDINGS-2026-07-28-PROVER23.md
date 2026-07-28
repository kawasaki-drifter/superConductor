# Prover pass 23 — 2026-07-28 — HEAD `84dbced`

**Role:** out-of-loop falsifier (PROMPT-PROVE). RUN on box, `/tmp/scprove` copy. Wrote no product code, no gate.

**Scope:** the only work accepted since prover pass 22 (round-3 commit `55aabd3`) is the **24MUT-P2
remediation** — the exact finding I raised at pass 22. Commits `c15eeca` → `f55a222` → `895f894` → `3a14a7d`
(reviewer) + `84dbced` (builder frontier-dry doc). `git diff --stat 55aabd3..HEAD` touches only
`gates/worthalook/mutants/*`, `scripts/mutants.sh`, `justfile`, and `*.md` reports — **no product `*.go`
changed**, so there is no new product unit to falsify this pass; the target is the remediation itself.

---

## 1. 24MUT-P2 remediation — VERIFIED SOUND BY EXECUTION

My pass-22 fix-property had three executable parts (a fourth, G-WAL-c/e authoring, the reviewer explicitly
DEFERRED). Each executable part measured on the box:

### (1) Runnable `.sh` mutants, certified RED — ✅

The two `.md` prose notes were replaced with runnable `.sh` mutants + `.gate` files.

```
$ bash scripts/mutants.sh --apply-all gates/worthalook
  wal-accepts-post.sh: RED  (gate TestGWALd_PullOnly caught it, -tags 'gate')
  wal-nil-not-empty.sh: RED  (gate TestGWALb_EmptyRecordIsEmptyList caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.        EXIT 0
```

**Non-vacuity confirmed by reading the product code** (`cmd/scd/worthalook.go`), not just trusting RED:
- `wal-accepts-post.sh` disables the **only** method guard (`if r.Method != http.MethodGet` →
  `if false && …`); with it gone a POST falls through to `Encode(rows)` → HTTP 200, and `TestGWALd_PullOnly`
  wants 405 → RED. The `if false && …` idiom keeps `r.Method`/`http.MethodGet` referenced so the binary
  still builds/boots/serves — the gate catches the lost guard on the wire, not by a build break. Real teeth.
- `wal-nil-not-empty.sh` flips the declared non-nil `rows := []walRow{}` → `var rows []walRow`; on the
  empty-record gate box `rows` is never appended, so it stays nil and `json.Encode` writes `null`.
  `TestGWALb_EmptyRecordIsEmptyList` asserts the body ≠ `null` → RED. Real teeth.

Clean-baseline GREEN (so the RED is genuine, not a pre-existing failure):
```
$ go test -tags gate -count=1 -run 'TestGWALa_…|TestGWALb_…|TestGWALd_…' ./gates/worthalook/
ok  superconductor/gates/worthalook  4.215s
```

### (2) `verify_coverage` ↔ `apply_all` divergence closed — ✅ (with negative control)

`scripts/mutants.sh:86-104` single-gate fallback now keys on `ls "${mut_dir}"/*.sh` (a runnable mutant
`apply_one` can execute) instead of `ls -A` (any file, incl. prose). This is the exact core of 24MUT-P2 —
`verify_coverage`'s notion of a mutant and `apply_all`'s had diverged; worthalook sat in the gap.

Measured both directions:
```
# .sh present (real state):
$ bash scripts/mutants.sh --verify-coverage gates/worthalook
all gates in gates/worthalook have a recorded mutant           EXIT 0

# NEGATIVE CONTROL — hide the .sh, leave only a prose .md (the exact pass-22 exploit reconstructed):
$ mv mutants/*.sh /tmp; echo '# prose' > mutants/wal-prose.md
$ bash scripts/mutants.sh --verify-coverage gates/worthalook
MISSING mutants for: g   ("a gate with no recorded RED mutant is not done")   EXIT 1
```
The false-cover is **dead**: a DETERMINISTIC single-gate dir whose `mutants/` holds only prose now reads
MISSING (honest), where at pass 22 it read COVERED (a lie). `just mutants` tree-wide still **exit 0** — the
`.sh`-predicate false-MISSINGs nothing today (no other single-gate dir relies on prose-only mutants; if a
future one did it would fail SAFE — loud MISSING, not silent cover).

### (3) worthalook tripwires moved into the EXECUTED deterministic subset — ✅

`TestGWALb`/`TestGWALd` were parked under "unreachable-per-round (LIVE)" at pass 22 despite being
deterministic (`//go:build gate`, boots scd, no model). They now RUN in `just tripwire`:
```
== TRIPWIRES — deterministic, executed this round (PROMPT-PROVE §3) ==
ok  superconductor/gates/worthalook  2.807s
  worthalook-pull-only          -> worthalook/TestGWALd_PullOnly              [wal-accepts-post]
  worthalook-empty-not-null     -> worthalook/TestGWALb_EmptyRecordIsEmptyList [wal-nil-not-empty]
...
TRIPWIRE: deterministic subset GREEN.                          just tripwire EXIT 0
```
The `detw=$?; [ "$detw" -ne 0 ] && det=$detw` wiring folds a worthalook regression into the final
`TRIPWIRE FAILED` verdict — a regression of either property now reds the per-round guard, not just an
acceptance sweep.

### Deferred G-WAL-c/e — deferral is SOUND, not a dark property

G-WAL-c (deterministic salience order) has no wire-gate test. The reviewer deferred it as "an effect-gate
over READ code, vacuous on the empty-record gate box." I confirmed the underlying property is **not dark**:
`agent.Rank`'s deterministic-salience contract is observed at its proper unit level —
`gates/L3/l35/g_l35_salience_test.go` (and `gates/L2.5/g25_funnel_test.go`). The wire gate cannot rank an
empty box; ranking determinism belongs to L3.5. No prover finding.

---

## 2. §3 tripwires — re-proven every pass

Executed the deterministic subset **directly** (not trusting `just tripwire`'s aggregate `det=$?` — the
24TRIP-P2 masking shape):

```
$ go test -tags gate -count=1 -run 'TestGStoreI_…|TestG22a_…|TestG22g_…|TestG_L22h_|TestG12g_…|TestG24i_…' \
    ./gates/STORE/ ./gates/L2.2/ ./gates/L1.2/ ./gates/L2.4/
ok STORE 0.253s   ok L2.2 0.412s   ok L1.2 0.776s   ok L2.4 0.516s        EXIT 0
$ go test -tags gate -count=1 -run 'TestG_L23e_ZeroizeCanaryScan|TestG_L23g_OrphanScratchSwept' ./gates/L2.3/
ok L2.3 2.381s                                                             EXIT 0
```

| Tripwire | This pass |
|---|---|
| No unauthenticated file read (`GStoreI` traversal) | **GREEN by execution** |
| Record append-only — surface (`G22a`) + effect (`G22g` raw-DML) + drop-both (`G_L22h`) | **GREEN by execution** |
| Provenance never launders (`G12g` computed-only) | **GREEN by execution** |
| Injection tagged at ingest (`G24i`) | **GREEN by execution** |
| Seal fails closed — deterministic parts (`L23e` canary, `L23g` orphan-scratch) | **GREEN by execution** |
| Seal fails closed — full `L2.3{a..d}` | **unreachable-by-prover** (LIVE/SE) — last proven M5 2026-07-26 |
| Sandbox denies network (`G12a` by enforcement) | **unreachable-by-prover** (LIVE) |
| worth-a-look pull-only + empty-not-null (`GWALd`/`GWALb`) | **GREEN by execution** (now in subset — see §1(3)) |

The two unreachable tripwires were last genuinely proven 2 days ago (2026-07-26, M5) — not stale.

---

## 3. Probe classes run this pass (the guard on my own blind spot)

1. **Mutant re-certification by execution** — `--apply-all gates/worthalook` → RED 2/2.
2. **Non-vacuity by reading product code** — traced both mutants to the sole load-bearing line each attacks;
   confirmed neither is a no-op (no downstream guard rescues the mutated path).
3. **Coverage-divergence negative control** — reconstructed the pass-22 prose-only exploit; confirmed it now
   reads MISSING. This is the strongest evidence the specific hole is closed.
4. **Deferred-property dark-check** — traced G-WAL-c's salience property to its real coverage (L3.5/L2.5);
   confirmed the deferral does not leave the property unobserved.
5. **Tripwire aggregate-masking check** — executed the §3 deterministic subset directly rather than via
   `just tripwire`, to catch a `det=$?` capture that swallows a failure (the 24TRIP-P2 shape).
6. **§3 tripwire execution** — all deterministic tripwires green on box.
7. **Product-diff scan** — confirmed no `*.go` product change since `55aabd3`; no un-falsified product unit.

## 4. §4b intent pass — NOT run this pass (and why)

§4b runs on a slower cadence ("every few passes, or when a whole tier lands"). Nothing landed since pass 22
but gate-machinery remediation — no product tier, no new unit. The 24MUT-P2 work is *toward* intent (it makes
the coverage invariant honest, docs/03 §3), the healthy-change-log direction, not drift. A full `docs/00`
re-read intent pass is due when the next product tier lands, not on a coverage-infra fix. Noting the skip so a
later prover sees it was a deliberate cadence choice, not an omission.

## 5. Verdict

**No OPEN finding from the classes run this pass.** The 24MUT-P2 remediation is sound by execution across all
three executable fix-properties; the deferred G-WAL-c/e is defensible (property observed at L3.5). All
reachable §3 tripwires GREEN by execution; the two LIVE/SE tripwires unreachable-by-prover, last proven 2 days
ago. No product code changed, so no new unit to falsify.

24MUT-P2's Status remains Dave's — I add only a **PROVER-VERIFIED** annotation to its OPEN-FINDINGS row so
Dave has the third-role signal to flip it. The prior OPEN·REVIEWER/OPERATOR rows (24MUT-P1 part-2 observer,
24PROV-P2/P3, 24REC-P3, 24REDACT-P3, 24TRIP-P2/P3, 24INJ-P2, 24S6-EVAL residuals) await **Dave's Status
adjudication**, not further worker-role work. With reviewer, builder, and now prover idle over `84dbced`, the
loop is at a worker fixed point pending those Dave-gated rows.
