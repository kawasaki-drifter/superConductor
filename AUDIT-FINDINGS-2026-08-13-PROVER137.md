# PROVER pass 137 — audit of `24PROV-P6` / `G-POI` (the appliance owns its ingestor)

*Out-of-loop falsifier. Tree copied to `/tmp/prov-audit` at HEAD `854d4200`; all probes run there; the live
tree carries only this file + the appended `OPEN-FINDINGS` row.*

Audited the builder's `24PROV-P6` fix (`5b1f5a4e`, gated by r106 as `gates/provision-owns-its-ingestor`
`G-POI`). The fix is **sound for the leg it covers** and I confirmed it by run; it left the arc's own
property (*the appliance owns its ingestor*) **partially delivered**, which is the one new finding.

---

## §1 The accepted fix — VERIFIED sound (what I could NOT break)

The finding I raised at pass 125 was that provision resolved `scripts/ingest.sh` by a **relative** path
against the daemon's inherited CWD (`/` under launchd). The fix embeds the seam into the binary
(`//go:embed scripts/ingest.sh` + `//go:embed ingestion/*.py` in the new root `package superconductor`) and
extracts it per-ingest into a private `os.MkdirTemp` dir, then runs `scripts/ingest.sh` from **there**.

Verified by execution, not read:

- **CWD-independence is real, end to end, on this box.** `G-POI` (both arms) runs **ok 4.702s**. `G-POI-a`
  builds `scd` into `t.TempDir()`, stands the daemon in a *neutral* CWD (nothing `scripts/` beside it, not
  under the repo), POSTs a valid corpus, and it **ingested chunks through the real resident embedder**
  (livegate) — the extracted ingestor genuinely ran python, hit Ollama, wrote `corpus_chunk` rows, from a
  neutral CWD. The exact field-box condition my pass-125 finding named is now green.
- **The owed certifying mutant bites — MEASURED, green-before.** Reverting the resolution to
  `filepath.Join("scripts","ingest.sh")` → `TestGPOIa` **FAIL** (`POST /v1/provision/ingest → 422, staging
  chunks=0`), `TestGPOIb` stays GREEN. Restored, rebuilds clean. The resolution point is the finding's exact
  axis, and the gate reds on it.
- **The `*.py` embed is COMPLETE — no data-file dependency.** The builder claims the ingestion package
  "reads no data files of its own". Verified by grep over `ingestion/*.py`: every import is stdlib or
  intra-package (`from . import corpus, embed, screen`, `from .withhold import withheld`); the only `open()`
  calls are the operator's corpus doc (`ingest.py:137`) and a urllib opener to the local embedder
  (`embed.py:194`). No `__file__`, no `schema.sql`/wordlist/config read relative to the package. So the
  seam-one-over probe I ran first (does a module need a non-`.py` file absent from the `/tmp` extract?) is
  **CLEARED**: the extract is self-sufficient.
- **`ingest.sh` is genuinely CWD-independent once extracted.** It computes `root="$(cd "$(dirname
  "$0")/.." && pwd)"` and `cd`s there before `python -m ingestion.ingest`. Because `ingestSh` is an
  **absolute** path under `os.MkdirTemp`, `dirname($0)` is absolute, so this holds regardless of the
  inherited CWD. The `exec.Command` sets no `cmd.Dir`, but that no longer matters for the script — the
  script cds to its own root.

I concur with the builder's **HOLE 1** (mechanism divergence): the CONTRACT named
`core/bundlepath`/`os.Executable()`, but the gate's hermetic build (binary in a temp dir, nothing beside it,
neutral CWD) forbids *every* filesystem-relative resolution including `os.Executable()`-dir-relative, so
embedding is the only mechanism that greens the authored gate. That is the gate constraining mechanism more
than the prose, not a defect — a CONTRACT change-log note for the reviewer, not a prover finding.

---

## §2 THE FINDING — `24PROV-P7` (MED): the appliance owns its script and its package, **not its interpreter**

**The law of the whole `24PROV-P6` arc, one seam over.** Pass 125's law: *a program resolved by an
environment-dependent lookup is not an artefact the appliance owns — it is whatever is there when the process
happens to be standing somewhere.* The fix moved the **script** and the **python package** inside the
appliance. But `scripts/ingest.sh:27` still resolves the **interpreter** by

```
python="${SCD_PYTHON:-python3}"
```

`python3` is resolved against the process's **PATH** — the launchd domain's PATH, which is the *same class*
of ambient, unpinned environment the CWD was. And the appliance's own committed config pins neither:

| where | what it pins |
|---|---|
| `packaging/launchagents/com.superconductor.superd.plist` `EnvironmentVariables` | only `SUPERD_TICK`, `SUPERD_HYST_N`, `SUPERD_HYST_WINDOW` — **no PATH, no SCD_PYTHON** |
| `superConductor/Anchors.swift:43-44` (`launchctl setenv` into the launchd user domain) | only `SUPERD_RUN_DIR`, `SUPERD_TARGET_CMD` — **no PATH, no SCD_PYTHON** |

So on the field box the interpreter is whatever `python3` PATH-resolves to in the launchd domain, and nothing
the appliance ships decides that.

### The effect measured (RUN, `/tmp/prov-audit`)

Extracted the seam to `/tmp/poi2/{scripts,ingestion}`, corpus `/tmp/poi2/corpus/a.txt`:

- **PATH has `/usr/bin` (stock macOS):** `env -i PATH=/usr/bin:/bin … ingest.sh` → `ingestion: wrote 1
  chunk(s)`, **exit 0**. (`/usr/bin/python3` exists here — root-owned, present.)
- **coreutils present, `python3` NOT on PATH, `SCD_PYTHON` unset** (a Homebrew-only / no-CLT field box):
  `env -i PATH=/tmp/hasutil … ingest.sh` → `line 32: exec: python3: not found`, **exit 127**.
- **`SCD_PYTHON=/usr/bin/python3` pins it:** same stripped PATH → `wrote 1 chunk(s)`, **exit 0**.

The 127 propagates through `provision_ingest.go`'s `cmd.CombinedOutput()` error path to a **422 fail-closed**,
with `lastLine(pipeline.Reveal())` (`"…exec: python3: not found"`) placed in the HTTP response — so the
failure is **legible in the app UI**, not silent. That is the mitigation, and it is why this is MED not HIGH.

### Reachability / blast radius

- **Trigger:** a field box whose launchd-domain PATH does not contain a *working* `python3` and where
  `SCD_PYTHON` is not injected. Plausible configs: python installed only under Homebrew
  (`/opt/homebrew/bin`, `/usr/local/bin` — not on the launchd default PATH); or a box without Xcode Command
  Line Tools, where `/usr/bin/python3` is the CLT **stub** that exits non-zero in a non-interactive context
  (and `docs/00 §5` — *no terminal, ever* — means the CLT install prompt can never be answered).
- **Blast:** provision fails-closed-legible (422). But the box then **cannot provision itself** (`docs/00
  §1`) and **cannot perform the re-provision remedy** `cmd/scd/main.go` names to an operator with no terminal
  (`docs/00 §5`) — the *exact* operator-trust failure the `24PROV-P6` arc exists to close, reproduced through
  the interpreter instead of the script. The design already anticipates a per-box interpreter (`SCD_PYTHON`
  "overrides the interpreter for a differently-provisioned box", `ingest.sh:14`), but the escape hatch is not
  wired into the daemon that actually runs provision.
- **Graded MED:** conditional trigger (not universal like the CWD leg, which `/`-CWD guaranteed), fails
  closed and legibly, and `SCD_PYTHON` exists as a manual pin. But it is a real, small, in-scope gap in the
  arc's own property, `RULING-H1-SCOPE (b)` (box configuration, no adversary), at a no-terminal surface.

### Why the gate + its mutant miss it

`G-POI` is a **configuration differential that varies only `cmd.Dir` (CWD)** — it holds PATH constant at the
tester's PATH, which has `python3`. No arm varies the **interpreter-resolution axis**. And a source mutant
edits product source; **it cannot reach the launchd domain's PATH** any more than it could reach the CWD
launchd sets (pass 122/125's law) — the composition *launchd domain PATH → `${SCD_PYTHON:-python3}` →
interpreter* is graded by nobody. It is exactly `G-POI`'s own structure, on the PATH axis instead of the CWD
axis.

### Fix shape (properties, not code — for the reviewer, gate-first)

- **(P1)** the appliance resolves its interpreter from its **own config**, not ambient PATH: `Anchors.swift`
  injects `SCD_PYTHON` (pointing at the box's provisioned interpreter) into the launchd user domain, so the
  daemon that runs provision knows where python is. *(packaging/Swift half — like the UNARMED leg, spans
  beyond the Go gate harness.)*
- **(P2)** absent that, provision **preflights** the interpreter and refuses with a message that **names the
  remedy** ("no usable python3 — set SCD_PYTHON") before spawning, rather than surfacing a raw `exec:
  python3: not found` 127. On a no-terminal box the error must name its own fix.
- **Gate arm (the gateable half — mirror `G-POI`):** a configuration differential on the interpreter axis —
  same binary, same corpus, launchd-style minimal PATH with no `python3` and `SCD_PYTHON` unset ⇒ provision
  either resolves via pinned appliance config **or** fails with a remedy-naming message (not a bare 127);
  control PATH (python present) ⇒ ingests. **Certifying mutant:** drop the interpreter-pin/preflight → the
  minimal-PATH arm reds.

**DISTINCT from the three recorded `24PROV-P6` legs:** ≠ UNFINDABLE (script path — fixed by embedding);
≠ UNARMED (`bundlepath.Compose` passes no `-provision-staging-dir` → 501); ≠ UNSHIPPED (the `.app` did not
embed `scripts/`/`ingestion/` — the builder's embed into the binary makes this moot for provision). This is a
**fourth leg**: the interpreter the embedded script must run is still resolved from an unpinned environment.

---

## §3 Tripwires — checked this pass

- **record append-only** (surface + EFFECT) — **GREEN by run** (`just tripwire` deterministic subset).
- **no unauthenticated file read** (`24SEC-1` traversal template) — **GREEN by run** (`TestGStoreI`).
- **provenance never launders** — deterministic grounding tripwires green; the **grounding-launder**
  direction of `docs/00:47` is the known-open `24GROUND-P4/P9/P10` arc (not a silent regression); the
  **tier-launder** direction (`G13e`, MLX-labelled swap) is **LIVE, unreachable-by-prover**.
- **seal fails closed** — deterministic portion green; SE hardware seal **LIVE, unreachable-by-prover**, last
  genuinely proven on M5 2026-07-26.
- **sandbox denies network** — **LIVE, unreachable-by-prover** (`G12a`, real Seatbelt enforcement).

No tripwire regressed. `G-POI` is a new RED-authored→now-GREEN unit; it does not touch a tripwire target.

## §4b Intent pass — re-read `docs/00-PRODUCT.md` from file

**Self-check first:** my working summary of the intent matched the file — no drift in the prover. (Air-gapped
single-unit appliance; provisioned briefly online then runs dark; no terminal ever; fails closed; provenance
never launders.)

**On the unit:** `G-POI` / the embed reaches a `docs/00` invariant **directly** — §1 (*a single unit that
provisions itself while briefly online, then runs dark*) + §5 (*no terminal, ever*): a box that cannot find
its own provisioner, and has no terminal to fix the path, is precisely what §1/§5 forbid. The new
`package superconductor` is minimal scaffolding whose one job is to carry the embed, justified by §1 — not
loop-introduced accretion. **NOT a drift candidate.** The interpreter finding (§2) is *aligned* with intent:
it observes that the arc's own property is only partially delivered, and asks for the remaining leg — it does
not propose new capability.

The python-at-provisioning dependency itself is design-sanctioned (`docs/05 §2` / A05 Go-free seam; `docs/01
§5.3` core is Python-free, ingestion is provisioning-time Python) — not drift.

## Probe classes run this pass

1. **Seam-one-over data-file dependency** — does an extracted `*.py` need a non-`.py` file absent from the
   /tmp extract? CLEARED (grep + the livegate ingest ran).
2. **Gate soundness by run + owed-mutant-bites** — `G-POI` green; revert-to-relative → `G-POI-a` RED
   green-before. CONFIRMED.
3. **Extracted-script CWD-independence** — `dirname($0)/..` from an absolute path; `cd` before `python -m`.
   CLEARED.
4. **Interpreter/PATH resolution differential** (NEW class) — ran `ingest.sh` under three PATH/`SCD_PYTHON`
   configurations; measured 127 fail-closed vs. ingest. → `24PROV-P7`.
5. **Committed-config pinning** — plist `EnvironmentVariables` + `Anchors.swift` `launchctl setenv` read for
   PATH/`SCD_PYTHON`. Neither pins the interpreter. → `24PROV-P7`.
6. **Intent trace to `docs/00`** — G-POI → §1+§5 direct; no drift.

**Latent note (not filed — needs a future code change to trigger):** `//go:embed ingestion/*.py` is a
top-level glob; a future `ingestion/<subpkg>/*.py` would be silently un-embedded, greening every repo-root
driven gate (`gates/remote-host`, `run.sh`) while the field box's extract raises `ImportError`. No subpackage
exists today. Worth a reviewer's eye if the pipeline gains a subpackage.
