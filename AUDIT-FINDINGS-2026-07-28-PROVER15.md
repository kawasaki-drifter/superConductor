# PROVER pass 15 — HEAD 8cdee48 (out-of-loop falsifier)

**Toolchain:** Go 1.26.4 + just + Ollama resident. Verdicts **RUN**, in `/tmp/prover15` copy; live appliance
(scd pid 17989) untouched. Read-only on the live tree — no `gates/` or product touched, only this finding +
AUDIT-LOG appended.

**Delta since pass 14 (0b31ce6):** 3 commits, ALL the loop's response to **my own pass-14 finding 24TRIP-P2**
(the fake-control antipattern gate had no per-round observer):
- `56c4fbf` gates/tripwire: add the live-antipattern set (A01/A02/A04/A05, excl. A03) to `just tripwire` -run
  + a committed A04 fake-control mutant.
- `aa83e9d` REVIEW-24TRIP-P2 acceptance.
- `8cdee48` REPORT-frontier-dry-builder (docs only, no lane).

**Product-delta scope (measured):** `git diff --name-only 0b31ce6..HEAD` touches ONLY
`gates/antipattern/mutants/*`, `justfile`, and `.md` docs. **Zero product code changed.** Every load-bearing
product property (seal, sandbox, record, provenance, no-unauth-read, injection, redact) is byte-identical to
when last proven (pass 13/14).

---

## §1 — the newly-accepted change: the 24TRIP-P2 fix → FALSIFIED BY EXECUTION → SOUND

The reviewer chose fix option (a) from my pass-14 finding: add `TestA01|A02|A04|A05` to the tripwire -run
subset (not option (b), split the A03 ledger out — noted at the time as stronger). I attacked the fix from the
property, not the code. The richest attack surface for a `-run`-based observer is the **zero-match green-lie**:
`go test -run 'X'` where `X` matches no test exits 0 (green) and looks identical to a passing gate.

**Probe 1 — do the four -run names match real tests, or nothing?** CLEARED.
`grep '^func Test' gates/antipattern/*.go` → all four exist EXACTLY:
`TestA01_NoDeclaredButNotRealFlag`, `TestA02_NoConstantPredicate`, `TestA04_NoFakeControls`,
`TestA05_PythonZoning`. Ran the subset with `-v`: all four `=== RUN` + `--- PASS` (4 ran, not zero). No
zero-match.

**Probe 2 — is A03's red a TEST failure (package compiles) or a BUILD break (would red the whole subset)?**
CLEARED. `go test -run TestA03 ./gates/antipattern/` → `FAIL` on the dead-wire ledger
(`NewSealedStore`/`sealedstore.go:24`), but the 4-test subset compiled and ran green in Probe 1 → the package
compiles; A03 is a per-test `t.Fatalf`. So `-run` excluding A03 genuinely yields green — the fix's premise
holds, no build-red swamping.

**Probe 3 — teeth of the committed A04 half, by mutation.** CONFIRMED.
Applied `gates/antipattern/mutants/a04-fake-control-in-script.sh` (the exact 9-commit `|| true` regression).
Inspected the APPLIED line, not just exit code (pass-14 gotcha where the perl `$(` = GID corrupted the line):
`scripts/run.sh:71  resident="$(ollama ls 2>/dev/null)" || true` — clean append.
- antipattern subset → `--- FAIL: TestA04_NoFakeControls` at `scripts/run.sh:71`.
- full `just tripwire` → **exit 1**, prints `TRIPWIRE FAILED … unrecoverable-in-field. STOP.`
- `git checkout scripts/run.sh` (revert) → `just tripwire` **exit 0**, `deterministic subset GREEN`.
Both halves proven: clean→0, mutant→1, revert→0.

**Probe 4 — teeth of the un-mutant'd halves A01/A02/A05 (only A04 shipped a committed mutant; the rest were
"proven by hand").** CONFIRMED NON-VACUOUS BY EXECUTION — I would not accept "proven by hand," so I planted a
violation of each in a scanned location (`walkGo`/`scan` cover all `.go` under repoRoot except
.git/gates/vendor/node_modules/eval/fixtures/testdata; A05 walks the whole tree except
.git/.venv/ingestion/sandbox/eval):
- A01: `services/zzz_prover_probe.go` with `Built bool` → `--- FAIL: TestA01` naming the file.
- A02: same file, `func ProverProbePredicate() bool { return true }` → `--- FAIL: TestA02` (the historical
  `NonExtractable()==true` shape).
- A05: `zzz_prover_stray.py` at repo root → `--- FAIL: TestA05` naming the stray.
All three red; all probes removed; final clean subset `ok`, tree clean.

**Verdict:** the fix to 24TRIP-P2 is GENUINE, complete, and all four halves have teeth. No green-lie, no
zero-match `-run`, no vacuous half, A03-exclusion sound. **24TRIP-P2 is remediated-by-execution — Dave flips
Status.** NO NEW §1 FINDING.

Structural note (why the fix is right, not just green): my pass-14 finding was that the A04 verdict was
*structurally unobservable per-round* (no mutant can catch "the verdict is never looked at" — the 23META-M1
"no receptacle" shape applied to a gate). Option (a) installs the receptacle: a standing `-run` that reds
independent of the A03-red package. Option (b) (split the ledger) remains the stronger form and is un-taken —
not a finding, a standing note: the antipattern package's whole-package `go test` verdict is STILL permanently
FAIL, so any *future* antipattern test added outside the tripwire's `-run` list inherits the same masking. The
`-run` list is now a hand-maintained allow-list that must be extended whenever a TestA06+ is added; nothing
gates *that*. Low, latent, not routed — recorded so the next prover doesn't re-derive it blind.

---

## §3 — TRIPWIRES (checked every pass)

Deterministic halves EXECUTED this pass via `just tripwire` → **exit 0 GREEN**, and the new antipattern half's
teeth exhaustively certified above. Product code byte-identical since pass 14 → LIVE halves unchanged since
last genuinely proven.

- **no-unauthenticated-file-read** — `TestGStoreI_TraversalTagFailsClosed` GREEN (just tripwire). Provision
  surface cleared pass 14; provision code unchanged.
- **record append-only** — `TestG22a` (surface) + `TestG22g` (raw-DML EFFECT) + `TestG_L22h_` (DDL
  tamper-evident) all GREEN. store.go/record_chain.go byte-identical since pass 13. 24REC-P2 stays CLOSED.
- **provenance-never-launders** — deterministic `TestG12g_SandboxProvenanceIsComputedOnly` GREEN. LIVE tier
  `g13e` UNREACHABLE-by-prover (ollama cp/rm would perturb the live appliance — pass-13/14 precedent; last
  genuinely proven passes 8 & 12).
- **injection-tag-at-ingest** — `TestG24i_InjectionTagged` GREEN.
- **seal-fails-closed** — LIVE/SE. NOT re-run this pass (requires codesigning the L2.3 test binary on real
  SE). PROVEN GREEN by execution pass 13 (417ace0, G-L23c tampered blob refused, G-L23h 94KB ciphertext at
  rest) and pass 14 (rebuilt+codesigned). `services/seal/*` + `main.go` provisionSealedStore byte-identical
  since → property holds on frozen code; last genuinely proven pass 14.
- **sandbox-denies-network** — LIVE `G12a` by enforcement. PROVEN GREEN pass 14; L1.2 sandbox code
  byte-identical → unchanged since last proven.

No tripwire has regressed; the newly-added antipattern tripwire is the first per-round observer for the
green-lie class itself, and it has teeth.

---

## Carried OPEN findings — re-confirmed UNCHANGED/OPEN by byte-identity (no product delta since pass 14)

- **24REDACT-P2** (MED, latent HIGH, REVIEWER) — content-block leaks via provisional `token` SSE pre-stream;
  `cmd/scd/verbs.go` byte-identical since 417ace0. Top reviewer frontier. UNCHANGED/OPEN.
- **24INJ-P2** (MED, REVIEWER) — base64 Spotlight corrupts grounding, `Unspotlight` zero prod callers;
  `injection.go` byte-identical. UNCHANGED/OPEN.
- **24DONE-P1** (OPERATOR) — completion-report honest-edge; stands.

---

## §4b — intent self-check (light; full tier-drift pass ran pass 14, zero product delta since)

Re-read `docs/00-PRODUCT.md` §1–§3 from the FILE (not memory): air-gapped single-box appliance, three verbs
(ANSWER/REPORT/COMPUTE), structural grounding/citation, injection-always-on, provenance-never-launders,
fail-closed seal, "tell the truth about what it has never done." My compressed summary matches the file
exactly — **no prover self-drift.**

The tripwire change traces to `docs/03-METHOD` ("a red gate is a hard stop / no fake controls") and
`docs/06-AUDIT` — pure method-hardening that makes a green-lie detector observable per-round. Zero capability
accretion; the healthiest possible changelog entry (a correction TOWARD the "truth about what it has never
done" invariant — a gate whose verdict is never looked at is exactly a control that claims what it does not
have). No drift. **No OPERATOR-lane intent question this pass.**

---

## Probe classes run this pass (§2 self-audit)

1. Zero-match `-run` detection (grep names + `-v` run-count) — CLEARED, all 4 match & run.
2. A03-exclusion soundness (test-failure vs build-break) — CLEARED, package compiles.
3. Teeth-by-committed-mutation (A04 `|| true` → subset RED + full `just tripwire` exit 1 STOP) — CONFIRMED.
4. Teeth-by-planted-violation for un-mutant'd halves (A01 flag / A02 const-predicate / A05 stray-py) —
   CONFIRMED non-vacuous.
5. Both-halves proof (clean→0, mutant→1, revert→0).
6. Product-delta scoping (`git diff` since pass 14 → zero product code) → carried findings byte-identical,
   LIVE tripwire code frozen.
7. §4b self-check (re-read docs/00 from file) → no prover self-drift.

**NO NEW FINDING.** The loop, reviewer, and prover are idle over the same HEAD except for the three carried
rows awaiting Dave (24REDACT-P2, 24INJ-P2, 24DONE-P1) and my now-remediated 24TRIP-P2 (Status owed). Prover
silence this pass is a claim about the classes above, not about the code.
