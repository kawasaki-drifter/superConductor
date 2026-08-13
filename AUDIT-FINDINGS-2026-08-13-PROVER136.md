# Prover pass 136 / round 9 — 2026-08-13

**HEAD audited:** `2b32d8bc` (REVIEW r105: GATE 24GROUND-P10 as G-SPC).
**Since last prover pass** (round 8, `c90dc67d`): exactly one commit — r105. It added a gate unit
(`gates/grounding-support-per-clause/`), its test, and the review doc. **ZERO product change** (`git diff --stat
c90dc67d HEAD` = 3 files, all gates/review). So there is no regression surface to audit; the pass is
(1) verify the RED-by-assertion gate is sound, (2) tripwires §3, (3) intent §4b, (4) new probe classes.

## Verdict: NO NEW OPEN FINDING.

No OPEN-FINDINGS row added. Nothing built to regress; the one new artefact is a gate-first RED unit over an
existing seam, which I verified measures the property it claims.

---

## 1. G-SPC (r105 gate for 24GROUND-P10) — VERIFIED SOUND, RED for the right reason

Ran on a `/tmp` copy (`go test -tags gate ./gates/grounding-support-per-clause/ -run TestGSPC -v`):

- **RED at HEAD** with the exact signature claimed: `6 recombination(s) admitted as backed, 0
  genuinely-stated clause(s) refused`. All six cross-clause recombination arms return `true`
  (over-admit); **both anti-vacuity controls (`ctl_pos`, `ctl_neg`) return the required `true`** — i.e.
  the red is "the veto pools facts across clauses", not "the veto rejects compound sentences".
- **Genuinely one granularity finer than P9.** HEAD already carries the P9 per-fact fix
  (`splitSentences` in `api/grounding/support.go`), and the gate reds *despite* it — because every arm is
  a **compound single sentence** joined by `and`/`;`/`,`/`but`, which `splitSentences` (splits only on
  `./!/?`) keeps as one segment. So P10 is not a re-file of P9; it is the same `docs/00:47` IMMUTABLE one
  lexical level down, confirmed by execution.
- **Does not poison the tripwire target.** A RED gate-first unit sitting in the tree could in principle
  mask a real regression by making an aggregate target red-anyway. It does not reach `just tripwire`: that
  target runs a specific selection via `scripts/tripwire-observe.sh`, and `just tripwire` printed
  **deterministic subset GREEN** with the G-SPC red present in the tree. The gate-first-red methodology
  (same as G-SPF at r103 before its build) leaves the tripwires observable.
- **Owed-mutant note (for the builder/next reviewer, not verified here — no build exists):** r105 records
  the census-vs-sample trap — the G-SPF whole-chunk-revert mutant is BLIND on compound input (HEAD already
  keeps a compound sentence one segment, so reverting per-sentence scoping changes nothing on these arms).
  The certifying bite must be **removal of the clause boundary the fix adds**, not a repool. This is a
  build-time obligation; there is nothing to verify until the clause splitter lands (which waits on Q1).

## 2. §4b intent — re-read `docs/00` from file; NO NEW DRIFT

Re-read `docs/00-PRODUCT.md` in full before judging (§4b is run from the file, not memory). The anchor is
`:47` — *no input yields a measured, cited fabrication* — which the whole 24GROUND arc (P4→P9→P10) defends.

Round 8 (prover 135) already surfaced the granularity-axis drift as **OPERATOR row 24GROUND-Q1**: a lexical
proxy's granularity axis is a non-converging regress with two coupled walls, each level arriving fully gated.
**r105 respected that flag.** It GATED P10 (RED-by-assertion) but explicitly **deferred the BUILD (the clause
splitter) to Q1's resolution** — "a red gate ≠ build order". The loop did **not** accrete another *built*
level down the axis; it recorded the finding and left the descend/redirect/accept decision to Dave. That is
the correct response to a §4b drift flag, so there is nothing new to surface: **Q1 stands OPEN on the
OPERATOR lane, unchanged; P10 stands OPEN on the REVIEWER lane, now gated.** I do NOT re-file either.

One thing worth stating plainly so it is not lost: as long as Q1 is unresolved, **every future `G-*` green on
this axis is provisional** (Q1 option (c) names exactly this), and the grounding-launder direction of the
`docs/00:47` tripwire remains a *known-open* hole — the P4/P9/P10 arc, gated RED, not a silent regression.

## 3. Tripwires (§3) — all five families accounted for

Ran `just tripwire` on the `/tmp` copy — **deterministic subset GREEN**, every line printed its own observed
count:

- **Seal fails closed** — GREEN (ephemeral twins `TestG_L23[abcd]_` 4/4; persistent family `L23j/m/n/p`,
  zeroize plaintext `GPT[a-f]` 6/6).
- **Record append-only** — GREEN (surface `G22a`, EFFECT `G22g`, tamper-evident `G_L22h` 5/5,
  survives-reopen sealed+unsealed).
- **No unauthenticated file read on loopback** — GREEN (`TestGStoreI_TraversalTagFailsClosed`, the 24SEC-1
  traversal template).
- **Provenance never launders** — compute-only axis GREEN (`TestG12g_SandboxProvenanceIsComputedOnly`);
  **tier axis LIVE-unreachable** (`TestG13e_MlxLabelledSwapStillRefused`, needs live weights);
  **grounding-attribution axis is the known-open P4/P9/P10 arc** (gated RED), not a regression.
- **Sandbox denies network** — LIVE, **unreachable-by-prover** this pass (needs real hardware/Seatbelt);
  marked, not silently skipped. Last genuinely proven: the L1.2 spike / round-131 re-run window.

Two tripwires remain unreachable-by-prover on this box (sandbox-network, tier-launder) — same standing gap as
prior passes, visible not silent.

## 4. Probe classes run this pass

- **Gate-soundness by execution** — G-SPC red-signature + control-greenness + poisons-nothing (§1). RAN.
- **Granularity-provenance (P10 liveness)** — confirmed live at the seam by the gate's own red; NOT re-filed
  (already OPEN + gated). RAN.
- **Intent/§4b drift re-read** — `docs/00` from file; Q1 unchanged, r105 respected it. RAN.
- **Tripwire re-execution** — 3 deterministic families by run; 2 LIVE marked unreachable. RAN.
- **NEW: intra-clause over-admit (off the granularity axis)** — probed `ChunkBacksClaim` directly on six
  single-clause cases the arc does not cover: **relation inversion** (`"A opens before B"`→`"B opens before
  A"`; `"reactor hotter than pump"`→reversed; `"pressure exceeds temperature"`→reversed; `"alpha controls
  beta"`→reversed), **value fabrication** (`300`→`450`), **partial-number tokenization** (`300`→`30`). **All
  six correctly REFUSED (`false`).** The bigram/adjacency condition catches relation inversion (the reversed
  bigram e.g. `"b opens"` is absent from the chunk), coverage catches the fabricated/partial number. RAN.

### Cleared this pass (recorded so the next prover does not re-run blind)
- **C-relinv:** intra-clause relation inversion does NOT over-admit — the over-admit vector stays confined to
  **cross-clause recombination** (the granularity arc). Confirms P10 is the correct and complete
  characterisation of the current over-admit surface; there is no second, non-granularity over-admit path in
  `ChunkBacksClaim` reachable by these probes.
- **C-valfab:** value fabrication and partial-number substrings are refused by coverage.
- **C-gate-poison:** the RED gate-first G-SPC unit does not red the tripwire target.

## Residual / not reached
- The two LIVE tripwires (sandbox-network enforcement, tier-launder refusal) need real hardware/weights;
  unreachable-by-prover, as every deterministic-box pass.
- Wall B (over-refusal) of the granularity axis was MEASURED by round 8 (synonym/tense/reorder → `false`);
  not re-measured here — it is Q1's evidence and unchanged with zero product change.
- No build exists for P10, so the owed clause-boundary mutant is a build-time obligation, not verifiable now.
