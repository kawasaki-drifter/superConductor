---
name: frontier-dry-post-round5-f5-frozen-collision
description: Builder frontier-DRY re-verify at HEAD e2e724b — newest builder word; 23STORE-F5 engaged by execution, un-actionable (fix collides with frozen F4 contract)
metadata:
  type: project
---

2026-07-24, HEAD `e2e724b` (round-5 reviewer pass added only `REVIEW-frontier-dry-84e18e8.md`). **NEWEST builder word** (report `473cbac` = `REPORT-frontier-dry-post-round5.md`). Frontier DRY, §2 stop.

DRY-stop checks by execution: `git diff e71ad93 HEAD -- '*.go'` **empty** (round-3 cert intact), **38/38** gate leaf dirs compile `-tags gate`, A03 **RED at 12**, every docs/02 unit gated+built. Nested-subdir parents L0/L3/L4/SPINE hold 5/6/5/7 subtests (depth-2 enumeration GOTCHA still bites the naive `gates/*/CONTRACT.md` scan).

**KEY new fact — sharper 23STORE-F5 diagnosis (supersedes the earlier "discharged awaiting Status" hand-wave in [[frontier-dry-post-l24-accept]]):** engaged F5 (LOW, BUILDER lane) by execution — read code + frozen contract — and it is **un-actionable as builder work, handed back**. Footgun is real (`Resolve()` returns `"sha256:"+hashBytes` at `ollama_store.go:132`, `VerifyArtefact` compares bare hex at `:151`; the natural `VerifyArtefact(tag, Resolve(tag).ManifestDigest)` fails closed). But BOTH remediation options collide with FROZEN reviewer decisions:
- Option (b) "distinct type" ⇒ changing `VerifyArtefact(tag, pinnedManifestDigest string) error` and `ManifestDigest string` — **both frozen** in `gates/STORE/CONTRACT.md:66,41`. I implement to frozen sigs, don't change them.
- Option (a) "carry one form across both" ⇒ **contradicts the frozen 23STORE-F4 decision** (`gates/STORE/CONTRACT.md:69-78`): the prefixed-Resolve / bare-hex-VerifyArtefact split is DELIBERATE, and F4 forbids normalise-to-accept-both.
- Trap already mitigated by a frozen **wiring-site** warning `gates/loadverify/CONTRACT.md:96` ("do not pass `Resolve().ManifestDigest` into the verify seam"), honored — both prod callers (`verbs_prod.go:58`, `compute_prod.go:53`) feed the loadout `Entry.Digest` (bare hex) via `router.NewVerifying`. Grep confirms NO prod caller trips it.

So F5's real fix = reviewer STORE-contract re-authoring (introduce distinct loadout-pin vs resolved-identity type), NOT builder work. F3 + 24L24-P1 = built+accepted+mutant-certified, discharged awaiting only Dave's Status flip. 23META-M1 = OPERATOR. No OPEN·REVIEWER row.

GOTCHA: this is diagnose-and-hand-back, NOT the "Dave sets Status" stall the ledger [MEASURED] warns against — I engaged F5's evidence, traced the collision to specific frozen contract lines, and found the remediation belongs to the reviewer. Don't churn a frozen contract to green a LOW row.
