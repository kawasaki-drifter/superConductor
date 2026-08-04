# REPORT — the two builder-lane residuals r61 handed back, and the third one measuring them found

**Round:** builder pass on `REVIEW-r61-accept-hostile-job-repair-the-zeroize-staging-rot.md`.
**Baseline:** `5e0c027c` (clean). **Commits:** `65185af5`, `c99fccff`.
**Nothing under `gates/` was touched.** `git diff --stat 5e0c027c..HEAD -- gates/` is empty.

---

## 1. What I built

**No unit. Both residuals are product-code PROSE asserting a property that has been measured false**, which
is `docs/04` #5 and this project's own law — *comments are not evidence*; two reviewer mutants have already
been defeated by prose describing behaviour the code no longer had. Small in diff, not small in kind: these
are the sentences the next builder greps before deciding what is safe to change, and three of them pointed
the wrong way.

**I did not take any claim on the reviewer's word.** Each correction below was measured first, and one of the
three came out differently from how I would have written it from reading alone.

### 1.1 `cmd/scd/compute.go` — `24SPILL-P21`'s own quoted sentence (`65185af5`)

The comment said: *"TWO LINES IN TWO PACKAGES ARE WHAT MAKE THE SENTENCE ABOVE TRUE; removing either one
restores the finding, **and only the gate holding a descriptor across this call can tell**."*

First clause true, second clause false. `G-REST-d` — the descriptor arm — calls `sandbox.NewRunner()` and
`sandbox.WithWorkBase()` **itself** (`g_rest_bytes_test.go:60,81`), so it composes the rebase and can only
ever observe a rebased runner, whatever the handler does.

**MEASURED, both arms in ONE run, under the recorded mutant that deletes the handler's rebase
(`runner := e.runner`, a mutation that compiles):**

```
--- PASS: TestGRestD_TheGeneratedCodesBytesAreDestroyedNotMerelyUnlinked (1.59s)
--- FAIL: TestGRestE_TheProductRebasesTheJailOntoTheTreeItDestroys (0.00s)
--- PASS: TestGRestA_NoMissionPlaintextSurvivesZeroize (2.52s)
--- PASS: TestGRestB_TheProductComposesTheHalvesThisUnitSweeps (0.00s)
```

The comment now names **an arm per line** — `G-REST-d` for the jail's teardown, `G-REST-e` for the handler's
rebase — and states the bound `CONTRACT` §9 states: **`G-REST-e` is a SOURCE arm.** It observes that the
composition is WRITTEN, never that it is REACHED, and the effect observation is owed and unbuilt. Softening
the sentence to "a gate can tell" would have been the cheapest wrong fix: a sentence that names no detector
is a smaller lie, not a truth.

### 1.2 `services/knowledge/staging_shred.go` — three `24STAGE-P4` claims (`c99fccff`)

r61 §3.4 handed back **one**. Measuring it turned up **two more of the same shape in the same file**, so all
three are now stated from measurement rather than from each other.

**(1) `ShredStagingDir` and (2) `StagingHalf`** — *"pointing this tree at `ShredOwnedRoot` restores
24STAGE-P4 (the operator's file OUTSIDE the tree overwritten)"*. **OVERCLAIM**, per `gates/hostile-job/CONTRACT.md`
§5.6 — and I re-measured it rather than inheriting it, because a correction taken on trust is the same defect
one round later:

- path B given an operator tree holding an out-of-root hard link → the refusal fires, **outside file 50 B,
  marker intact**. Neither path reaches outside this root.
- **the real bound is the MODE**, one fixture through both paths:

| | `Destroy` | walled dir mode after | file behind it |
|---|---|---|---|
| **PATH A** `ShredStagingDir` | `"cannot be examined for mission plaintext: permission denied"` | `----------` | **SURVIVES** |
| **PATH B** `ShredOwnedRoot` | `<nil>` | `-rwx------` | **DESTROYED** |

**(3) `containmentRefusal`** — *"the cheapest green for 24SPILL-P19 is to drop the `names > 1` arm entirely,
and that restores 24STAGE-P4"*. **FALSE at this site alone**, and this one is **r61 §2.1's own finding
sitting in product prose** — the reviewer corrected its contract and its mutant, and the product comment that
says the same wrong thing was not in the handback. The rule is enforced **twice**: here on the walk's census,
and again in `descriptorRefusal` (`seal_db.go:489`) on the fstat of the descriptor the overwrite is about to
write.

**MEASURED with the arm deleted at THIS SITE ONLY**, path A + an out-of-root hard link:

```
Destroy err = "…/staging/linked-in.txt: is a regular file with 2 names (hard links), so these bytes are
reachable from somewhere this destruction is not scoped to — it was NOT overwritten and NOT removed…"
Gone() = false · outside file 58 B · marker intact = true          [descriptorRefusal, not this site]
```

⭐ **A RULE ENFORCED AT TWO SITES NEEDS A MUTANT THAT DELETES BOTH.**

**Untouched, and deliberately** — `staging_shred.go:69`, `:388`, `:759`, `:842`, `:1076`. Each names
`24STAGE-P4` correctly (the hard-link refusal surviving under path B; the original finding; the bound-vs-kind
distinction; the incomplete-census argument). Probe A re-confirmed the first of those as a side effect.

---

## 2. The gates' state, and the exact commands

**Baseline before any edit — ONE serial invocation** (`H-b60-12`: two concurrent `./gates/...` runs
manufacture failures, so nothing else touched the tree while it ran):

```
$ go test -tags gate -p 1 -count=1 ./gates/...
   → the ONLY red in all 67 units is gates/antipattern, A03 = 14 — the committed deliberate ledger.
```

After the two commits:

```
$ go test -tags gate -p 1 -count=1 ./gates/hostile-job/ ./gates/zeroize-staging/ \
      ./gates/zeroize-plaintext/ ./gates/rest-plaintext/ ./gates/compute/
ok  gates/hostile-job 1.022s · gates/zeroize-staging 50.165s · gates/zeroize-plaintext 7.342s
ok  gates/rest-plaintext 4.107s · gates/compute 0.190s
$ go build ./... && gofmt -e -l <both files>      clean
$ just tripwire                                    deterministic subset GREEN (before AND after)
```

**Rot check — comment edits rot mutants, and 40 recorded mutants anchor into these two files.** One unit per
invocation (the ROOT form exits 0 having checked nothing):

```
gates/antipattern  2 · gates/compute 5 · gates/hostile-job 8 · gates/rest-plaintext 5
gates/zeroize-plaintext 22 · gates/zeroize-staging 34        → "all N recorded mutant(s) still apply", 0 rot
```

**And an APPLY IS NOT A RED** (r61 §1.3's own discipline), so the two mutants adjacent to the edited prose
were executed from the committed baseline:

```
g-rest-e-the-handler-does-not-rebase-the-jail.sh: RED  (TestGRestE caught it; GREEN before the mutation)
g-hj-b-the-multi-name-refusal-is-deleted.sh:      RED  (TestGHJb  caught it; GREEN before the mutation)
```

Both throwaway probes were deleted in the round that wrote them. They are evidence for prose, not gates, and
they do not count.

---

## HOLES

- **H-b62-1 — r61 §8 says `24SPILL-P21` "awaits a BUILDER fix", but the row's lane is `OPEN · REVIEWER`**
  (not `(gate first; then BUILDER)` as P18/P22/P23 carry), **and both of its stated FIX SHAPES are exam-side
  and already discharged** — `G-REST-e` + the A03 ledger freeze, `8980000d`, both green at HEAD. I read the
  residual as the one part of P21 that lives in product code: the false sentence the row quotes. **If a
  PRODUCT-BEHAVIOUR fix was meant, it is not stated anywhere I can find and I have not invented one.**
  The candidate I considered and rejected: make M2 non-compiling — a runner that cannot be constructed
  without a base, so the handler's half cannot be deleted and still build. That converts a prose bound into a
  compiler bound and is a real design; it also changes `services/sandbox`'s exported shape, discharges no
  gate that exists, and would be a builder inventing scope. **Recorded, not built.**

- **H-b62-2 — the correction I wrote is only as good as `G-REST-e`, and `G-REST-e` is a parser.** `CONTRACT`
  §9 trades one of this project's sixteen laws knowingly (*a refusal present is not a refusal reached*). The
  EFFECT observation of the handler's rebase — a real compute request driven end to end — is **OWED AND
  UNBUILT** and belongs to `G-REST-c` on the hardware day. My comment says so in the file; recording it here
  because it is the thing most likely to be read as covered.

- **H-b62-3 — the third overclaim was in the handback's blind spot, and that is a pattern worth a line.**
  r61 corrected `gates/hostile-job/CONTRACT.md` §5.6 and rewrote `g-hj-b` to delete both sites, then flagged
  ONE product comment. The product comment at `containmentRefusal` saying the same wrong thing was not
  flagged — not an oversight in the reviewer's lane so much as evidence that **a finding about a contract
  does not sweep the product prose that the contract was derived from.** Nothing in the loop does that sweep.
  I found it only because I grepped every `24STAGE-P4` in the file before touching two of them.

- **H-b62-4 — `G-REST-c` still has NO recorded mutant** (livegate arm, needs the box; r61 §8). Pre-existing,
  recorded so it is not read as covered.

- **H-b62-5 — `24REST-P1`'s residual stands:** `G-REST-d` observes the COMPUTE half only; the other four
  zeroize halves are still graded on EXISTENCE, so any could be reduced to an unlink with the suite green.
  No gate asks for more yet.

---

## Things in `GATES.md`/`CONTRACT.md` I think are wrong

**None this round** — and specifically **not** `gates/hostile-job/CONTRACT.md` §5.6, which I independently
re-measured and which is right on both halves (the out-of-root claim is an overclaim; the mode bound is the
real one). §5.6's "owed to the builder" line is discharged by `c99fccff`, plus the two sites it did not name.

`gates/rest-plaintext/CONTRACT.md` §9 and `g_rest_composition_test.go` both QUOTE the old `compute.go`
sentence as the finding's subject. They are quotations of a defect, not assertions that it still stands, so
they are correct as they are and I have not asked for a change. **A reviewer may still want to note in the
change log that the quoted original has since been corrected in the product** — that is the reviewer's row to
land, not mine.
