# PROVER PASS 139 — audit of `24PROV-P7` / `G-POT` build (`6eb321ed`)

*Out-of-loop falsifier. Delta `2a07f2d6..6eb321ed` = one product change: builder `6eb321ed` built the
`24PROV-P7` P2 half — a preflight in `cmd/scd/provision_ingest.go` that runs `${SCD_PYTHON:-python3} -c pass`
before spawning the ingestor and refuses 500 (naming `SCD_PYTHON`) if it fails. All verdicts RUN on-box
(go1.26.4 darwin/arm64, resident Ollama up, `/opt/homebrew/bin/python3` — this box is itself a Homebrew-python
box). Throwaway copy `/tmp/scd-prover` (git-archive of HEAD) torn down.*

---

## 1 FINDING — `24PROV-P8` (LOW, REVIEWER lane, gate-first)

### THE PREFLIGHT ADDED TO FIX `24PROV-P7` READS ITS INTERPRETER FROM A DIFFERENT ENVIRONMENT SOURCE THAN THE CHILD IT GUARDS

**Where.** `cmd/scd/provision_ingest.go:145-156` (the P2 preflight), against `:99` + `:117-124` (the actual
ingestor spawn and its `cmd.Env`) and `scripts/ingest.sh:27` (the child's interpreter resolution).

**The property claimed.** The preflight's own comment, `:138-139`:

> "resolving it EXACTLY as ingest.sh:27 does (`${SCD_PYTHON:-python3}`, against the same PATH the child
>  inherits via cmd.Env) and RUNNING it"

i.e. the preflight is asserted to be a faithful proxy for the child's interpreter resolution — it tests *the
same interpreter, selected the same way, from the same environment* the child (`ingest.sh`) will use.

**The effect measured — the preflight selects the interpreter from the daemon's AMBIENT environment, not from
`cmd.Env`.** Two independent mechanisms, both measured:

1. **The bare name (`python3`) is resolved via `LookPath` against the process's ambient `PATH`, NOT
   `cmd.Env`'s `PATH`.** `exec.Command("python3", …)` at `:149` calls `LookPath("python3")` at construction
   time using `os.Getenv("PATH")` — the daemon's ambient PATH — and stores the result in `cmd.Path`. Setting
   `probe.Env = cmd.Env` at `:150` afterward does **not** change which binary was resolved; `cmd.Env` is only
   the environment handed to the child, never the PATH `LookPath` consulted. MEASURED with a standalone Go
   probe (`/tmp/lookpath-probe`): ambient `PATH` stripped of every `python*`, `cmd.Env`'s `PATH` set to the
   real python-bearing PATH →

   ```
   RESULT: FAILED even though cmd.Env PATH has python3 → LookPath used AMBIENT (stripped) PATH.
   err=exec: "python3": executable file not found in $PATH
   ```

   The command failed although `cmd.Env` carried a working python3 — proof that resolution ignores `cmd.Env`.

2. **`SCD_PYTHON` is read from the ambient environment, not from `cmd.Env`.** `:145`
   `python := os.Getenv("SCD_PYTHON")` reads the daemon's ambient `SCD_PYTHON`. The child (`ingest.sh:27`,
   `python="${SCD_PYTHON:-python3}"`) reads `SCD_PYTHON` from **`cmd.Env`** — the environment `:124` composes
   and `:99` hands `/bin/bash`. Two different physical sources for the one logical value.

So the comment's justification ("against the same PATH the child inherits via cmd.Env") is **measured-false**:
the child inherits `cmd.Env`; the preflight consults the daemon's ambient env.

**Why it does not misbehave TODAY (the honest part).** `childEnv` (`:117-123`) is built by copying
`os.Environ()` verbatim, dropping only `SC_OLLAMA_ENDPOINT=`/`OLLAMA_HOST=`, then appending
`SC_OLLAMA_ENDPOINT`. It does **not** touch `PATH` or `SCD_PYTHON`. Therefore `cmd.Env`'s `PATH` ==
ambient `PATH` and `cmd.Env`'s `SCD_PYTHON` == ambient `SCD_PYTHON`, and preflight ≡ child by coincidence.
The G-POT gate is GREEN by run because of this coincidence, not because the comment is true.

**Reach / blast radius — LOW, latent, graded by the one feature away.** The two sources agree only while
`childEnv` mirrors ambient. The single change most likely to break that is **this finding's own unbuilt P1
half** — "resolve the interpreter from the appliance's own config" (24PROV-P7 fix shape P1). There are two
ways to build P1:

- **The prescribed way (Anchors.swift `launchctl setenv SCD_PYTHON …` into the launchd user domain).** This
  makes `SCD_PYTHON`/`PATH` part of the daemon's **ambient** env, which `childEnv` then copies. Preflight
  reads ambient → correct. **Does NOT trigger this finding.** (Stated so the finding is not overclaimed.)
- **The natural Go-seam way (the daemon looks up the box's python — via `bundlepath`, a config file, whatever
  — and injects `SCD_PYTHON`/`PATH` into `childEnv` right here at `:117-124`, avoiding Swift).** Then
  `cmd.Env` carries a working interpreter the **ambient** env does not. The child would ingest; the preflight,
  reading ambient, would **refuse 500** — a false-closed brick on a box P1 just made serviceable, delivered by
  the very preflight that was added to keep provision legible. The P7 brick returns, one implementation choice
  later, wearing the fix's own uniform.

No current safety-invariant breach: fails closed, leaks nothing (see Cleared C3). This is availability
robustness of the P2 fix plus a measured-false correctness comment — LOW.

**Why the gate and its mutant miss it (docs/06 §0).** `G-POT` boots the daemon with `cmd.Env = env`
(`gate test :127`) where `env` carries the stripped PATH — so **the daemon's ambient env IS `cmd.Env`** in
every arm, by construction. The gate can never make ambient ≠ `cmd.Env`, so it cannot distinguish "preflight
reads ambient" from "preflight reads `cmd.Env`" — both evaluate to the identical value in both arms. The
certifying mutant (remove the preflight) tests the preflight's *presence*, not *which source it consults*. The
gate observes the effect where the two sources coincide; the mechanism (source identity) is exactly the axis
the gate holds fixed — the same blind-spot shape as `24PROV-P7`'s own PATH axis, one level in.

**Fix shape (property, not code).** The preflight must select its interpreter from the **single source of
truth the child actually uses — `cmd.Env`** — so it is a faithful proxy whatever `childEnv` is later composed
to contain: read `SCD_PYTHON` out of `cmd.Env` (not `os.Getenv`), and resolve a bare `python3` against
`cmd.Env`'s `PATH` explicitly (an explicit `LookPath` over `cmd.Env`'s PATH, or resolve to an absolute path
and set `probe.Path`), instead of letting `exec.Command` resolve against ambient. Then preflight ≡ spawn by
construction. Secondarily, correct the `:138-139` comment (it states the property the code lacks — this
project's recognised `24SRES-P2`/`24RET-P1`/`24BUNDLE-P2` "comment asserts what the code does not have" class).

**Gate arm (gateable half — the differential G-POT cannot express).** Boot the daemon so its **ambient**
interpreter-config differs from `cmd.Env`'s: strip a working `python3`/`SCD_PYTHON` from the daemon's ambient
env while ensuring `childEnv` (i.e. `cmd.Env`) carries one — e.g. a test-only injection point in the
`childEnv` construction, or a unit test on an extracted resolver. Assert the preflight does **not** false-
refuse (it honours the env the child will run under). Control: ambient and `cmd.Env` agree ⇒ unchanged.
Certifying mutant: revert the preflight to read `os.Getenv`/ambient ⇒ the differential arm reds while the
control stays green.

---

## CLEARED / CONSIDERED

- **C1 — preflight mutant soundness (RUN).** Removed the whole preflight block (`:145-156`) in the copy and
  ran the finding arm: `TestGPOTa` FAILS at HEAD-minus-preflight with **422, staging chunks=0**, body
  `"…line 32: exec: python3: not found"` — the raw shell error, no `SCD_PYTHON`. Green-before (preflight
  present → 500 naming `SCD_PYTHON`). The fix genuinely produces the observed legibility effect; the gate has
  teeth.
- **C2 — false-refuse from `-c pass` itself (RUN, CLEARED).** `pass` is a strict subset of any working python
  invocation, so the probe cannot fail where the real `-m ingestion.ingest` would succeed **on the same env**.
  Confirmed by the live control `TestGPOTb`: with python on PATH the preflight passes and the box ingests
  through the resident embedder (`ok 1.50s`). No over-refusal introduced by the probe form.
- **C3 — spill on the preflight refusal path (CLEARED).** The 500 body carries only `python` (the interpreter
  name from config) + `perr.Error()` (a `LookPath` "executable file not found" or an `exit status N`) — not
  mission-derived. The preflight refuses AFTER the prior-plaintext shred (`:76`, `ShredCorpusFile(tmpPath)`)
  and BEFORE any new writer is spawned, and the extracted-ingestor temp dir is cleaned by
  `defer cleanupIngestor()` (`:97`). No plaintext leftover, no 24SPILL-class leak.
- **C4 — relative `SCD_PYTHON` CWD divergence (NOTED, not filed).** A slash-bearing *relative* `SCD_PYTHON`
  (e.g. `venv/bin/python`) is resolved by the preflight against the daemon's CWD but by the child against the
  extracted-ingestor root (`ingest.sh:31` `cd "${root}"` before `exec`). Real divergence, but contrived: the
  remedy is documented as "the path of your box's python3" (absolute), a relative value was already broken
  pre-fix, and it fails closed. Reach too thin to file separately; folded into P8's "same source of truth"
  fix, which resolves it too (both would key off `cmd.Env` and the same working directory contract).
- **C5 — no-CLT `/usr/bin/python3` stub (UNREACHABLE-BY-PROVER).** The comment's claim that `-c pass` (RUN,
  not `LookPath`) catches a stub that resolves-but-cannot-execute is sound in principle, but this box has CLT
  installed, so the stub's non-zero-non-interactive exit cannot be reproduced here. Last-genuine-proof of that
  specific path: none on this box.

---

## TRIPWIRES — ALL FIVE GREEN BY RUN THIS PASS (2 LIVE)

- **T1 seal fails closed** — `just tripwire` deterministic subset GREEN incl. ephemeral codesigned twins
  `TestG_L23[abcd]_` **4/4** (signed `Apple Development: … (DUQ6HW6GK5)`), persistent custody/wrap/loader
  subset, zeroize-plaintext 6/6.
- **T2 sandbox denies network** — LIVE BY ENFORCEMENT: `TestG12a_NetworkDeniedByEnforcement` `ok 0.287s`.
- **T3 provenance never launders** — WIRE green (`TestG12g` in the deterministic subset) + **TIER LIVE**
  `TestG13e` `ok 2.247s`. The grounding-ORIGIN half stays the known-open `24GROUND-P4/P9/P10` arc, not a
  silent regress.
- **T4 record append-only** — GREEN via `just tripwire` (surface `TestG22a` + EFFECT `TestG22g` +
  tamper-evident DDL `TestG_L22h_` 5/5 + reopen-carry `TestGReopenG`).
- **T5 no unauthenticated file read on loopback** — `TestGStoreI_TraversalTagFailsClosed` GREEN (1/1).

Regression check (builder's "no regression" claim, RUN): `G-POI` livegate `ok 3.375s`; `provision-reopen`
`ok 0.222s`; `provision` wiring LIVE `TestGProvA ok 1.891s`; both `G-POT` arms `ok 3.997s`. No regression.

---

## §4b — INTENT PASS

`docs/00` re-read FROM FILE (§1 `:10-21`, §5 `:92`, §6 change-log `:107-108` on provision auth/dark).
**Self-check first:** my working summary of the intent matched the file — no prover drift this pass.

The P2 preflight SERVES intent: it converts a bare `exec: python3: not found` 127→422 into a 500 that names an
actionable knob, a legibility improvement toward `docs/00 §5` (the terminal-less operator). It is a faithful
execution of the prescribed 24PROV-P7 P2 fix shape, not accretion. **No drift candidate, no OPERATOR row.**

One intent tension is worth naming but is **already open, not new**: the "named remedy" (`set SCD_PYTHON … and
re-provision`) is not itself performable by a terminal-less operator — setting a launchd-domain env var needs
a terminal or the packaging pin. That is exactly the unbuilt **P1** half, which the builder disclosed (REPORT
HOLES) and which remains tracked in the same `24PROV-P7` OPEN row. So the actual field remedy is not lost;
P2 is the honest stopgap. Not re-raised.

---

## PROBE CLASSES RUN THIS PASS (7)

1. preflight mutant soundness + right-reason bite (RUN) · 2. interpreter-resolution **source-of-truth
differential** — ambient `os.Getenv`/`LookPath` vs `cmd.Env` (NEW → the finding, MEASURED with a standalone Go
probe) · 3. false-refuse regression floor (`-c pass` ⊂ working invocation; live control ingests) · 4. refusal-
path spill (CLEARED) · 5. relative-`SCD_PYTHON` CWD divergence (NOTED) · 6. tripwire re-execution (5/5, 2 LIVE
+ codesigned T1) · 7. intent justification-chain to `docs/00`.

**BLIND-SPOT NOTE.** A single build-green delta delivering a prescribed P2 fix yielding only a LOW one level
in is the honest shape — the P2 mechanism is small and fails closed, so the falsifiable surface is the
*soundness of the preflight as a proxy for the spawn*. The distinctive value here was **not reading the
comment at face value**: it asserts the preflight resolves against `cmd.Env`, and a standalone RUN showed Go's
`exec.Command` resolves the bare name against the ambient PATH instead — a coincidence-only equivalence today
that the finding's own P1 half is positioned to break, and one the config-differential gate is structurally
unable to see because it holds ambient == `cmd.Env`.
