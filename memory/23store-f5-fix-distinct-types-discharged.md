---
name: 23store-f5-fix-distinct-types-discharged
description: 23STORE-F5 builder lane DISCHARGED — distinct LoadoutPin/ManifestDigest types landed, STORE+loadverify GREEN, mis-wire now a compile error
metadata:
  type: project
---

2026-07-24 HEAD f9e458d (fix a6ff9e0), **NEWEST builder word**. Discharged the 23STORE-F5 BUILDER lane
that the reviewer's gate-first reopen ([[23store-f5-gatefirst-gstorej-compile-negative]], 672e4da) left as a
mechanical, no-design-left owe. Supersedes [[23store-f5-handed-back-gatefirst-owed]] (that handback is now
resolved — reviewer froze the design, I greened it).

**What landed (exactly the reviewer's 3 "builder owes" items, no more):**
- `services/inference/ollama_store.go`: added `type LoadoutPin string` (operator bare-hex attestation) +
  `type ManifestDigest string` (store-computed `"sha256:"+hex` fact); re-typed `Artefact.ManifestDigest`,
  `Resolve`'s construction, and `VerifyArtefact(tag string, pin LoadoutPin)`. Comparison SUBSTANCE unchanged:
  still bare-hex to bare-hex (`hashBytes(raw) != string(pin)`) — only a `string(pin)` conversion added. No
  format change (23STORE-F4 preserved).
- `cmd/scd/{verbs,compute}_prod.go`: both `router.NewVerifying` sites inject the boundary adapter
  `func(name, pinnedDigest string) error { return store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest)) }`.
  Seam TYPE stays string — inference→router import cycle forbids typing it; conversion lives at cmd/scd.

`VerifyArtefact(tag, Resolve(tag).ManifestDigest)` is now a COMPILE ERROR (G-STOREj's target).

**Verified:** `go build ./...` clean; `go test -tags gate ./gates/STORE/` + `./gates/loadverify/` GREEN;
G-STOREj runs real compiler over witness/{correct,miswire} non-vacuously (`-v` PASS); `go vet` + inference
unit tests clean. Report = REPORT-23STORE-F5-fix.md.

**Reviewer owes at re-acceptance (green≠done):** G-STOREj type-collapse mutant (`type ManifestDigest =
LoadoutPin` alias → mis-wire compiles → RED) + `--apply-all gates/STORE` re-verify the 9 mutants against the
re-typed surface. Did NOT edit gates/, OPEN-FINDINGS, or REVIEW-*. Builder frontier likely DRY after this —
next builder pass should re-verify (F5 was the last live builder owe).
