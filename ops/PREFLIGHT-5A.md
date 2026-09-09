# STEP 5a — Deployment preflight (read-only pass)

Hardening arc DIRECTIVE, STEP 5a. Every item below is evidence gathered by inspection — no command in
this pass stopped, restarted, reconfigured, deployed to, or wrote to the live mission store. Live `scd`
(pid 47569, mission "default") served throughout, undisturbed. Run 2026-09-09.

## 1. Champion resolution — GAP FOUND

The live `SC_LOADOUT` (`launchctl getenv SC_LOADOUT`) resolves to
`/Users/dave/.superconductor/loadout.json`, mtime **2026-08-30 16:29**. Its `reason-model` entry:

```
"ollama_tag": "olmo3-instruct:7b", "digest": "15efdc4a0ac2f685a122936db09b8fe170f2fd26e5e65d4431732369e428c8fe"
```

This predates the generator swap (2026-09-06) entirely — **not the champion.**

The champion's own loadout entry already exists, separately, uncommitted (`provisioning/loadout.json`
is gitignored, per this repo's CLAUDE.md), mtime **2026-09-06 10:09**:

```
"ollama_tag": "gpt-oss:20b", "digest": "17052f91a42e97930aa6e28a6c6c06a983e6a58dbb00434885a0cf5313e376f7"
```

Independently re-verified, not trusted from the file's own claim: `shasum -a 256` on the real Ollama
manifest (`~/.ollama/models/manifests/registry.ollama.ai/library/gpt-oss/20b`) reproduces this digest
exactly. `gpt-oss:20b` is already pulled locally (13.79GB, confirmed via the Ollama REST API,
`modified_at: 2026-09-05T21:08:46`) — no fresh pull needed at deploy time.

**Gap**: `provisioning/loadout.json` contains ONLY the `reason-model` entry — no `entail`/`rerank`/
`pdf_extraction` blocks. Installing it as-is would drop those sections from the live loadout.
Deployment must MERGE the champion entry into the live loadout's fuller structure. A verified merge
(entail/rerank artifact hashes independently re-checked against the files currently on disk, all four
match exactly) is saved at `ops/loadout-champion-merged.json` as the deployment record — see item 8.

Everything else defining "champion" (`ask-decompose`, v1.1 guard, premise gate, redaction guard incl.
P18, P17 markers, incumbent verifier, RRF-only) is compiled into the `scd` binary, not loadout-governed
— see item 2.

## 2. Binary readiness — CONFIRMED

Built fresh from a git-clean working tree at HEAD `49126994e` (`xcodebuild -configuration Release` →
`** BUILD SUCCEEDED **`):

```
scd:            sha256 855fae03d6fa68409fc6cbc74fe6808829c6a5a057228fc059e8afb69e1c7d5c
superConductor: built 2026-09-09 09:07:55
path: ~/Library/Developer/Xcode/DerivedData/superConductor-.../Build/Products/Release/superConductor.app
```

Verified by **artefact content**, not by "it was merged": `strings` on the built `scd` binary contains
the literal STEP 1 refusal text `scd: REFUSING TO BOOT`; `strings` on the built `superConductor` Swift
binary contains STEP 2's `store lock confirmed free` / `store lock still held` lines. Both present.

## 3. Live-instance inventory (pid 47569) — CONFIRMED; a live instance of the STEP 3 exposure

- Command: `scd --run-dir ".../superConductor/run" --provision-staging-dir ".../run/staging" --se-custody`
- Store: `run/store.db`, **293,220,612 bytes (280M)**, plus `store.db.dek` (113B), `store.db.mission`
  (106B).
- Live working state is on a mounted RAM-backed volume, `/Volumes/sc-default-04454a75` (1.1GB,
  confirmed via `diskutil list` / `mount`) — separate from the durable ciphertext at `run/store.db`.
- `run/store.db` mtime **2026-09-02 21:54** — unchanged since this process's own boot. `target.log`'s
  last logged activity: **2026-09-03 08:49** (no served requests in ~6 days). Concrete instance of
  STEP 3's exposure: anything served since 2026-09-02 21:54 that isn't already reflected in this
  ciphertext exists only on the RAM volume.
- Generator config: **not derivable from existing logs** (funnel-trace/verifier-trace lines never
  record the model tag; no new query run, per scope). Derived instead from configuration: the
  installed binary and the live loadout.json both predate this process's boot with no changes since —
  by construction this instance is running **`olmo3-instruct:7b`**, not the champion.
- Installed-binary provenance: `/Applications/superConductor.app`'s `scd` and `superConductor`
  binaries both built **2026-09-02 21:55:18** (matches boot time), contain **zero** occurrences of
  `REFUSING TO BOOT`. Closest commit by timestamp: **`8202ba97f`** (2026-09-02 21:02:35, *"execute the
  2026-09-02 plan amendment"*). **53 commits / ~6.5 days separate the live box from HEAD** — the
  generator swap, decomposition, Phase 3, P16–P18, and the entire hardening arc are all unshipped here.

## 4. Stop procedure — CURRENT, no update needed

Re-read `CLAUDE.md`'s `bootout` + `pgrep -f 'scd\.app/Contents/MacOS/scd'` wait-loop against both the
current code and the actual running process's real command line (item 3) — the pgrep pattern matches
the live path verbatim. STEP 2's register() fix changes behaviour only on the *relaunch* side (after a
new app starts) and only adds a wait if the store lock is still held, which it won't be if the
documented pgrep-wait was followed. It is a safety net for a shortened/skipped wait, not a change to
the required stop sequence. No line changes needed to the stop procedure itself.

## 5. Rollback assets — identified; one real gap in the documented recipe

To fully restore: `run/store.db` (280M) + `run/store.db.dek` (113B) + `run/store.db.mission` (106B) —
copy, ≈280M. Current binary for rollback: `/Applications/superConductor.app` (27M).

**Gap**: the documented redeploy recipe (`CLAUDE.md`) goes straight to `rm -rf
/Applications/superConductor.app` — it does not preserve a copy of the outgoing binary first. As
written, there is no rollback binary once that step runs. The runsheet (item 8) inserts an explicit
backup step before it.

**SE-custody caveat** (full answer, item 9): a file-level backup of `store.db`/`.dek`/`.mission` alone
may not be sufficient to unseal under every possible circumstance — see item 9 for the precise scoping
that makes it sufficient in THIS deployment's actual plan (same mission id, same signing identity).

## 6. Re-ingest inputs — CONFIRMED, all readable

Source: `/Users/dave/code/ai-root/corpus`. The corpus's own build manifest
(`_manifest/build-report.md`, built 2026-08-25) is authoritative: **69 documents, 261 MB**, across 6
categories (doctrine 15/93MB, policy 5/46MB, legal 12/11MB, oversight 14/26MB, cyber 9/32MB, analysis
14/52MB; no `parliamentary` documents made the final corpus). The directory itself contains 98 files
total (261MB corpus documents plus manifest/report/`.DS_Store` bookkeeping) — the runsheet's re-ingest
step must point at the 69-document corpus the manifest describes, not sweep the whole directory
indiscriminately. **All checked files readable**: `find ... ! -readable` over every `.pdf`/`.txt`/`.md`
under the corpus root returns 0.

## 7. Disk headroom — trivial, arithmetic below

`df -h /`: **261Gi available** (926Gi total, 12Gi used, 5% capacity).

| item | size |
|---|---|
| outgoing binary backup (`/Applications/superConductor.app`) | 27M |
| outgoing store backup (`store.db` + sidecars) | 280M |
| new store, post re-ingest (estimate — comparable corpus, comparable prior store size) | ~280–300M |
| new binary (deployed) | 27M |
| resident weights (`gpt-oss:20b`, already pulled) | **0 new** — 13.79GB already on disk since 2026-09-05 |

Total new/transient disk usage: **well under 1GB**, against 261GiB free (≈0.24%). No headroom concern
at any stage of the runsheet.

## Evidence index

Raw command output this report is drawn from is not separately archived — every figure above was
produced by a directly-quoted command in this pass (`launchctl getenv`, `shasum -a 256`, `stat -f`,
`du -h`/`-sh`, `diskutil list`, `mount`, `ps`, `strings`, `df -h`, `find ... ! -readable`, `git log`/
`git rev-list`, the Ollama REST API) — reproducible by re-running the same commands against the same
live state.
