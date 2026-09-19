# superConductor — Repository, toolchain, topology

**Status: IMMUTABLE.** The operational specifics CC needs before the first commit. Changes land in §8.

*Everything here was found by reading `00`–`04` as a builder with no context and asking "can I start?"
The answer was no, nine times.*

---

## 1. Module path — get this wrong and the architecture lint silently dies

```sh
go mod init superconductor
```

Imports are `superconductor/core/...`, `superconductor/services/...`, `superconductor/app/...`.

> **The `.golangci.yml` depguard layer rules match this exact prefix. A different module name silently
> disables architectural linting** — the layer boundaries stop being enforced and nothing goes red. Not a
> style preference; a load-bearing string.

## 2. Layout

**A monorepo. The models are never in it.** `.gitignore` keeps models and secrets out.
Single maintainer, contributions not accepted — **no `CONTRIBUTING`, no PR templates, no community
scaffolding.** The repo is readable for audit value.

```
superconductor/
├── docs/                     00-05 — the whole specification (this directory)
├── gates/                    THE EXAM. Reviewer-authored. The build loop cannot write it.
├── justfile                  one entrypoint: just run | gates | mutants | test | lint | eval | build
├── .pre-commit-config.yaml   deterministic wall: fmt, vet, lint, types, secret-scan
├── .golangci.yml             lint + depguard LAYER rules (see §1)
├── pyproject.toml            ruff + mypy for the Python zones
├── LICENSE                   PolyForm Noncommercial + government use grant
├── THIRD-PARTY-LICENSES.md   bundled components — NOT models
│
├── core/                     L0 — compiled, PYTHON-FREE                        [ships]
│   ├── capability/             the registry + status ledger  (D0)
│   ├── supervisor/             recovery watchdog + canary
│   └── repair-broker/          allow-listed remediation
├── services/                 L1–L3 — Go                                        [ships]
│   ├── router/                 origin-aware capability router
│   ├── inference/              Ollama host (MLX engine + GGUF)
│   ├── knowledge/              corpus + record + retrieval
│   └── agent/                  thin loop, tools, ANSWER/REPORT
├── api/                      the contracts everything shares
│   ├── envelope/               the record entry type (01-ARCHITECTURE §7)
│   └── prompts/                VERSIONED PROMPT ARTIFACTS — never string literals
├── ingestion/                Python (uv) — provisioning-time ONLY              [ships]
├── app/                      L5 — SwiftUI                                      [ships]
└── eval/                     golden sets + harness
```

**Python lives in exactly two places: `ingestion/` (provisioning-time, online, outside the self-heal path) and
inside the sandbox (where it is the point).** Anywhere else is a defect. **The core is Python-free** and the
self-heal reasoning depends on it (`01-ARCHITECTURE.md` §5.3).

## 3. Toolchain

| | |
|---|---|
| Go | **1.26.4** |
| Python | 3.11 via **uv**. **No network pip, ever** — vendored wheelhouse for offline rebuild. |
| Swift | the Xcode toolchain; SwiftUI, macOS 13+ |
| Ollama | the serving host — **compiled Go, so the core stays Python-free** |
| just | the only entrypoint |

## 3.1 Field box-setup prerequisites

These steps are required on any box before first provision. They are one-time.

**PDF ingestion support (24INGEST-P6):**
```bash
sh scripts/build-docling-payload.sh <payload_root>
sh scripts/provision-docling.sh <payload_root> <loadout.json> > <new-loadout.json>
```
No pypdf fallback (docs/00 §6). Text (`.txt`, `.md`) needs neither step.

**Embed model always-resident (docs/02 L2.5):**
The embed model (`nomic-embed-text`) must be loaded when ingest runs. Ollama evicts models
after 5 minutes by default. Pin it permanently via the per-model keep_alive call:
```bash
curl -s http://127.0.0.1:11434/api/generate \
  -d '{"model":"nomic-embed-text","keep_alive":-1,"stream":false,"prompt":""}' > /dev/null
```
For persistence across Ollama restarts, set `OLLAMA_KEEP_ALIVE=-1` in the Ollama launch
environment (the variable name; bare `KEEP_ALIVE` is not read by Ollama).

**SE migration (existing unsealed store):**
If the box has an existing unsealed `store.db` from a pre-SE run, move it aside before
the first SE-custody boot — the sealed path refuses `store-present-blob-absent` as
`errMissionLost` to prevent silent DEK rotation over a provisioned mission:
```bash
mv "$HOME/Library/Application Support/superConductor/run/store.db" \
   "$HOME/Library/Application Support/superConductor/run/store.db.unsealed-preSE"
```

## 4. Process topology — what `just run` actually starts

Four long-lived processes under the supervisor:

| Process | Layer | Listens on |
|---|---|---|
| `supervisor` | L0 | — (launchd `KeepAlive`; health-checks the rest) |
| `router` | L1 | `unix:.run/router.sock` — one OpenAI-compatible internal endpoint |
| `knowledge` | L2 | `unix:.run/knowledge.sock` |
| `agent` | L3 | `unix:.run/agent.sock` **+ `127.0.0.1:<port>` for the app and `/v1/status`** |

**Unix sockets, not TCP, for everything internal.** They are filesystem-permissioned, cannot be reached off the
box, and cannot collide with a developer's other instance. **Only the agent binds a TCP port** — the app needs
it — and it binds **loopback only, never `0.0.0.0`.**

**`just run` writes:** `.run/address` (the base URL, one line) and `.run/pids` (one per line).
**`just run-stop`** stops them and removes `.run/`. `.run/` is gitignored.

> These are **contract, not implementation detail** — G0.1 must observe *"it started and answered"* and *"stop
> left nothing behind"*. A hardcoded port would collide; asking the implementation "are you up?" would be
> trusting the thing under test.

## 5. Licence and distribution — decided, and they constrain the build

- **`LICENSE`: PolyForm Noncommercial + a government use grant. Source-available, NOT open source.**
- **AGPL is incompatible and must be build-gated.** A pre-commit check fails the build on any AGPL-licensed
  dependency or artifact.
- **Deployment is a controlled appliance.** No paid Apple account, **no notarization**, ad-hoc signing.
  Installed by our own updater — no quarantine attribute, so no App Translocation surprises.
- **Models are never committed.** Content-addressed store, provisioned separately, hash-verified at load
  (`01-ARCHITECTURE.md` §2.3).

> **[MEASURED] The Secure Enclave needs a real code-signing identity — pure ad-hoc signing will not do it.**
> A **paid Apple Developer Program account** is required for Developer ID signing and notarization.
> **Team ID: `2Y3P7V649D`.** (The `DUQ6HW6GK5` that appeared in the earlier Development certificate CN is
> a *certificate identifier*, not a team id — it cost an afternoon to establish that.) **This blocks L2.3**
> and was the `24SIGN-P1` silent-brick source (Development profile expires in 7 days/1 year;
> Developer ID Application profile expires ~2040). Notarized and stapled for field distribution.

## 6. What ships and what doesn't

**Ships:** `core/` · `services/` · `api/` · `ingestion/` · `app/`.
**Never ships:** `docs/` · `gates/` · `eval/` · models · secrets · dev Python.

A **build-vs-ship hygiene gate** verifies the artifact against that list — no models, no secrets, no dev
Python, no global dependencies.

## 7. `gates/` is not documentation and must exist before CC starts

> **If `superConductor/` contains only `docs/`, the method does not work.** `03-METHOD.md` requires the gate to
> be committed **before** the implementation, by someone who has not seen it. A tree with no `gates/` means the
> builder's first act is to write its own exam — which is exactly how `gate/` (singular) happened.

**The tree at CC's start = `docs/` + `gates/` + `justfile` skeleton.** Nothing else.

`gates/` at that point holds: `README.md` (the protocol), `antipattern/` (the fifteen checks), and `D0/`
(contract + executable gates + fixtures) — the D0 gates already exist and are carried over. **They are the one
thing besides `docs/` that survives v1**, and they are reviewer-authored, so they are not "code carry-over" in
the sense that matters.

## 8. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-17 | Created. | A cold-start audit of `00`–`04` found nine holes. A builder cannot make a first commit without a module path, a layout, a toolchain and a topology, and none of the four were written down. |
| 2026-09-19 | **§2's Python zoning governs the product tree; `ops/<name>-evidence/` archives and `eval/` are outside it.** Delegated ruling D-3 (`ops/conductor/DECISIONS-LOG.md`), NOT operator-reviewed; reopens at operator word. | `TestA05_PythonZoning` walked the whole tree and reddened on 17 archived probe scripts under `ops/24RETR-P19/P20/P21-evidence/` (12 committed, frozen and read-only to every conductor role). §2's rule protects the shipped tree and the self-heal path (`01-ARCHITECTURE.md` §5.3; §6 "dev Python never ships"); no product or build path reads `ops/`, measured. The gate had also skipped `eval/` without the doc saying so — recorded here so the gate is not ahead of the document. The exemption is exact-segment (`ops/*-evidence/` only) and gated both ways: Python under `cmd/ services/ api/ core/ app/` or under `ops/` outside an `-evidence` dir still fails, and a gate asserts the product tree names no `ops/` path. |
