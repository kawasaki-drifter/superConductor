# Deploy PENDING — System inventory (models, provenance, component versions) — built 2026-10-12 08:21, NOT installed

Written by the operator's session hand. The appliance runs the 07:49 bundle (`e14137ed8`,
`ops/DEPLOY-WINDOW-RECORD-2026-10-12-l38-prose-library.md`). Installing needs the operator's own sentence.

## What is built
- Branch `release/l38-inventory-0825` at `0f08af69e` = the installed source (`e14137ed8`) plus two commits:
  `GET /v1/inventory` (main `da9895e7e`) and the System surface that draws it (main `50c39b6dc`).
  The `24GROUND-P41` hoist stays out, as in the installed build.
- Bundle: `/private/tmp/sc-release/dd-l38c/Build/Products/Release/superConductor.app`, Developer ID signed,
  `codesign --verify --deep --strict` ok. sha256 (first 16) at 08:21:51: superConductor `09d80c40661568aa`,
  scd `a7bef85f3210ed44`, superd `5dfb3ebb43dc0d95`, superConductorRecovery `0bcbf502f06cff24`
  (`/private/tmp/sc-release/built5.sha`). /private/tmp does not survive a restart.

## What it changes on the glass
- System: a MODELS table (role, model, run by, origin, licence, digest, pinned by, state) and an
  OPEN-SOURCE COMPONENTS table (component, version, how the appliance knows), with the Go libraries and the
  Docling tree's Python packages in two collapsed lists. The page scrolls.
- The status strip shows the generator's name (it was blank: `24ROSTER-P1`).

## What was verified, and how
- On a development instance running this exact source: 200 in 0.03 s; 401 without the token; 405 on POST;
  listed by `/v1/wire`. Read: `gpt-oss:20b` OpenAI / Apache-2.0 / pinned by the loadout / verified;
  `llama-guard3:1b` origin and licence not recorded, pinned by nothing; `nli.onnx`, `rerank.onnx` and the
  Docling tree pinned by the loadout, origin and licence not recorded; Ollama 0.40.3, ONNX Runtime 1.29.0,
  Docling 2.123.0, Python 3.11.15, SQLite 3.53.3, Go 1.26.4, 10 Go modules, 106 Python packages.
- The shell against that server, offscreen (`/private/tmp/sc-audit/sys/system-dev.png`).
- `go test ./cmd/scd ./services/inference`; `gates/wire`, `gates/L5.7`, `gates/artefact-binding` green;
  `gates/remote-host` unchanged.
- NOT gated by the reviewer (`24INV-P1`). NOT read on the installed app.

## To install — send this in chat
"Stop superConductor, back it up, replace /Applications/superConductor.app with the build at
/private/tmp/sc-release/dd-l38c/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it."

Rollback is the 07:47 backup of today plus the fresh one the stop step takes.

## 08:28 — INSTALLED
The operator sent the sentence at 08:26; this bundle is on the appliance. Record:
`ops/DEPLOY-WINDOW-RECORD-2026-10-12-inventory.md`.
