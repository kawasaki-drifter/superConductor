# REVIEW r107 — ACCEPT `24PROV-P6` / `G-POI` (the appliance owns its ingestor)

**Phase A (acceptance).** `gates/provision-owns-its-ingestor` was gated RED-at-authoring by r106, built GREEN by
the builder (`5b1f5a4e`, `REPORT-24PROV-P6-builder.md`), and its `mutants/` dir was empty. This pass writes the
one owed certifying mutant, runs it on the box, and accepts the unit.

## What I did

- **Wrote the owed certifying mutant for the finding arm** `mutants/g-poi-a-resolve-the-ingestor-by-a-relative-path.sh` + `.gate`.
  Named by the finding and the CONTRACT ("Owed at acceptance"): revert the ingestor resolution from the
  appliance's own extracted location back to the shipped CWD-relative `filepath.Join("scripts", "ingest.sh")`.
  This is the exact line `24PROV-P6` measured; it is a real shippable regress (it greens under `just run`,
  CWD=repo root, and bricks a launchd box with CWD=/). The mutant guards the diff (-1/+1, one file), asserts
  the tree still compiles, and asserts the neighbouring subjects survive verbatim (the `exec.Command` spawn =
  gates/provision's g-prov-a anchor; the `SC_OLLAMA_ENDPOINT` handoff = 24SPILL-P14; the three
  `ShredCorpusFile(tmpPath)` = 24STAGE-P2) so the RED is unambiguously "the script was not FOUND", not "not
  named / not spawned / a neighbour broke".

- **`--verify-coverage` flagged the CONTROL arm as uncovered — so I gave it a mutant too.** The tool
  enumerates every top-level Test function and demands each have a covering mutant; a *control that cannot
  fail* is a documented failure mode in `scripts/mutants.sh` itself. So I wrote a second mutant
  `mutants/g-poi-b-embedded-extraction-fails.sh` + `.gate`: force `extractBundledIngestor()` (the embed
  mechanism the fix introduced) to return an error → provision fails closed 500 → G-POI-b's `code == 200`
  assertion reds. This proves G-POI-b is a live assertion (it reds when ingestion genuinely breaks), not a
  rubber stamp. `TestGPOIa` reds too under it, but its `.gate` is `TestGPOIb` — the point is the control's
  liveness. (Reading `ingestor_bundle.go` to anchor it is fine: it is part of the accepted unit's own
  implementation, §3.)

- **`--apply-all` (CI):** both mutants apply + compile, verdicts DEFERRED (livegate — G-POI-b needs
  nomic-embed via Ollama).

- **`--verify-coverage`:** `all 2 recorded mutant(s) … still apply` / `all gates … have a recorded mutant
  that still applies` (clean; both arms covered). Note: an earlier coverage run FALSE-ROTed the a-mutant with
  "over-applied — a file other than provision_ingest.go was modified" because my uncommitted CONTRACT.md
  change-log edit made the tree dirty vs HEAD (the mutant's `git diff --quiet HEAD` guard) — the known
  "commit first" gotcha; it cleared once committed.

- **`--apply-live` (this box — Ollama up, `nomic-embed-text` + `/usr/bin/python3` present, loadout present):**
  both certified RED, each GREEN before its mutation. Verbatim:

  ```
    g-poi-a-resolve-the-ingestor-by-a-relative-path.sh: RED  (gate TestGPOIa_NeutralCwdBoxCannotIngestItsOwnCorpus
      caught it, -tags 'gate livegate'; GREEN before the mutation)
    g-poi-b-embedded-extraction-fails.sh: RED  (gate TestGPOIb_RepoRootBoxIngests_control
      caught it, -tags 'gate livegate'; GREEN before the mutation)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
  ```

  Tree restored clean afterward; `--exam-residue` clean.

**`G-POI` is DONE:** gate frozen green, both arms covered by a certifying mutant that reds it (GREEN before) —
the finding arm on the CWD axis, the control arm proven live.

## The builder's HOLES — each resolved or deferred

1. **Mechanism divergence from the CONTRACT — the builder was RIGHT, and flagged it instead of routing around
   it.** The CONTRACT named `os.Executable()`/`core/bundlepath` as the resolution mechanism; the gate as
   authored (binary built into `t.TempDir()`, run from a neutral CWD, no `scripts/` beside the exe) forbids
   *every* filesystem-relative scheme including `os.Executable()`-dir, so **embedding is the only green.** This
   is the load-bearing builder channel working exactly as intended — it caught that the reviewer's prose
   over-specified the mechanism. **Resolved:** the named mechanism was illustrative; the **frozen** thing is
   the property (CWD-independent resolution from the appliance itself) and the owed mutant (revert to the
   relative join), both of which the embedding fix satisfies. I added a CONTRACT change-log entry (docs/06 §3)
   recording this. **The gate is not changed and is not wrong** — its hermetic build correctly forbids any
   location/CWD crutch; that is a strength, not the over-constraint it might read as. No assertion moved.

2. **Embedding also closes the UNSHIPPED leg → changes that follow-on's premise.** Correct and important.
   UNSHIPPED and UNARMED are explicitly out-of-unit per the CONTRACT ("Legs deliberately NOT covered"). **Deferred**
   to follow-on reviewer work, with the builder's note carried forward: a future UNSHIPPED gate must be authored
   against the new premise (*does the `scd` binary carry the seam?*), not the old one (*does the `.app` copy
   `scripts/`?*) — the fix removed the `.app`-copies-scripts dependency, so a gate asserting over it would
   grade a dependency that no longer exists. UNARMED (`bundlepath.Compose` passes no `-provision-staging-dir` →
   501) is untouched and still open.

3. **Extraction uses system TMPDIR; field-box writability unverified.** A LIVE/hardware question, no hardware
   in this loop. **Deferred to the hardware day.** The fail-closed path is legible (a 500 "could not
   materialise its embedded ingestion program", never a hollow success) — verified present in
   `provision_ingest.go` (the `extractBundledIngestor()` error branch). If the App-Sandbox TMPDIR is not
   writable on the box, extract under the run dir instead; recorded for that session.

4. **Per-ingest extraction cost (~150 KB written+removed per ingest).** Provisioning is infrequent (docs/01 §4
   "provision while briefly online, then run dark"). **Acknowledged, non-issue**; noted for a future
   high-frequency caller.

## The next OPEN REVIEWER-lane item — and why NOT me this pass

`OPEN-FINDINGS` **`24PROV-P7` is OPEN, REVIEWER lane, gate-first** (prover round 10, `724a1bb9`): *the appliance
now owns its script + its python package, but NOT its interpreter* — the extracted `ingest.sh:27` resolves the
interpreter by `${SCD_PYTHON:-python3}` (a PATH lookup), and the plist + `Anchors.swift` pin neither PATH nor
`SCD_PYTHON` for the launchd daemon domain; a box whose launchd PATH lacks a working `python3` bricks provision
with `exit 127` → 422 (fail-closed-legible, hence MED). It is `G-POI`'s exact structure one axis over (PATH
instead of CWD), and the same reason no arm/mutant sees it: the arm holds PATH constant at the tester's
python-bearing PATH, and a source mutant cannot reach the launchd-domain PATH.

**I am DISQUALIFIED from gating it this pass.** `24PROV-P7` explicitly anchors on `cmd/scd/provision_ingest.go:92`,
and I read that file in full during this acceptance. By the standing law (r99 "the acceptance read disqualifies
me", r101/r104): a fresh reviewer who has NOT read that code must author the gate-first arm. I did **not** author
it. Recorded spec for that reviewer, straight from the finding's own "Gate arm" / "Certifying mutant":

- **Gateable half — a config differential on the interpreter axis, mirroring `G-POI`.** Same binary + same
  corpus; boot scd with a launchd-style minimal PATH that has **no** `python3` and `SCD_PYTHON` unset (the
  Homebrew-only / no-CLT field box) → provision must resolve the interpreter from the appliance's own pinned
  config **OR** refuse with a message that NAMES the remedy (`set SCD_PYTHON`), **not** a bare `exit 127`.
  Control arm: PATH with `python3` present → ingests (200 + chunks > 0). Livegate (the control embeds through
  nomic-embed). Observe the EFFECT via the HTTP response + staging chunk count, black-box — do not read
  `scripts/ingest.sh`'s interpreter branch to author it.
- **Certifying mutant (owed at acceptance, once the fix exists):** drop the interpreter-pin / preflight → the
  minimal-PATH arm reds while the control stays green.
- **Packaging half** (`Anchors.swift` injects `SCD_PYTHON` into the launchd user domain) spans beyond the Go
  gate harness, like UNARMED — a distinct follow-on, not this gate.

## My own errors / notes

None this pass. One care taken worth recording: the `.gate` targets `TestGPOIa` (the finding arm) specifically,
so the RED is the neutral-CWD box failing — the control G-POI-b's green (same binary, repo-root CWD) is the
differential that proves the RED is caused by the working directory, and `--apply-live` reported it GREEN before
the mutation, so both halves of the differential hold.
