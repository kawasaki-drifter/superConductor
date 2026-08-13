# PROVER PASS 140 (round 13) — out-of-loop falsifier

**HEAD `dc52a37c`. Delta `5a1120e5..dc52a37c`.** Toolchain: go1.26.4 darwin/arm64, `modernc.org/sqlite`,
`just 1.55.1`, resident Ollama (`nomic-embed-text`, `olmo3-instruct:7b`, `qwen3:14b` …), LIVE weights present
(mlx tier ran), codesign identity `Apple Development … (DUQ6HW6GK5)` present but **screen LOCKED** this pass
(SEP will not issue a key → ephemeral seal twins unreachable). Throwaway copy `/tmp/scd-prover` +
`/tmp/dupenv.go` probe torn down; live tree carries only this findings file and the AUDIT-LOG entry.

**ALL VERDICTS RUN. NO NEW FINDING.**

## The delta — three commits, none opening new falsifiable product surface

1. **`2edf0564` (Dave, docs-only)** — `24GROUND-Q1` RESOLVED, **(b)-redirect: the support veto goes
   MEANING-AWARE.** Touches `docs/00-PRODUCT.md` (decision log line 116) + one `OPEN-FINDINGS.md` row. No
   product code, no gate. Adjudicated in §4b below (intent-convergent, operator-owned).
2. **`4bf3ef2f` (builder)** — the `24PROV-P8` fix (remedy 2): the interpreter preflight now resolves from
   `cmd.Env`, not the ambient process env, to an **absolute** path used on both sides. This is the **discharge
   of my OWN pass-139 finding.** New `cmd/scd/interp.go` (`envValue`/`lookPathIn`/`executableFile`) +
   `interp_test.go` + a rewrite of the `provision_ingest.go:151-172` preflight. The builder states a
   divergent-env livegate + mutant for the handler is **owed to the loop lane** (a known, acknowledged gap —
   not a new finding).
3. **`dc52a37c` (reviewer r109)** — ACCEPTS `24PROV-P7`/`G-POT` (`gates/provision-owns-its-interpreter`),
   authored at r108, now gated over the P8-fixed code. Adds the CONTRACT + owed mutant
   `g-pot-a-drop-the-interpreter-preflight`.

§1 therefore reduces to: **is the P8 fix (discharge of my own finding) actually sound, and does the accepted
gate have teeth against the fixed code?** Both answered by execution below.

## The P8 fix is SOUND and MEASURED — the "one source of truth" invariant is real, not coincidental

My pass-139 finding was: the preflight read its interpreter from the AMBIENT env
(`os.Getenv("SCD_PYTHON")` + a bare-name `exec.Command` whose `LookPath` resolves against the ambient PATH
regardless of `probe.Env`), while the child resolves `${SCD_PYTHON:-python3}` against `cmd.Env` — agreeing
only by today's coincidence that `cmd.Env` PATH/`SCD_PYTHON` equal the ambient ones.

The fix closes it and I verified the closure by RUN, not by re-reading the comment:

- **C1 — resolution is against `cmd.Env`, no ambient fallback.** `envValue(cmd.Env, "SCD_PYTHON")` and
  `lookPathIn(python, envValue(cmd.Env, "PATH"))` both read `cmd.Env`. `lookPathIn` iterates the *given* PATH
  and returns an absolute path; a name with a separator is checked directly; a bare name against an EMPTY
  child PATH **fails** (no ambient fallback). Unit tests GREEN by run:
  `TestEnvValue_LastWins`, `TestLookPathIn_ResolvesAgainstGivenPATH_NotAmbient`,
  `TestLookPathIn_AbsoluteAndNonExecutable` — `ok superconductor/cmd/scd 0.398s`.

- **C2 — the child runs the EXACT absolute interpreter the probe validated (the tightest possible closure),
  MEASURED.** After resolving, the fix appends `SCD_PYTHON=<abs>` to `cmd.Env` (last entry) and the probe runs
  that same abs with `probe.Env = cmd.Env`. `ingest.sh:27` reads `${SCD_PYTHON:-python3}` and `:32` execs it
  directly — so the child never PATH-searches again. The one residual is which of the duplicate `SCD_PYTHON`
  entries bash honours if the original was a *bare* name pointing elsewhere. I MEASURED it with a
  Go-constructed duplicate env (exactly how the product builds `cmd.Env`): first=`python3`→dir A, last=abs→dir
  B; macOS `/bin/bash` `${SCD_PYTHON:-python3}` ran **`RAN=B`** — the appended absolute path, i.e. exactly what
  the probe validated. So "resolve ONCE, from `cmd.Env`, to an absolute path, used on both sides" is a real
  invariant on this platform, not the coincidental agreement the fix set out to eliminate. The formerly-false
  `:138` comment is now true by construction.

- **C3 — the no-CLT stub is caught by the RUN, not merely `LookPath`.** `lookPathIn`/`executableFile` only
  check the mode `0o111` bit, so `/usr/bin/python3` (the no-CLT shim, which *is* executable) resolves — but
  the subsequent `probe.Run()` of `<abs> -c pass` executes it, and the stub exits non-zero non-interactively →
  refused with the `SCD_PYTHON`-naming message. The stub itself is **UNREACHABLE-BY-PROVER** (CLT is installed
  on this box) but the mechanism (RUN, not LookPath) is the correct one and is what the gate's legible-refusal
  branch exercises.

- **C4 — nothing downstream re-resolves python past the pinned abs.** Read `scripts/ingest.sh` in full: it
  uses `${python}` consistently, `cd`s to the extracted root, and `exec`s the interpreter directly with
  `-m ingestion.ingest`. The comment (`:12-15`) states the deterministic path is pure stdlib — **no `uv
  sync`, no pip, no network**. So the pinned absolute `SCD_PYTHON` is the only interpreter on this path; the
  preflight's guarantee is complete for the seam it guards. (`ingestion/` python internals are beyond the
  seam and beyond the finding's scope.)

- **C6 — the interpreter is env-supplied, not request-supplied; the `#nosec` is justified.** `SCD_PYTHON`/PATH
  come from the launchd domain env (`Anchors.swift`/operator), never from the HTTP request; the only
  request-derived value is `corpus_dir`, validated as an existing directory before the spawn. This is
  T5-adjacent (request→resource confinement) and stays confined.

## The accepted gate has teeth against the fixed code — MEASURED

- **Non-vacuous by run.** Both arms GREEN on the same binary, same corpus, only the interpreter axis varying:
  `TestGPOTa` (python-stripped PATH, `SCD_PYTHON` unset) → **legible refusal 500 naming `SCD_PYTHON`** via the
  new P8 path (body: `"python3" not found in the child PATH`); `TestGPOTb` control → **ingests through the
  resident embedder**. `ok superconductor/gates/provision-owns-its-interpreter 3.614s`. Note the refusal body
  now carries the P8 error text — the gate genuinely exercises the fix, not the pre-P8 preflight.
- **Owed mutant sound, right-reason bite, green-before.** Hand-applied the r109 mutant
  `g-pot-a-drop-the-interpreter-preflight` (removed the resolve+probe block, `-1322` bytes): `TestGPOTa`
  **FAILS 422/0-chunks** with the raw `ingest.sh: line 32: exec: python3: not found` (NOT naming
  `SCD_PYTHON`) — the exact illegible-brick the finding is about — and is GREEN with the block present. The
  acceptance is honest.

## Tripwires — ALL FIVE accounted for, 4 GREEN BY RUN + 1 partial (SEP unreachable this pass)

- **T1 seal-fails-closed** — shipped persistent-custody family GREEN by run (`just tripwire`):
  `TestG_L23j_`, `TestG_L23m_` (3/3), `TestG_L23n_` (2/2), `TestG_L23p_` (2/2), zeroize-plaintext
  `TestGPT[abcdef]_` 6/6. **Ephemeral SEP twins `TestG_L23[abcd]_` UNREACHABLE-THIS-ROUND** — screen LOCKED,
  SEP will not issue a key (1 ran, 3 skipped, "a SKIP is NOT a pass"). Last genuine 4/4 codesigned proof: pass
  138 (`2a07f2d6`).
- **T2 sandbox-denies-network** — LIVE BY ENFORCEMENT: `TestG12a_NetworkDeniedByEnforcement`
  `ok gates/L1.2 0.293s`.
- **T3 provenance-never-launders** — WIRE green (`TestG12g_SandboxProvenanceIsComputedOnly`, deterministic) +
  **TIER LIVE green** (`TestG13e` `ok gates/L1.3 1.920s`, mlx weights executed). The grounding-**ORIGIN** half
  (`docs/00:47`) is the known-open `24GROUND` arc — now **REDIRECTED to a meaning-aware veto** by Dave's Q1
  (P10/G-SPC retired), tracked, not a silent regress.
- **T4 record append-only** — GREEN by run (`just tripwire`): surface `TestG22a`, EFFECT `TestG22g`,
  tamper-DDL `TestG_L22h_` 5/5, reopen-carry unsealed `TestGReopenG` + sealed `TestGReopenE`.
- **T5 no-unauthenticated-file-read** — GREEN by run: `TestGStoreI_TraversalTagFailsClosed` (1/1) +
  read-contained `TestG12j`. (The full 14-route 401 sweep was not re-run this pass; the traversal-confinement
  template the tripwire names is green.)

## §4b intent pass — a design pivot landed, so run it (not skipped)

`docs/00-PRODUCT.md` re-read FROM FILE (`:41-52` the provenance/grounding rules + `:107-116` decision log).
**Self-check first: my compressed summary of the grounding arc matched the file** — P4→P9→P10 is one law
descending the granularity axis, its two walls (over-admit Wall A / over-refuse Wall B) coupled through the
same bigram signal, structurally unable to reach `:47`'s immutable over-grounding zero. **No prover drift.**

The `24GROUND-Q1` (b)-redirect (decision line 116) is **intent-CONVERGENT, not drift**: it routes
`grounding.ChunkBacksClaim` off the lexical/bigram axis onto a meaning-aware entailment check *precisely
because* the lexical axis provably cannot reach `:47`. It reuses `docs/01 §1`'s *efficient specialists*
portfolio (a small local NLI specialist — resident, air-gap-hostable, and needed) and the existing
model-asserts / product-vetoes attribution-turn shape (no new resident capability beyond what the design
already contemplates); it keeps the `ungrounded→measured` F1 upgrade ((b)-remove NOT chosen) and holds
`G-SUP`/`G-SPF` as the acceptance bar. It is consistent with `:42` ("grounding is structural, not a prompt
instruction" — a model-asserts/product-vetoes NLI veto is structural) and `:50` ("provenance never launders" —
the veto only ever DOWNGRADES measured→ungrounded, never the reverse). Operator-decided by Dave.
**No drift candidate, no OPERATOR row.**

## Probe classes this pass (8)

1. discharge-soundness of my own P8 finding (fix reads `cmd.Env`, no ambient fallback) — RUN (unit tests).
2. **probe-vs-child interpreter identity** — does the child run EXACTLY the interpreter the probe validated —
   MEASURED via Go-constructed duplicate-`SCD_PYTHON` bash resolution (last-wins, `RAN=B`).
3. downstream re-resolution (does `ingest.sh`/`uv` re-resolve python past the pinned abs) — READ, cleared.
4. acceptance-mutant soundness / right-reason bite (drop-preflight → G-POT-a reds raw-127, green-before) — RUN.
5. gate non-vacuousness by run (a refuses-legibly vs b ingests, same binary, EFFECT chunk-count) — RUN.
6. request-derived-value / `#nosec` trace (interpreter is env-supplied, `corpus_dir` validated) — reasoned.
7. tripwire re-execution (T1–T5, 2 LIVE; T1 ephemeral half SEP-unreachable) — RUN.
8. intent justification-chain to `docs/00` (§4b, the Q1 redirect) — RUN.

## Blind-spot note

This delta is a discharge of MY OWN pass-139 finding + a gates-only acceptance of the unit that finding lives
under + a docs-only operator decision. The honest shape for such a delta is **NO NEW FINDING** — the product
change is small and closes the exact hole I measured. The distinctive value here was NOT trusting the fix's own
"one source of truth" comment: a RUN of macOS bash's duplicate-env resolution proved the invariant is *real*
(last-wins picks the pinned abs) rather than a second coincidence, and a hand-run of the acceptance mutant
proved the gate has teeth against the *fixed* code, not merely the pre-P8 preflight. The one acknowledged
residual — a divergent-env livegate certifying the handler's `cmd.Env` resolution — is **owed to the loop lane
by the builder**, not a fresh finding. `/tmp/scd-prover` + `/tmp/dupenv.go` torn down; live tree carries this
findings file and the AUDIT-LOG entry only. No `OPEN-FINDINGS` row (nothing to file; Status is Dave's).
