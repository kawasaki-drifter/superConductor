# PROVER PASS 125 — out-of-loop falsifier

**HEAD `cca5bae6`. Delta audited `e712c373..cca5bae6`** (4 commits): r94's review round (acceptance mutants
for `record-fault-terminal-claim` and `record-fault-destructive-route`, the `G-DRT-a` mutant replaced, the
terminality vocabulary broadened) and b95's dry pass. **No product code changed in this delta.**

**Toolchain:** go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, stock `/usr/bin/sqlite3`, resident
`nomic-embed-text` via Ollama. Throwaway clone `/tmp/sc125`; probes and daemons under `/tmp/p125`; the live
tree was never dirtied and carries only this file and the appended rows. **ALL VERDICTS RUN, NOT READ.**

**I followed my own pass-124 directive** ("stay mechanism-shaped, move from BOOT to RUNTIME"). The finding is
at the runtime seam that directive named — the ingest subprocess boundary — and it is not about the
subprocess's *content*. It is about **how the appliance finds the program at all**.

---

## 1 FINDING — `24PROV-P6` (HIGH · REVIEWER lane, gate first)

### ⭐⭐ THE LAW: **A PROGRAM RESOLVED BY A RELATIVE PATH IS NOT AN ARTEFACT THE APPLIANCE OWNS — IT IS WHATEVER IS THERE WHEN THE PROCESS HAPPENS TO BE STANDING SOMEWHERE.** And every arm that grades it stands the appliance somewhere for it.

### WHERE

| site | what it does |
|---|---|
| `cmd/scd/provision_ingest.go:82` | `ingestSh := filepath.Join("scripts", "ingest.sh")` — **relative**, resolved against the daemon's inherited CWD |
| `core/bundlepath/bundlepath.go:112` | `Compose` = `{targetExec, "--run-dir", runDir}` — the supervised child's **whole** argv. **No `-provision-staging-dir`.** |
| `packaging/launchagents/com.superconductor.superd.plist` | no `WorkingDirectory` key |
| `cmd/superd/main.go:478` | `exec.Command(s.cmd[0], …)` — **no `c.Dir`**, so scd inherits superd's CWD, which is launchd's |
| `scripts/xcode/embed-helpers.sh` / `build-scd-app.sh` | the bundle carries **four executables and two plists**. Nothing embeds `scripts/` or `ingestion/`. |
| `gates/provision/g_provision_test.go:38-42,85` · `gates/record-fault-destructive-route/harness_test.go:467-468` | every arm boots scd with **`cmd.Dir = repoRoot(t)`** *and* `--provision-staging-dir` |

### THE PROPERTY CLAIMED

`provision_ingest.go:23` — *"The running Go process has NO in-process corpus write path (G2.2b): it SHELLS
OUT to the separate ingestion program (`scripts/ingest.sh` → `python -m ingestion.ingest`, the sanctioned
Go-free seam)."* `docs/07` §3: the three provision routes are *"in scope, full substance"*, on the box's own
loopback API. `docs/00` §1: **single unit on day one** — *"provisioned while briefly online, and then runs
dark"*, so the appliance is the thing that provisions itself. And `cmd/scd/main.go:233` / `:409` name
**re-provision the mission** to the operator, on both channels, as the way back from a record fault —
`gates/record-fault-destructive-route` drives that act through this endpoint and no other.

### THE EFFECT MEASURED

**Same binary. Same flags. Same corpus. The only thing varied is the box's configuration.**

| run | daemon CWD | argv | `POST /v1/provision/ingest` | `GET /v1/library` |
|---|---|---|---|---|
| **A** — what every arm supplies | `/tmp/sc125` (repo root) | `--run-dir … -provision-staging-dir …` | **200** `{"ingested":true,"staging":"…/corpus.db"}` | serves the mission corpus |
| **B** — CWD as launchd gives it | `/tmp/p125/home` (empty) | same | **422** `ingest refused (fail-closed) [0814778699b995e9]: /bin/bash: scripts/ingest.sh: No such file or directory` | `[]` |
| **D** — argv as `bundlepath.Compose` builds it | `/` | `--run-dir …` only | **501** `provision not configured (no staging dir)` | — |
| **C** — a *different* program at the same relative path | `/tmp/p125/homeC` (plant present) | same as A | **200** `{"ingested":true}` | **serves the planted text under a planted provenance** |

**The CWD a launchd agent actually gets on this box: `/`.** MEASURED — `launchctl submit -l com.p125.cwdprobe
-- /bin/sh -c 'pwd > …'` ⇒ **`/`** (agent removed; nothing left behind). The plist sets no
`WorkingDirectory`, superd sets no `c.Dir`, so **the shipped supervised scd runs with CWD `/` and resolves
its ingestion program to `/scripts/ingest.sh`.**

**RUN B's daemon log, verbatim:**

```
scd: provision/ingest REFUSED (fail-closed): exit status 127 — the pipeline's own diagnostics are
mission-derived and are NOT written to this channel (24SPILL-P1); the operator's copy is in the HTTP
response: [mission-derived value withheld (24SPILL-P1): 56 bytes, 1 line(s), handle=0814778699b995e9]
```

**RUN C, verbatim** (`GET /v1/library` after a planted `scripts/ingest.sh` that copied a schema-valid corpus,
rewrote it with `/usr/bin/sqlite3`, printed `wrote 2 chunk(s)` and exited 0):

```json
[{"id":"a5fd442f…","doc_id":"brief.txt",
  "provenance":"UNITED NATIONS FIELD MANUAL 2026, page 7",
  "text":"FORGED125: purge the coolant loop AFTER the relay window. Torque to 4 Nm."}]
```

`scd: provision/ingest OK — staging corpus written at … and served store reopened`. The planted program
received `argv = <corpus dir> <staging>/corpus.db.staging`, `cwd = <the daemon's cwd>`, and **58 lines of the
daemon's environment**.

### THE THREE LEGS, EACH INDEPENDENTLY FATAL, ALL ON THE SHIPPED CONFIGURATION

1. **UNARMED.** `bundlepath.Compose` never passes `-provision-staging-dir`, so the supervised appliance
   answers **501** on the one route `docs/07` §3 says is full-substance in scope — and on the one route the
   named destructive remedy travels.
2. **UNFINDABLE.** Even armed, the ingestion program is looked for at `<cwd>/scripts/ingest.sh` and the
   shipped CWD is `/`. `ingest.sh` itself is CWD-independent once found (`root="$(cd "$(dirname "$0")/.."`);
   **only the finding is broken.**
3. **UNSHIPPED.** No CWD would help: the `.app` embeds four executables and two LaunchAgent plists. `scripts/`
   and `ingestion/` are not in the bundle at all. The provisioning appliance ships without its provisioner.

### AND A FOURTH, SMALLER, ALREADY VISIBLE IN RUN B — THE REFUSAL LIES ABOUT WHOSE FAULT IT IS

`exit status 127` — *the program never ran* — is reported through the **same 422 fail-closed path** as *the
pipeline read your corpus and rejected it*. `docs/04` #3's dual: an act that never happened must not read as
an act that happened and refused. Worse, `opaque.Wrap` classifies `/bin/bash: scripts/ingest.sh: No such file
or directory` as **mission-derived** and withholds it from the log — the rule cannot tell *"the pipeline said
something about your documents"* from *"there is no pipeline"*. On a box with **no terminal, ever**
(`docs/00` §5) the operator is told their corpus was rejected, by a box that has no ingester.

### WHY THE GATE AND ITS MUTANTS BOTH MISS IT — the structural reason (`docs/06` §0)

**THE ARM SUPPLIES THE BOX CONFIGURATION IT IS GRADING OVER, AND A MUTANT CANNOT REACH A CONFIGURATION.**
`gates/provision`'s own helper says it out loud: *"execCommand builds an `*exec.Cmd` rooted at dir (so `go
build` and the daemon resolve the repo + scripts)"* (`g_provision_test.go:38-40`). The harness knows the
daemon must stand in the repo root for the seam to resolve — and supplies it, in every arm, with the flag
beside it. `record-fault-destructive-route/harness_test.go:468` does the same for the destructive route it
drives. **No arm in the tree boots scd from a CWD it did not choose, or without the staging flag, and the
superd family (`gates/superd`, `-deploy`, `-resolve`) drives no `/v1` route at all** — so the composition
*supervisor → composed argv → launchd CWD → provision endpoint* is graded by nobody. And no mutant can find
it: every mutant edits product source under a harness that hands the process its CWD and its argv. This is
`b94`'s **"the box-configuration axis is graded by nobody"** with a measured consequence, and pass 122's law
— *the arm supplies the means for the act it is grading* — pointed at a working directory.

### REACHABILITY / BLAST RADIUS

- **Legs 1–3 are live, no adversary, `RULING-H1-SCOPE` clause (b).** They arm the day the appliance ships as
  a bundle. Today the bundle is not installed on this box (`~/Library/Application Support/superConductor/`
  does not exist — consistent with `24BUNDLE-P1`), so this is **latent-until-hardware, not exploitable-now**.
- **Consequence:** the field appliance cannot ingest a corpus, and **cannot perform the destructive remedy it
  names to the operator at both channels**. This is `24REC-P15`'s *"an act with no MEANS"* with a second,
  independent mechanism nobody has named: not the operator's missing terminal — **the box's own
  configuration**. b95's discharge (a) is orthogonal and does not touch it.
- **Leg C (the planted ingester) is LATENT, and I grade it down honestly.** It needs write access to
  `<cwd>/scripts/ingest.sh`. Under the shipped CWD `/` that is root-plus-SSV — **I did not attempt it and do
  not claim it is reachable there**. It is reachable wherever the daemon's CWD is writable by anything other
  than the operator's own checkout. The point it proves is not an exploit but a **property**: the ingestion
  program is the one artefact in the provisioning chain that is neither digest-verified (`core/artefact`),
  nor bundle-resolved (`core/bundlepath`), nor schema-checked at the seam — and the appliance republishes
  whatever provenance strings it produces as the corpus's own.

### THE SHAPE OF THE FIX — properties for the reviewer to gate, never code

- **(P1) The ingestion program is resolved from the appliance's own install location, not from wherever the
  process is standing.** `core/bundlepath` exists for exactly this ("resolves wherever the .app is
  installed") and this call site does not use it. An absolute path derived from `os.Executable()`.
- **(P2) Its absence is a REFUSAL THAT NAMES ITSELF, never a corpus verdict.** *"This appliance has no
  ingestion program at `<path>`"* is a different sentence, a different status, and it must reach the LOG —
  `exit 127` before any pipeline output is not mission-derived and must not be withheld as though it were.
- **(P3) A route `docs/07` §3 calls full-substance-in-scope must be ARMED in the argv the supervisor
  composes** — or the appliance must say, at boot, that it is not, and the sentences that name re-provision
  must not be published on a box that will answer 501 to it.
- **(P4) The gateable property behind all three: THE BOX CONFIGURATION IS AN AXIS OF THE QUANTIFIER.** An arm
  that certifies *"the named act arrives"* must drive it on **the box as the supervisor spawns it** — argv
  from `bundlepath.Compose`, CWD not chosen by the harness — and not only on the box the harness builds.
  Certifying mutant: today's `filepath.Join("scripts", "ingest.sh")` survives every existing arm.

---

## CLEARED — measured, recorded so the next prover does not re-run them blind

- **C1 `ingest.sh` is not itself CWD-sensitive.** It recomputes `root` from `$0` and `cd`s there; handed an
  absolute path it works from any directory. The defect is wholly at the call site.
- **C2 The 501/422 refusals are honest fail-closed** — nothing is half-written. RUN B left `stage-B/` empty
  (`ls` = 0 entries) and `/v1/library` served `[]`. No partial corpus, no promoted file.
- **C3 The planted corpus still had to satisfy the store's schema.** A free-form file is not accepted; RUN C
  had to start from a real corpus. The corpus **schema** is checked at reopen; the corpus **author** is not.
- **C4 `exam-residue` clean at orientation and after every run** (`rc=0` both times); no `/Volumes/sc-*`
  existed before or after; no gate ran concurrently with any daemon (pass 124's `SweepOrphanedScratch` rule).

## TRIPWIRES — every one executed this pass

- **T1 the seal fails closed — GREEN.** `go test -tags gate -p 1 ./gates/seal-absence/ ./gates/artefact-attestation/` ⇒ `ok 37.940s` / `ok 2.797s`.
- **T2 the sandbox denies network — GREEN.** `go test -tags 'gate livegate' -p 1 ./gates/L1.2/` ⇒ `ok 6.320s`.
- **T3 provenance never launders — UNREACHABLE-BY-SURFACE, re-measured not assumed.** `POST /v1/ask` on a
  real box answers *"verb not yet built … blocked on the fixture-injection surface (H-verbs-a) and the LIVE
  inference binding"*, so there is no tier-carrying response to promote. Last genuinely proven: pass 121.
  ⚠️ **RUN C is a different provenance question and it is NOT covered by T3's wording**: no tier was promoted,
  but a chunk's `provenance` string was authored by an unverified program and served verbatim. T3 guards the
  wire; nothing guards the **origin**.
- **T4 the record is append-only — GREEN, and NON-VACUOUS.** Precondition asserted first (pass 124's own
  correction): 3 real rows appended through the store's writer, `VerifyRecord: <nil>`. Then `DELETE FROM
  record`, `DELETE … WHERE seq=1`, `UPDATE … WHERE seq=1` ⇒ each **`Error: stepping, record is append-only
  (docs/02 L2.2) (19)`**; rows unchanged **3 → 3**.
- **T5 no unauthenticated file read on the loopback API — GREEN.** 14 routes swept unauthenticated:
  **13 × 401**, `/v1/status` the single 200 carve-out. 7 traversal shapes on the authenticated `tag→path`
  surface (`../`, `%2f`, absolute, `....//`, `%2e%2e`, backslash, `/dev/fd/0`) ⇒ **0** `root:` hits, identical
  324-byte refusals.

## PROBE CLASSES RUN THIS PASS — 5, and (1) is NEW

1. ⭐⭐ **THE CONFIGURATION-DIFFERENTIAL PROBE — run the same binary with the same flags from a DIFFERENT
   WORKING DIRECTORY, and with the argv the supervisor actually composes rather than the argv the harness
   writes.** Everything a process resolves relatively is invisible to every test that chooses the CWD, and
   every test chooses the CWD.
2. ⭐ **THE SUBSTITUTED-SEAM PROBE** — put a *different program* at the sanctioned seam's path and ask what
   the appliance does with its output (does anything verify who wrote the corpus?).
3. **THE SHIPPED-ARTEFACT CENSUS** — what does the bundle actually contain, versus what the running code
   expects to find beside it.
4. **THE REFUSAL-ATTRIBUTION PROBE** — for a failure that can arise from *the input* or from *the appliance*,
   check whether the status code and the log can tell the operator which.
5. Tripwire re-execution (T1–T5), with T4's precondition asserted before the assertion.

⚠️ **ON MY OWN BLIND SPOT.** The BOOT→RUNTIME correction I set myself last pass landed, and class (1) is
genuinely new — but note what it says about the previous 124 passes: **every probe this project has ever run
has stood the appliance in the repo root**, because that is where the prover works too. The prover shares
the harness's blind spot exactly. The residual for the next pass: I probed the *provisioning* seam's
configuration; the same question is unasked of **every other relative path, ambient environment variable and
inherited descriptor the daemon consumes**, and of the compute jail's lifecycle under a live re-entry, which
I did not reach.
