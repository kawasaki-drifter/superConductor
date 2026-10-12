# Deploy window record — 2026-10-12 08:26 — System inventory (models, provenance, component versions)

Run by the operator's session hand on the operator's own word in chat at 08:26 BST: "Stop superConductor,
back it up, replace /Applications/superConductor.app with the build at
/private/tmp/sc-release/dd-l38c/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it."

## What was installed
- Source: branch `release/l38-inventory-0825` at `0f08af69e` = the 07:49 build's source (`e14137ed8`) plus
  `GET /v1/inventory` (main `da9895e7e`) and the System surface that draws it (main `50c39b6dc`). The
  `24GROUND-P41` hoist is still left out (`24GROUND-P43`). The inventory route is ungated (`24INV-P1`).
- sha256 (first 16), built == installed (`diff -rq` identical before notarization): superConductor
  `09d80c40661568aa`, scd `a7bef85f3210ed44`, superd `5dfb3ebb43dc0d95`, superConductorRecovery
  `0bcbf502f06cff24`.

## The window
| Step | Time | Result |
|---|---|---|
| bootout superd, recovery; quit GUI | 08:26:27 | rc 0 / 0 / 0 |
| scd exit | 08:26:57 | CONFIRMED after 29 s (no pkill; 1 s in the 07:47 window — not investigated) |
| backup binary + store | 08:26:59 | `~/ops-backup/superConductor.app.20261012-0826`, `store.20261012-0826`; live hashes match; binary backup identical |
| move old bundle aside, copy new | 08:27 | old at `~/ops-backup/superConductor.app.replaced-20261012-0826`; installed identical to built; codesign ok |
| notarize | 08:27:16–08:27:45 | notarytool id `561448b4-c4f1-4378-b14c-b0771b7b448f`, Accepted |
| staple, validate, spctl | 08:27:46 | all ok; "Notarized Developer ID", Team 2Y3P7V649D |
| relaunch (`open`) | 08:28 | GUI, scd, superd and recovery agents up |

Scripts as run: `/private/tmp/sc-release/stop-backup.sh`, `/private/tmp/sc-release/install-l38c.sh`.

## Rollback
`~/ops-backup/superConductor.app.20261012-0826` (the 07:49 build) + `store.20261012-0826`.

## Read on the installed appliance
- Server: `GET /v1/inventory` → 200 in 0.03 s, 15,621 bytes; 401 without the token; 405 on POST; listed by
  `/v1/wire`. Saved: `/private/tmp/sc-release/inventory-glass.json`.
- Glass, System: status strip "connected · gpt-oss:20b". MODELS — reason `gpt-oss:20b`, Ollama, OpenAI,
  Apache-2.0, `17052f91a42e…`, loadout, verified; guard `llama-guard3:1b`, Ollama, not recorded, not
  recorded, `494147e06bf9…` (the engine's own report), none, held by engine; entail `nli.onnx` and rerank
  `rerank.onnx`, loadout, active; pdf extraction, the Docling tree, loadout, checked at ingest.
  OPEN-SOURCE COMPONENTS — Ollama 0.40.3, ONNX Runtime 1.29.0, Docling 2.123.0, Python 3.11.15,
  SQLite 3.53.3, Go 1.26.4; Go libraries · 10 and Python packages · 106 collapsed. The page scrolls.
- Not read in this window: Ask, Library, Provision, Recovery (unchanged source since the 07:49 window);
  the two collapsed lists were not opened; the digest hover was not tried.
- Seen: Launch Services now also knows the bundle id from the backup copies under `~/ops-backup` (the
  access prompt named the app "superConductor.app.replaced-20261012-0826"). The running process is the
  one in /Applications. Not acted on.
