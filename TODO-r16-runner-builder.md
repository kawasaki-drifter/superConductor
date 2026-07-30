# TODO — builder round 16: the two runner items `REVIEW-F-r13-1-24CITE-P2.md` §9 handed over

*Base `f0169194`. Both items live in `scripts/mutants.sh` — my file. Neither is blocked on a gate.*

The reviewer's §9 closing line: *"Builder-lane items this pass hands over, neither blocked on me:
`restore_tree`'s created-path partition (§4a) and `id_evidence`'s non-`.sh` carve-out narrowed to
`livegate` (§4b)."*

---

## MEASURED BEFORE PLANNING — item B is bigger than the row that handed it over

`id_evidence` globs `${ie_dir}/${ie_id}*` and its `case` has two arms: `*.sh` (applies-checked) and `*)`
(counts unconditionally). **Every mutant in this tree has a `.gate` sibling — 346 `.sh`, 346 `.gate`, zero
unpaired either way.** `.gate` sorts before `.sh`, so for every id the FIRST glob hit is the `.gate`, which
falls into `*)` and returns 0.

Probe (`/tmp/probe_ie.sh`, a faithful copy of the function with `applies_cached` stubbed to shout):

```
id=g05d:  NON-.sh SHORT-CIRCUIT: g05d-names-from-the-ledger.gate -> covered, no applies-check
          => COVERED
```

…for all nine D0 ids tried. **The applies-check on the primary id path has never once run.**

End-to-end, in a throwaway clone at `f0169194`, rotting `g05d` the realistic way (rename the local in
`Names()` from `out` to `names` — product behaviour identical, mutant anchor dead, tree committed clean):

```
$ sh scripts/mutants.sh --verify-coverage gates/D0
  g05d-names-from-the-ledger.sh: ROTTED — the mutation no longer applies to the source it targets.
  ROT in gates/D0: ... the gate it certified is certified by nothing.
  all gates in gates/D0 have a recorded mutant that still applies      <-- SAME RUN
RC=1
```

**The two halves of one run contradict each other in adjacent lines.** `G0.5d` is certified by nothing and
`verify_coverage` prints the sentence saying it is covered. rc is 1 only because the sweep set it; the
coverage verdict itself is a false COVERED.

> **CORRECTED after building the fix — THIS MEASUREMENT DOES NOT SUPPORT THE CLAIM ABOVE IT, and I nearly
> shipped it in a code comment as if it did.** The output is real, but it is produced by `F-r13-1`'s
> per-FILE collapse, not by the `.gate` short-circuit: `g05_registration_test.go` holds FOUR gates and its
> id `g05` matches four mutants, so three still apply and the file reads covered whatever `id_evidence`
> does. **With the fix in place the run is unchanged** — which is how I caught it. The attributable unit is
> a gate file that is 1 gate : 1 mutant, and the real demonstration is `gates/STORE`'s `gstoreh`
> (`info` → `st` in `services/inference/ollama_store.go`): old runner *"all gates … still apply"*, new
> runner *"MISSING mutants for: … TestGStoreH_AvailableImpliesNonEmptyBlobs"*. A RED is not a right-reason
> RED, and neither is a green.

So the H-p4-5 amendment (lines 429-434: *"a `.sh` mutant counts as coverage only if it still APPLIES"*) is
**dead code on the primary path**, and has been since it landed. It is live only on the per-GATE fallback
(the `id == "g"` route), which does its own `.sh`-exists + `applies_cached` check at lines 512-514 and is
correct.

**This also changes the shape of the requested fix.** Narrowing `*)` to livegate *as literally stated* would
make `.gate` files stop counting too, and every id-carrying gate in the tree would flip to MISSING. The
`.gate` is not evidence — it is the control file of a `.sh` mutant. It must be SKIPPED, and the `.sh` must
decide. Then, separately, prose evidence narrows to livegate.

### Census — what the narrowing actually touches

`/tmp/census_ie.sh` over every id-carrying gate file, asking what `id_evidence` would match with `.gate`
skipped:

| gate file | id | first non-`.gate` match | `//go:build` line 1 |
|---|---|---|---|
| `gates/L1.3/g13_live_serving_test.go` | `g13` | `g13a-query-blind-retrieve.md` | **`livegate`** |
| `gates/L2.4/g24i_deterministic_stages_test.go` | `g24i` | *(none)* | `gate` |

Everything else matches a `.sh` first. So the narrowing is **surgical**: exactly one gate relies on prose
evidence today, and it is a genuine livegate gate — the carve-out's one intended case, preserved.

> **CORRECTED after measuring (2026-07-30, same pass). THE TABLE ABOVE IS WRONG and the error is mine.**
> It asks which file `id_evidence` matches FIRST, but the loop does not stop at a non-qualifying entry — it
> continues. `gates/L1.3/g13_live_serving_test.go` is therefore covered by `g13b-neuter-digest.sh`, not by
> the `.md` beside it. Measured directly, by disabling the carve-out entirely and re-running the tree:
> **no coverage verdict changes anywhere.** Nothing in this tree is certified by prose, so the carve-out is
> vacuous. Recorded as `F-r16-3` in the report, together with the measurement that its stated premise —
> "the one case where nothing can be applied in CI" — is false of livegate mutants, which the runner DOES
> apply in CI and defers only the verdict for. Kept anyway: what counts as evidence is a `gates/` judgement.

`g24i` has no id-prefixed evidence at all now (the reviewer deleted `g24i-deterministic.md` and named the
five replacements `g-l24i-*`, which do not match the `g24i*` glob). It therefore falls through to the
per-GATE check, which certifies it correctly off the `.gate` `-run` patterns. Intended, per §4b.

**Discriminator warning, measured:** `grep -l livegate gates/*/g*_test.go` returns 35 files; only some are
livegate. `gates/D0/g06_tripwire_honesty_test.go` contains the word ten times and is `//go:build gate`.
The discriminator is the `//go:build` line, never a grep for the word. (docs/04: comments are not evidence.)
Every gate file in the tree carries `//go:build` on line 1; no legacy `// +build` anywhere.

---

## ITEMS, in order

### 1. `id_evidence` — `.gate` is not evidence; prose is evidence only for a livegate gate  *(item B)*

- [x] 1a. Add `gate_is_livegate <gate_file>` — reads the `//go:build` constraint line ONLY, word-boundary
      match on `livegate`. Not a grep of the file.
- [x] 1b. `id_evidence` takes the gate file as a third argument. `*.gate` → `continue` (never evidence).
      `*.sh` → `applies_cached` == 0 (unchanged). `*)` → evidence only if `gate_is_livegate`.
- [x] 1c. **Prove it bites both ways before trusting the green** (my rule): a rotted `.sh` on the primary
      path must now report MISSING; the livegate `.md` must still count; a deterministic gate whose only
      evidence is a `.md` must report MISSING.
- [x] 1d. Re-measure the whole tree — the coverage verdicts must be UNCHANGED at HEAD except for what the
      fix newly and truly flags. Any flip is a finding to explain, not a number to accept.

### 2. `restore_tree` — partition the dirty set by existence at base  *(item A, §4a fix property)*

Reviewer's stated property: *"partition the dirty set into paths that exist at `base` and paths that do
not, `git checkout` the first and delete + unstage the second, and one unrestorable path must never abort
the others."*

- [x] 2a. Per-path restore, not `xargs` batch — batch is what "aborts as a unit" means. One failure reports
      and continues.
- [x] 2b. Created path = in the dirty set, absent at base, **and absent from the snapshot**. The snapshot is
      taken before the mutant runs, so a path in it is the OPERATOR's pre-existing staged-new work and must
      never be deleted. This third term is mine, not the row's, and it is what keeps the fix non-destructive.
- [x] 2c. Delete + unstage a created path, and remove the directories it created if they are left empty —
      `G0.2b`'s subject is a DIRECTORY (`gate/`), so leaving an empty one behind may not restore the tree.
- [x] 2d. Prove it bites: reproduce the reviewer's §4a measurement against the REAL `restore_tree`, before
      and after. Before must show `tracked.txt=mutated, gate-exists=yes`; after must show both restored.
- [x] 2e. Re-entrancy: every new name gets the `rt_` prefix. The signal handler calls this function and
      POSIX sh has no locals — that defect is already recorded in the header and cost a whole pass.

### 3. Frontier re-measure and report

- [x] 3a. `just gates` — 52 ok / 1 FAIL (antipattern, the A03 ledger = 14). Any other number is a finding.
- [x] 3b. Full `--verify-applies` sweep tree-wide, from a COMMITTED tree (a dirty tree reports false rot
      tree-wide — recorded gotcha).
- [x] 3c. `--apply-all` over at least one real unit end-to-end, so `restore_tree`'s new partition is
      exercised on the path that actually uses it.
- [x] 3d. `REPORT-r16-runner-builder.md` with `## HOLES`.

---

## HOLES

- **`H-r16-1` — the `.gate` short-circuit has no row and I cannot write one.** `OPEN-FINDINGS.md` is not
  mine. This is the twelfth occurrence of a builder-measured defect with nowhere to live; it is materially
  the same class as `24MUT-P2` and `F-r13-1` (a coverage mechanism reporting COVERED off something that
  certifies nothing) but it is a THIRD distinct route to it, and neither existing row describes it. If it
  lands only in this file and a `REPORT-*.md`, the next census will re-derive it from scratch.
- **`H-r16-2` — the fix cannot be gated by me.** `G0.3b` is the gate over `verify_coverage`, and it lives
  in `gates/`. Both changes here are to the instrument that decides *done*, and the only observer I am
  permitted to write is a test that does not count. The reviewer's mutant pass is the whole check.
- **`H-r16-3` — deleting a created path is the first DESTRUCTIVE act `restore_tree` performs.** Every prior
  path was additive (checkout, copy). 2b's snapshot term bounds it, but the bound is a heuristic about
  *when* a path appeared, not proof of *who* created it. A mutant that modifies a path the operator had
  already staged-new is indistinguishable from the operator's own work. I have taken the non-destructive
  reading in that ambiguity (leave it, let the snapshot restore its content) and the cost is that such a
  mutant's creation survives the restore. Stated rather than hidden.
- **`H-r16-4` — 2b loses the INDEX entry, not the content, for a pre-existing staged-new file.** The
  snapshot copy-back restores the bytes; nothing restores `git add`. Pre-existing behaviour on this path was
  a total abort, so this is strictly better, but it is not a full restore and the header comment says
  "returns the working tree to its PRE-MUTATION state".
