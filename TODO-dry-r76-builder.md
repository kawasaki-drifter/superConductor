# TODO — builder dry pass after REVIEW r76 (`72147b87`)

**PHASE 1 — PLANNING. No implementation, and there is nothing to implement.**

## 0. Which unit — NONE, and it is measured rather than assumed

`PROMPT-BUILD.md` §2: *"The newest `REVIEW-*.md` says which unit is gated and ready."*
`REVIEW-r76` §8 gates nothing. Both units it names (`gates/seal-image`, `gates/record-custody`) are
**DONE** — 5/5 and 4/4 RED — and its 📌 OWED list for r77 is **four reviewer items**: `H-dry75-3`,
`24SPILL-P38`, a unit for the `VerifyRecord` finding, the unowned `gofmt` hole.

§2's fallback (*next un-built `docs/02` unit with a `gates/` directory, subject to `BUILD-QUEUE.md`*)
is checked, not assumed:

| check | result |
|---|---|
| `go vet -tags gate ./gates/...` | **rc=0, zero output.** Every gate package compiles, so §4's "a newly-gated unit's gates do not compile" state — the signature of a unit awaiting a builder — exists nowhere in the tree. |
| census of all 66 `gates/*` dirs for **zero recorded mutants** | **none.** `gates/artefact-attestation`, the sole such unit at the r75 dry pass (`H-dry75-1`), was paid at r75. Four dirs (`L0`, `L3`, `L4`, `SPINE`) have no `mutants/` subdir at all and are the pre-mutant-era units, not new gates. |
| `OPEN-FINDINGS.md` row for `24SPILL-P38` (the only HIGH open row) | **`OPEN · REVIEWER` (gate first; then BUILDER)** — read from the row, not from the review's summary of it. |
| `BUILD-QUEUE.md` | QUEUED Q1–Q4 recorded LANDED; the two Track-B families are attended/human-led. NOT-QUEUED (L2.5, L5, `asr`, OCR/Whisper, L4 plugin wiring) must not be started. |

**Nothing is gated. Building nothing is correct.** §0 says never stall, and this repo has already set the
shape for that: builder r27 (`974ca2da`) and the r75 dry pass (`aeecc01e`) — **build nothing, measure that
building nothing was correct, and spend the pass on the highest-value thing a builder may still do.**

## 1. The plan, in order

1. **Diagnose `H-dry75-3` and hand it back.** This is the top item, and the reason is `PROMPT-BUILD.md` §3:
   *"Never fix a reviewer bug yourself — diagnose it precisely and hand it back."* **Diagnosis is
   explicitly mine.** `G-STG-w` (`gates/zeroize-staging/g_stg_two_calls_test.go`) FAILs in a 100-package
   sweep and is `ok` alone; it has been named as a debt by r75 §8, by `REPORT-24SPILL-P35-P36-P37`, and by
   r76 §3(8) — **three rounds, never diagnosed** — and r76 §8 puts it FIRST on r77's board. A precise
   diagnosis is the difference between r77 spending its round on it and r77 spending ten minutes.
   - Read the arm: its failure under load is one of four named guards (`swapFailure`, `totalSwaps == 0`,
     `sawBothInCall == 0`, `admitted == 0`) or the 25 s `deadline` truncating the attempt loop. The prior
     capture (`REPORT-24SPILL-P31` `H-b71-6`) names `admitted == 0`. **Do not inherit that** — capture the
     verbatim message at HEAD.
   - **Isolate the variable rather than re-run the sweep.** "100 packages" is not a cause; CPU contention
     is the candidate. A LOAD LADDER (0, ½·N, N, 2·N busy hogs) that moves the counters monotonically is a
     stronger diagnosis than one 50-minute sweep, because it names the axis. Then confirm once in a real
     multi-package `go test` run so the diagnosis is against the reported condition and not only a proxy.
   - **Report the counters, never a verdict.** `admitted`, `sawBothInCall`, `slowAttempts`, `attempts`,
     `totalSwaps` at each load level. The arm prints them itself on the pass path (`t.Logf`).
2. **Price `24SPILL-P38` (HIGH, the row r77 gates next), without writing a fix.** Prover pass 106 gives the
   payload (**two bytes** on a non-schema page ⇒ `parseCertify` CLEAN, `VerifyRecord` *malformed (11)*) and
   three detector classes with three costs (253 µs / 6.17 ms / 15.20 ms at 10 MB). What it does **not**
   give, and what decides the arms, is measurable here: whether `PRAGMA quick_check`'s cost is a function
   of the corpus size the appliance actually ships, and whether the shipped `certifySealedImage` seam is
   where the second detector goes or whether it needs its own.
3. `REPORT-frontier-dry-*.md` with the numbers and `## HOLES`.

## 2. What blocks what

- 1 blocks 2 only for the box: the load ladder needs a quiet machine, so nothing else may run during it
  (`H-b60-12` — a comparison sweep is tree-mutating; two concurrent `./gates/...` runs manufacture
  failures).
- **No `git commit` while any `gates/D0` run is in flight** — it destroys the commit and leaves
  `git status` clean. This TODO is committed BEFORE any run starts, for that reason.
- 3 is blocked by both.

## HOLES

*(carried forward and re-verified this pass; new ones land in the REPORT)*

- **`H-dry75-2` is unchanged — `OPEN-FINDINGS.md`'s Status column is materially stale.** `24SPILL-P30`…
  `-P34` still read `OPEN · REVIEWER` though all five are fixed, gated, mutant-certified and accepted;
  `-P35`/`-P36`/`-P37` are now in the same state after r76. It is Dave's file: flagged, untouched.
- **The builder lane has now been empty for THREE consecutive rounds** (r74→r75 dry, r76 built two units
  the reviewer had gated at r75, r77 gates nothing yet). Not for want of findings — for want of gates.
  Recorded as a property of the loop's shape, not of this pass.
