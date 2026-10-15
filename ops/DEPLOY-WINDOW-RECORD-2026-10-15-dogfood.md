# Deploy window record — 2026-10-15 09:33–09:36 BST — the dogfood bundle (`release/l38-dogfood-1014` at `efee5c603`)

Operator's sentence in chat, 09:32: "Stop superConductor, back it up, replace /Applications/superConductor.app with
the build at /private/tmp/sc-release/dd-l38e/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it." Executed by the operator's session hand. Pending note: `ops/DEPLOY-PENDING-2026-10-14-dogfood.md`.
Previous install: `7da49d359` (2026-10-13 20:09).

| step | time | result |
|---|---|---|
| bundle re-verified before touching anything | 09:32 | sha16s identical to `/private/tmp/sc-release/built8.sha`; `codesign --verify --deep --strict` ok |
| bootout `com.superconductor.superd`, `com.superconductor.recovery` | 09:33:03 | rc 0, rc 0 |
| GUI quit (osascript) | 09:33:03 | rc 0 |
| `scd` exit | 09:33:05 | CONFIRMED after 2 s (no `pkill`) |
| binary backup | 09:33:05 | `~/ops-backup/superConductor.app.20261015-0933`, `diff -rq` identical |
| store backup | 09:33:06 | `~/ops-backup/store.20261015-0933/` (store.db, .dek, .mission), SHA256SUMS; live hashes MATCH backup |
| move aside | 09:34 | old bundle → `~/ops-backup/superConductor.app.replaced-20261015-0933` |
| copy in | 09:34 | `diff -rq` built vs installed: identical |
| codesign | 09:34 | ok |
| notarize | 09:34:09–09:34:34 | `notarytool` id `cdc46a6d-73f1-4e1a-8b0a-1b62291e088c` — **Accepted** |
| staple / validate | 09:34:35 | both ok; `spctl -a -vv`: accepted, source=Notarized Developer ID, Team 2Y3P7V649D |
| relaunch (`open -a`) | 09:35 | GUI pid 42909; `superd` running (launchd state running, pid 43278); Recovery agent running; `scd` pid 43280 serving at a fresh port |
| boot read (target.log) | 09:35:36–39 | Secure-Enclave custody; mission "default" SEALED at rest; self-knowledge store 10 docs; census 9,194 passages (identical to every boot since 2026-10-12 — same store); NLI entailer and reranker active, pinned by the signed loadout; 24SPILL-P32 note about 3 undefined objects, none removed — present on the previous build too |

Installed binaries (sha256, first 16): superConductor `207f2130d298c005`, scd `8ae1576e79367069`, superd
`261319feb32399a7`, superConductorRecovery `6f5b3957619c6d3a` — identical to `/private/tmp/sc-release/built8.sha`.
Source: `release/l38-dogfood-1014` at `efee5c603` (plain main at 09:09 on 2026-10-14). Main has since gained
24GROUND-P53 group A, P60–P64, 24SERVE-P1/P2/P3, D-40's `citation_withheld`, D-45 — NONE of which are in this install;
main's default engine endpoint is now `41434` and must not be bundled until `com.superconductor.ollama` is registered
by the shell.

Not done: no question was asked on the installed appliance (the operator's own read — the pending note names the
SA80 → "Is there a plan to replace it?" pair and a corpus-silent question as the two to try); the store was not
touched; the guard default is `llama-guard3:1b` as before. Scripts and logs: `/private/tmp/sc-release/stop-backup.sh`
(`stop-backup-1015.log`), `install-l38e.sh` (`install-l38e.log`). `/private/tmp` does not survive a restart.
