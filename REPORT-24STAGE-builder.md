# REPORT — `gates/zeroize-staging` built: the crypto-shred's FOURTH half

**Builder round, 2026-07-29. Base `66741d8` → `dd4edaf`.** Unit named by `REVIEW-24SBOX-24SWEEP-24STAGE.md`
§9: *"`go vet -tags gate ./gates/...` — RED on `gates/zeroize-staging` only … it is the builder's next
unit."* OPEN-FINDINGS `24STAGE-P1` (HIGH) + `24STAGE-P2` (MED), prover pass 37.

**`G-STG-a` … `G-STG-f`: 6/6 GREEN, none skipped.** Everything below was RUN on this box.

---

## 1. What was built

| # | file | obligation (CONTRACT §3) | gate |
|---|---|---|---|
| 1 | `services/knowledge/staging_shred.go` (new) | `ShredStagingDir(dir) error` | `G-STG-a`, `G-STG-b` |
| 2 | same | `StagingHalf(dir) cryptoshred.Half` | `G-STG-c` |
| 3 | `services/knowledge/sealed_open.go` | `ReopenCorpus` destroys its input on EVERY exit | `G-STG-d`, `G-STG-f` |
| 4 | `cmd/scd/main.go` | boot sweep of the staging dir, error REPORTED | `G-STG-e` |
| 5 | `cmd/scd/main.go` | `StagingHalf` as `shredEffect`'s fourth half | **none — §5** |
| 6 | `cmd/scd/provision_ingest.go` | three `_ = os.Remove(tmpPath)` → `ShredCorpusFile`, error handled | **none — §5** |

Three decisions the contract left to me are recorded in `TODO-24STAGE-builder.md` (D1–D4). The one that
matters:

**`ShredStagingDir` destroys every non-directory entry under `dir`, not a list of names.** The contract's
doc comment enumerates (promoted corpus, temp corpus, sidecars of each); its *verdict* clause is *"returns
nil IF AND ONLY IF nothing carrying mission content remains anywhere under dir"*, and `G-STG-a`'s oracle is
a WALK. A name list cannot satisfy an IFF over a directory — it is short by whatever the next filename
turns out to be, **which is this unit's own finding one level down**. So the extension of "mission plaintext
under the staging dir" is taken to be the extension of the staging dir. `filepath.Walk`, not one `ReadDir`,
because an artefact moved into a subdirectory is exactly the rename-instead-of-destroy a name list misses.
The cost is real and is `H-stg-1` below.

## 2. The commands, and the verbatim result

```
$ go test -tags gate ./gates/zeroize-staging/ -count=1 -v
--- PASS: TestG_STG_e_BootSweepsAbandonedStagingCorpus (3.83s)
      "the sealed boot swept 2 abandoned staging artefacts from …/staging"
--- PASS: TestG_STG_a_ShredStagingDirDestroysEverything   (0.02s)
--- PASS: TestG_STG_b_UnshreddableArtefactIsReported      (0.02s)
--- PASS: TestG_STG_c_StagingHalfObservesIndependently    (0.02s)
--- PASS: TestG_STG_d_ZeroizeCoversThePromotedCorpus      (2.23s)
--- PASS: TestG_STG_f_FailedReopenDestroysThePromotedCorpus (2.40s)
ok  	superconductor/gates/zeroize-staging	8.788s
```

**None of the six skipped, and the two that could have did not.** `G-STG-b` constructed a genuinely
unshreddable artefact on this filesystem rather than taking its `t.Skip`; `G-STG-d`/`G-STG-f`/`G-STG-e` all
ran against real `hdiutil` RAM scratch and, for `G-STG-e`, the real shipped `scd` booted sealed with both
Phase-4 flags. The 2.2–3.8s wall times are the mounts.

**The anti-vacuity controls the contract §4 names, re-run after every change:**

```
$ go test -tags gate -p 1 ./gates/provision-reopen/ ./gates/zeroize-plaintext/ ./gates/zeroize-shred/ -count=1
ok  superconductor/gates/provision-reopen   7.788s     ← G-REOPEN-c/e/f, "a fix that reds any of them is not a fix"
ok  superconductor/gates/zeroize-plaintext  7.105s
ok  superconductor/gates/zeroize-shred      0.454s
$ go build ./... && go vet ./...                        → clean
$ go test ./... -count=1                                → all ok (core/auth, services/guard, inference, knowledge)
```

**`gates/L2.3` is RED on `TestG_L23q_SweepReleasesTheDevice` and it is not mine.** `REVIEW` §9 handed it
over that way. I did not take it on trust — `git stash`, re-run, same single failure at HEAD without my
changes. It is `24SWEEP-P1`, REVIEWER lane.

## 3. I proved the boot sweep bites before trusting its green

`G-STG-e` is the only gate here that observes the shipped binary, so its green is the one most worth
disbelieving. I disabled the sweep (`if false && *provisionStagingDir != ""`), rebuilt, and re-ran:

```
--- FAIL: TestG_STG_e_BootSweepsAbandonedStagingCorpus (3.66s)
    G-STG-e FAILED (24STAGE-P1): scd booted a sealed mission with --provision-staging-dir …
    and the PRIOR run's mission plaintext is still readable there: [corpus.db corpus.db.staging-wal].
```

Then restored and re-measured green. The gate observes the sweep's effect, not its presence.

## 4. **A reviewer mutant has ROTTED, and this contract mandated it — measured both directions**

`gates/provision-reopen/mutants/g-reopen-d-no-shred-plaintext-staging.sh` deletes `main.go`'s
`ShredCorpusFile(stagingCorpusPath)` and expects `G-REOPEN-d` to go RED. CONTRACT §3 requires
`ReopenCorpus` to shred that same path internally on every exit, so `main.go`'s call is now inert — the
file is already gone when the closure resumes.

I did not argue this. I ran it, in throwaway clones, with the real embedder and a real sealed boot:

```
# clone at 66741d8 (pre-round HEAD), mutant applied
mutant d applied: plaintext staging corpus no longer shredded
--- FAIL: TestGReopenD_SealedMissionReopensSealed (4.44s)
    corpus PLAINTEXT "QX-1187" is readable at rest in …/staging/corpus.db        ← CAUGHT

# clone at dd4edaf (mine), same mutant, same command
mutant d applied: plaintext staging corpus no longer shredded
--- PASS: TestGReopenD_SealedMissionReopensSealed (4.48s)                        ← UNCAUGHT
```

**The mutant applies cleanly and exits 0 in both.** Its own `leftover` guard, its marker grep and its
`go build ./cmd/scd/` check all pass — every self-check it has still holds. So the rot is **silent**, which
is the shape this project has now been bitten by repeatedly (`REVIEW` §6 `H-runner-1`; the reviewer's own
"six mutants rotted SILENTLY"). Nothing re-runs a unit's mutant pass when the *product* moves underneath it.

**It is a reviewer artefact and I did not touch it.** The remedy is the reviewer's: re-anchor it on
`sealed_open.go`'s deferred shred, which is now where the behaviour lives. Note that `G-REOPEN-d`'s
*property* is not weakened — it is better served than before, since the destruction moved onto a path that
runs on all seven exits instead of one. What was lost is the mutant's ability to certify it.

## 5. What I built that NO gate observes — said out loud, not implied

Obligations 5 and 6 are frozen in CONTRACT §3 and unobservable here.

- **The fourth half's registration in `shredEffect`.** §5 admits this one ("a single argument in a slice
  literal") and it is genuinely unimportable.
- **`provision_ingest.go`'s three call sites — and this one §5 does NOT name.** That file is
  `24STAGE-P2`'s own origin: the row's evidence (`corpus.db.staging-wal`, 1330792 bytes, 476 canary hits,
  `0644`, on durable storage) came from that cleanup path, and no gate in this unit or any other executes
  it. `G-STG-a` gates the *function* the call sites now use; nothing gates that they use it.
  **`G-PROV-a` is the only gate that drives the endpoint, it is livegate, and it has no recorded mutant**
  (one of the 41 in §7). I am flagging the gap rather than routing around it.

## 6. `## HOLES`

- **`H-stg-1` — the extension of "mission plaintext" vs the extension of "the staging dir".** `D1` destroys
  everything under `dir`. Correct for a directory the product owns; destructive if an operator points
  `--provision-staging-dir` at a shared one. **No doc constrains the flag's target** — `docs/07` §3 and the
  flag's own help text both describe what the product writes there, neither says the product owns it
  exclusively. Two honest fixes: a clause in `docs/07` making exclusivity explicit, or a marker file the
  product writes at first use and refuses to sweep a directory without. **Operator/reviewer call, not mine**
  — and the IFF clause in the frozen contract cannot be satisfied without one of them.
- **`H-stg-2` — "error reported" has no defined surface at boot.** Every other fail-closed provisioning
  error in `main.go` is `log.Fatalf`. I chose `log.Printf`: a refusal to boot does not destroy the survivor
  either, and it converts a leak into an appliance that can never come up — the contract's own anti-vacuity
  warning (§4) one path over. If the reviewer wants fail-closed it is one word, and I would rather be told
  than guess silently.
- **`H-stg-3` — the rotted mutant.** §4 above. Reviewer's.
- **`H-stg-4` — CONTRACT §3 writes `ReopenCorpus` as `(*SealedStore, error)` under the comment
  `// signature UNCHANGED`.** The shipped signature is `(*Store, error)`, and the gates compile against
  `(*Store, error)`, so this is prose only and nothing is blocked. It should get a change-log row rather
  than being fixed silently — I cannot touch the contract.
  *(I named the returns `(served *Store, err error)` so the deferred shred can join into them. `served`
  rather than `st` deliberately: the body's existing `st, err := Open(stagePath)` stays byte-identical, so
  `g-reopen-f`'s anchor and any future one on that line are undisturbed.)*
- **`H-stg-5` — the 24STAGE-P2 call sites are ungated.** §5 above.
- **`H-stg-6` — `REVIEW` §5's uncovered-gate tally is 9 low, in both figures.** It says *"24 were there
  before me, 8 are mine, 32 now."* Its own quoted `just mutants` output sums to **33** pre-existing, and I
  measure **41** now: `1+5+10+1+2+9+4+3+6` (`L1.2`, `L2.2`, `L2.3`, `SPINE`, `SPINE/s6`, `guard-output`,
  `operator-runtime`, `provision`, `zeroize-staging`). `33−9=24` and `41−9=32` — **the `gates/guard-output`
  line was dropped from the arithmetic**, and it is in the quoted block at (9). The "8 are mine" figure is
  correct. This is `H-obs-3`'s own diagnosis landing on the review that deferred it: *a count hand-typed
  next to the thing it counts is derivable from it, and that it is hand-typed at all is the defect.*
- **`H-stg-7` — the RAM-device census rose again: 365 → 369 across my round** (`hdiutil info | grep -c
  'ram://'`). `REVIEW` §3 handed over 365. Four of the rise are two sealed boots plus two `G-REOPEN-d` runs
  I did in throwaway clones for §4 — i.e. **measuring the leak cost four devices**, which is `H-obs-5`
  restated: the leak's rate is a function of how often the exam runs. My own six gates carry unconditional
  device-node teardown and I did not observe them adding to it.
- **`H-stg-8` — pre-existing `gofmt` drift I deliberately did not touch.** `gofmt -l` flags
  `services/knowledge/sealed_open.go` (struct-field alignment in `SealedStore`, unrelated to my edit and
  already unformatted at `HEAD~2`), plus `cmd/scd/verbs_gate.go`, `cmd/scd/verbs_prod.go`,
  `services/knowledge/record_chain.go`, `services/knowledge/seal_crypto.go`. `gofmt` is not in
  `.golangci.yml`, so nothing enforces it; reformatting would have buried my diff in noise and could move
  lines several mutants anchor on.

## 7. State I am handing over

- `go test -tags gate ./gates/zeroize-staging/` — **6/6 GREEN**, none skipped.
- `go test -tags gate ./gates/L2.3/` — RED on `TestG_L23q_SweepReleasesTheDevice` **only**, pre-existing
  (`24SWEEP-P1`, REVIEWER lane), confirmed by re-running with my changes stashed.
- `go build ./...`, `go vet ./...`, `go test ./...` — all clean.
- `just mutants` — RED. **41 gates uncovered**, of which the 6 `G-STG-*` are mine and gate-first by design;
  see `H-stg-6` for the corrected arithmetic on the other 35.
- Working tree clean. The four untracked `drive-unmanned-*.log` files and `memory/` are not mine and were
  not touched; I added paths explicitly to every commit.

**This unit is not done and I cannot declare it done.** Done needs the reviewer's mutant pass — six mutants
here, and `H-stg-3`'s re-anchor.
