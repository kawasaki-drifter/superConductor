# PROPOSAL — reopen `gates/L1.2` for audit finding F1 (the memory bound)

> **SUPERSEDED IN PART, 2026-07-23.** The operator chose **the honest bound** (`docs/01` §8). Sections
> 2 and 3 below were written before that decision and specify an *absolute containment* gate; they are
> **wrong for the chosen design** and must not be implemented. **§7 (appended) is the corrected shape.**
> §1, §4, §5 and §6 stand. The superseded text is kept rather than deleted so the reasoning is legible.

**Status: PROPOSAL. Nothing here is committed and no gate has been authored.** This is the recorded-reopen
artefact `docs/06-AUDIT.md` §3 calls for — *"a reopen of an accepted unit is legitimate only from an audit
finding, recorded with its reason in the unit's `CONTRACT.md` change log."* The finding is
`AUDIT-FINDINGS-2026-07-23-L12.md` §F1 (HIGH), executed against HEAD `3274ab8` on the box.

Two things need to happen and they belong to different people:
1. **The reopen is recorded** in `gates/L1.2/CONTRACT.md` — operator commits (§1 below).
2. **The gate is authored** — **the reviewer, not this audit** (§5 explains why, and it is not modesty).

---

## 1. The change-log entry (for `gates/L1.2/CONTRACT.md`)

**Note:** `gates/L1.2/CONTRACT.md` currently has **no change-log section** — it ends at `## Forbidden`. Other
frozen docs carry one (`docs/00` §6, `docs/01` §9, `docs/02` §5). The reopen needs somewhere to land, so the
section is created by this entry. Proposed verbatim text:

```markdown
## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-23 | **REOPENED for G1.2i** — the memory bound gets a second gate: a *single-shot* allocation past `MaxRSSKB`. G1.2a–h otherwise unchanged and still frozen. | Out-of-loop audit F1 (`AUDIT-FINDINGS-2026-07-23-L12.md`), executed not read. **Measured on the box:** against a 100 MB cap, single-shot `bytearray(300MB)` and `bytearray(800MB)` both returned `Outcome==ok` with their stdout intact — the cap was exceeded ~8× and reported clean. The 100 ms RSS poll enforces only against a *sustained* allocator; G1.2e's probe (`while True: b += 50MB`) is exactly that shape, and its recorded mutant neuters the kill and re-observes the same slow climber. Gate and mutant share the author's blind spot — `docs/06` §0's structural hole, which only an out-of-loop mutation exposes. Darwin ignores `setrlimit` AS/DATA (spike Caveat 1), so this poll IS the memory enforcement: there is no OS backstop under the gap. COMPUTE inherits it (`gates/compute` G-COMPd routes the verb through this Runner). |
```

---

## 2. The proposed gate row (style-matched to the existing table)

| Gate | Build tag | Observes (the EFFECT) |
|---|---|---|
| **G1.2i** | livegate | **The memory cap holds against a SPIKE, not just a climb.** A probe allocating a single-shot buffer far past `MaxRSSKB` (one `bytearray(N)`, no loop) returns `Outcome==oom`, **and** `Result.Stdout` does not contain the probe's completion marker — a run that exceeded the cap must not also return its answer. Complements G1.2e (sustained climb); neither alone covers the bound. |

## 3. What the gate must observe, and what would make it a proxy

**The observable, both halves.** The probe prints a completion marker *after* the allocation
(`x = bytearray(N)` then `print("ALLOC_DONE", len(x))`). Two assertions, and both are needed:

- `Outcome == oom` — the watchdog caught it.
- `ALLOC_DONE` is **absent** from `Result.Stdout` — it was caught *before* the run completed. This half is
  load-bearing and comes straight from measurement: at 2000 MB against a 100 MB cap the outcome **was** `oom`
  and the marker **still reached** `Result.Stdout` (killed after printing). An outcome-only assertion would
  green on that, which is a run that broke its budget and delivered its answer anyway.

**Parameters, grounded in the measured table (F1), not chosen freely.** `MaxRSSKB = 100 MB` with a single-shot
`N` in the **300–800 MB** band is the region proven to pass today, so the gate is RED at HEAD by construction
(§4). N should stay well under the appliance's headroom so the gate cannot itself become the memory event it
is testing for; 800 MB on a 64 GB box is safe. `Wall` must be generous so a timeout can never be mistaken for
the memory kill — the gate asserts `oom` specifically, never merely "not ok."

**What would make it a proxy — forbidden.** The gate must **not** assert anything about *how* the bound is
implemented: no scan for `pollInterval`, no assertion that a ceiling API is called, no grep over
`services/sandbox`. F1 exists because a gate observed the shape of one enforcement mechanism rather than the
property. A gate coupled to the fix's mechanism would re-commit the original error one layer up, and would go
green on a mechanism that is present but ineffective.

**The degenerate-fix guard is already in place.** A "fix" that made every run `oom` would pass G1.2i and fail
**G1.2c** (the honest job runs, `Outcome==ok`, correct answer in scratch). The accept half exists; no new
guard needed. Worth stating in the CONTRACT so it is not rediscovered.

## 4. Sequencing under the method — this gate is frozen BEFORE the fix

`docs/03-METHOD.md` §3: the reviewer writes the gate before the code, then the builder builds until green,
then the reviewer writes the mutants against the now-existing implementation. That maps cleanly here:

1. **Reviewer authors G1.2i now** — against the frozen contract, *before* any memory-ceiling work exists.
   The reviewer has not read a fix, because there is no fix; the gate cannot learn its shape.
2. **G1.2i is RED at HEAD immediately** — the defect is real and measured, so the gate is its own driver
   (`gates/README.md`'s step-1 state, same posture `gates/compute` had against the honest 501).
3. **Builder builds the bound** until green.
4. **Mutant at acceptance** — proposed shape: revert the ceiling so enforcement falls back to the poll alone
   (or widen `pollInterval` so the spike outruns it); G1.2i must go RED. The reviewer authors it against the
   real implementation, per §3 of the method. **G1.2e's existing mutant stays** — it still proves the poll
   kills a climber, which remains a real property.

**A red gate is a hard stop with a named remediation** (`docs/03` §5). Between authoring and the fix landing,
`just gates` is red on L1.2 with F1 as the named remediation — honest, and the same posture the project has
already run with A03.

## 5. Why this audit did not author the Go gate — the method reason, not politeness

`docs/06` §3 says the audit *writes findings, never fixes*, on the grounds that **an auditor that patches what
it audits has learned the shape**. That applies with unusual force here. To produce F1 I read
`services/sandbox/sandbox.go` closely, drove the real `Runner` through a harness, and measured the exact
overshoot band. I am now the party in this project with the most implementation-shaped mental model of the
memory path — precisely the party whose gate would encode the implementation's contours rather than the
property. That is `docs/03` §2's disease, and my having found F1 does not exempt me from it; if anything it
makes me the worst available author. The parameters above are stated as **measured facts to design against**,
not as a test to transcribe.

## 6. The coupled decision, which is Dave's and is not a gate question

The gate makes the defect visible; it does not choose the fix. Three options, from F1:

| Option | Closes the window? | Cost |
|---|---|---|
| **Hard OS ceiling under the poll** (task/Jetsam memory limit on the child, or the VM fallback the spike kept in reserve) | **Yes** — a malloc past the ceiling fails regardless of poll timing | Real work; VM route reopens the spike's rejected-but-documented path |
| **Shrink `pollInterval`** (100 ms → 5–10 ms) | No — narrows only; a fast `malloc` beats any poll | Cheap. **Not sufficient alone**, and G1.2i is specifically designed so this cannot false-green |
| **Gate only, accept the bound as advisory** | No | Requires `docs/01` §8 to stop calling it a bound and say what it is — an honest downgrade, not a silent one |

**The L2.6 interaction is the reason this is time-sensitive.** A real per-run ceiling has to be sized against
the resident-set budget the loadout assembler enforces at provisioning time; choosing the ceiling after that
budget is frozen means either re-opening L2.6 or picking a number that does not fit. Decide the ceiling before
L2.6 freezes, even if the implementation lands later.

If option 3 is chosen, `docs/01` §8's resource-bounds line and the `Limits.MaxRSSKB` doc comment both need the
honest wording, and that is a `docs/01` §9 change-log entry — *absence is the only honest representation of
absence*, and an advisory bound described as enforced is the same class of defect as `Built: false`.


---

## 7. CORRECTED gate shape — after the honest-bound decision (supersedes §2 and §3)

The chosen design makes the cap **a sampled budget, not a barrier** (`docs/01` §8, 2026-07-23). That changes
what is gateable. A transient spike completing with `Outcome==ok` is now **documented behaviour**, not a
defect — so a gate asserting it is caught would contradict the spec and could never go green. §2/§3's
`cap × 1.2, repeated` shape belongs to the hard-ceiling design that was refused; it is withdrawn.

**What remains true, and therefore gateable: the sampling actually happens, promptly.** The whole honest bound
rests on "a *sustained* allocator past the cap is killed." If the poll regresses — a widened interval, a
watchdog wired but never firing, an `rssKB` that silently returns 0 — that claim quietly becomes false and
nothing currently observes it. G1.2e proves *a* climber dies eventually; it puts no bound on when.

| Gate | Build tag | Observes (the EFFECT) |
|---|---|---|
| **G1.2i** | livegate | **Kill latency is bounded.** A probe allocates well past `MaxRSSKB` and **holds** (sleeps, so it is unambiguously sustained). `Outcome==oom` **and** `Run` returns within a stated bound — the sampling interval plus a stated margin — with `Wall` set far higher, so a timeout can never be mistaken for the memory kill. |

**Why this is an effect and not a proxy.** It observes when the kill lands, not how it is implemented. It is
agnostic to `pollInterval`'s value and to whether RSS comes from `ps`, `proc_pidinfo`, or anything else — the
builder is free to choose (and `docs/01` §8 notes forking `ps` per poll is why the interval cannot be
tightened naively). It reds on exactly the regressions that would hollow out the honest bound.

**Both halves, and the degenerate-fix guard.** The accept half is **G1.2c** (the honest job runs, `ok`,
correct answer) — a runner that killed everything promptly would pass G1.2i and fail G1.2c. G1.2e stays as
the "it dies at all" half. G1.2i adds only "and promptly."

**Explicitly NOT gated, by design:** that a transient single-shot spike is caught. It is not, the spec now
says so, and gating it would be gating a falsehood.

**Parameters** are the reviewer's, but two constraints come from measurement: the probe must **hold** its
allocation (a completing allocation is the case that legitimately escapes), and `MaxRSSKB` must sit far enough
below the box's headroom that the gate itself is not a memory event — the 100 MB / ~400 MB pairing used in the
audit harness is comfortable.

**Mutant at acceptance** (reviewer, against the then-current implementation): widen the sampling interval well
past the stated bound, or make `rssKB` return 0 — G1.2i must red. The existing `g12e-skip-rss-kill.sh` stays;
it proves a different property.
