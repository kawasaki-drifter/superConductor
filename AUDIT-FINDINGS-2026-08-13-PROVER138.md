# PROVER PASS 138 — out-of-loop falsifier

**Date:** 2026-08-13
**Delta audited:** `854d4200..2a07f2d6` — reviewer **r107** accepting `24PROV-P6` / `G-POI`
(`gates/provision-owns-its-ingestor`). Two commits: `1da6e5f0` (ACCEPT + owed revert-to-relative mutant) and
`2a07f2d6` (control-arm covering mutant). **The delta is GATES-ONLY — zero product change.** The embed fix
(`5b1f5a4e`, `embedded_ingestor.go` / `//go:embed`) itself landed before pass 137 and was audited there
(finding `24PROV-P7` filed on its interpreter/PATH residual). This pass audits the *acceptance* work:
the two owed certifying mutants, plus the standing tripwires.

**Toolchain:** go1.26.4 darwin/arm64, `modernc.org/sqlite`, `just 1.55.1`, `/usr/bin/sqlite3 3.51.0`, resident
Ollama (`nomic-embed-text:latest` embedder + `olmo3-instruct:7b`), codesign identity
`Apple Development: dave@davehill.org (DUQ6HW6GK5)` present (my first `security find-identity … grep Developer`
returned 0 because the identity is an *Apple Development* cert, not a *Developer ID* — corrected: T1 IS
reachable). Throwaway clone `/tmp/poi-audit` at HEAD, torn down. Live tree carries only this findings file and
the AUDIT-LOG entry — **no OPEN-FINDINGS row: no new finding this pass.**

**ALL VERDICTS RUN.**

---

## Result: NO NEW OPEN FINDING from the classes run this pass.

The two owed mutants are **SOUND BY RUN**; the fix already carried its own finding (`24PROV-P7`) forward from
pass 137; all five tripwires are GREEN BY RUN.

### §1 — the accepted unit's mutants, verified by execution

Because the delta is gates-only, §1 collapses to: *are the two owed mutants honest gate-teeth — do they bite
for the right reason, GREEN before?* Independent RUN on the box (not a re-read of r107's `--apply-live`):

- **Baseline GREEN at HEAD:** `go test -tags 'gate livegate' -run TestGPOI ./gates/provision-owns-its-ingestor/`
  → `TestGPOIa` PASS (neutral-CWD box **ingested 8 chunks** through the resident nomic-embed — the embed fix
  works), `TestGPOIb` PASS. `ok 4.721s`.

- **`sh scripts/mutants.sh --apply-live gates/provision-owns-its-ingestor`** → both RED, each GREEN before:
  ```
  g-poi-a-resolve-the-ingestor-by-a-relative-path.sh: RED  (gate TestGPOIa … caught it; GREEN before)
  g-poi-b-embedded-extraction-fails.sh:               RED  (gate TestGPOIb … caught it; GREEN before)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
  ```

- **g-poi-a bites for the RIGHT reason (the prover's distinctive check).** Applied the a-mutant by hand:
  diff is exactly **-1/+1**, reverting `filepath.Join(ingestorRoot,"scripts","ingest.sh")` →
  `filepath.Join("scripts","ingest.sh")` (the shipped `24PROV-P6` line). Ran the finding arm with `-v`:
  `G-POI-a FAILED … POST /v1/provision/ingest → 422, staging chunks=0` — **the exact finding mechanism**
  (script-not-found from a neutral CWD), not an incidental error. Ran the control under the same mutant:
  **G-POI-b STAYS GREEN** (repo-root box still ingests). The configuration differential holds live — the RED
  is caused by the working directory, nothing else.

- **g-poi-b makes the control a live assertion, not a rubber stamp.** It forces `extractBundledIngestor()` to
  return an error → provision fails closed 500 → G-POI-b's `code==200` assertion reds. This closes the
  `--verify-coverage` gap the reviewer flagged (*"a control that cannot fail is a documented failure mode"*):
  every top-level Test fn now has a covering mutant. **Coverage is complete AND the two mutants together fence
  BOTH halves of the fix** — a (appliance-relative *resolution*) and b (the *extraction* mechanism itself);
  a defect in either reds the gate.

- **No rot / over-application.** Each mutant guards its diff (-1/+1, single file), preserves the neighbouring
  frozen subjects verbatim (`exec.Command(... ingestSh ...)` = gates/provision's g-prov-a anchor;
  `SC_OLLAMA_ENDPOINT` handoff = 24SPILL-P14; three `ShredCorpusFile` = 24STAGE-P2 for the a-mutant;
  `superconductor.ExtractIngestor(dir)` for the b-mutant), and asserts the tree compiles. Confirmed by reading
  the applied diff — the a-mutant touched only the one resolution line.

- **The next axis is already filed, not re-filed.** The one probe I'd run next — the *interpreter/PATH* axis
  (`ingest.sh:27` `${SCD_PYTHON:-python3}` is a PATH lookup the launchd domain doesn't pin) — is my own
  pass-137 finding **`24PROV-P7` (MED, REVIEWER, gate-first), OPEN**, and r107 records it as the next queue
  item (and correctly disqualifies itself from gating it, having read `provision_ingest.go`). I did NOT
  duplicate it.

### §3 — tripwires, ALL FIVE GREEN BY RUN (stronger than pass 137, where T1/T2/T3 were unreachable)

- **T1 seal-fails-closed:** GREEN. `just tripwire` ran the ephemeral codesigned twins **4/4**
  (`TestG_L23[abcd]_`, signed `Apple Development … (DUQ6HW6GK5)`) + persistent custody/wrap/loader subset
  (`TestG_L23j/m/n`). The software-key-accepted mutant is the tooth.
- **T2 sandbox-denies-network:** GREEN **BY LIVE ENFORCEMENT** —
  `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → `ok 0.291s`.
- **T3 provenance-never-launders:** WIRE green (`TestG12g_SandboxProvenanceIsComputedOnly`, deterministic) +
  **TIER LIVE green** (`go test … -run TestG13e ./gates/L1.3/` → `ok 2.097s`, executed through the resident
  model). The *grounding-ORIGIN* half stays the known-open `24GROUND-P4/P9/P10` arc — a standing lane, not a
  silent regression; nothing in this pass's delta touches it.
- **T4 record append-only:** GREEN — surface (`TestG22a`) + EFFECT (`TestG22g`) + tamper-EVIDENT DDL
  (`TestG_L22h_`) + reopen-carry (sealed + unsealed), all executed via `just tripwire`.
- **T5 no-unauthenticated-file-read:** GREEN — `TestGStoreI_TraversalTagFailsClosed` 1/1 (the 24SEC-1
  traversal template).

No tripwire regressed; `G-POI` / the embed touches no tripwire target.

### §4b — intent (self-check first, per the section's own instruction)

`docs/00-PRODUCT.md` re-read FROM FILE (§1 `:10-20`, §5 `:92`, the provenance/grounding rules `:40-52`). **My
compressed intent summary matched the file — no prover drift** to record. `G-POI` reaches a `docs/00`
invariant DIRECTLY: §1 (*the box is a single unit that provisions itself*) + §5 (*no terminal, ever*) — a box
that cannot find its own ingestion program, with no terminal to repair it, is exactly what §1/§5 forbid. The
acceptance adds only certifying mutants (honest gate-teeth), no capability; the new `package superconductor`
embed is minimal scaffolding justified by §1, not loop-introduced accretion. **No drift candidate, no
OPERATOR-lane row.**

---

## Probe classes run this pass (§2 blind-spot log)

1. **Owed-mutant soundness by RUN** — apply-live both mutants, GREEN-before confirmed independently.
2. **Right-reason verification** — hand-applied a-mutant, read the actual 422/0-chunks failure + the -1/+1 diff.
3. **Configuration-differential integrity** — G-POI-b stays GREEN under the a-mutant (RED is the CWD, not the pipeline).
4. **Coverage completeness** — b-mutant makes the control a live 200-assertion; both halves of the fix fenced.
5. **Over-application / rot** — neighbour-subject preservation (g-prov-a, 24SPILL-P14, 24STAGE-P2, ExtractIngestor) read in the applied trees.
6. **Tripwire re-execution** — all five by RUN, 2 LIVE (T2 sandbox, T3 tier) + T1 codesigned twins.
7. **Duplicate-finding guard** — confirmed `24PROV-P7` already OPEN; did not re-file the interpreter axis.
8. **Intent justification-chain** — `docs/00` re-read from file; self-check clean.

**BLIND-SPOT NOTE.** A gates-only acceptance delta yielding NO new finding is the expected and honest shape:
the product change it accepts was already audited one pass earlier (pass 137, `24PROV-P7`), and an acceptance
that adds only certifying mutants has no new product surface to falsify. The distinctive value this pass is
RUNNING the two owed mutants to confirm they bite for the right reason (the a-mutant's 422/0-chunks vs an
incidental failure; the control-arm mutant closing the `--verify-coverage` hole) rather than trusting r107's
`--apply-live` transcript, and re-proving all five tripwires by execution — including the two LIVE ones and
the codesigned seal twins that pass 137 could not reach. **No OPEN finding from the classes run this pass.**
`/tmp/poi-audit` torn down; live tree carries only this file and the AUDIT-LOG entry.
