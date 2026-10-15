# REPORT-CODE-b20 — builds `G-CODEr`/`G-CODEs` to green: the code mirror root joins the boot sweep and
the zeroize set (`24CODE-P3` item 3)

**Tree:** `surface/code`. **Phase:** builder, round 20. **Starting point:** `80f383100` (r22) at `HEAD`,
dirty only with the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. What `r22` gated

`REVIEW-CODE-r22.md` §3 added `G-CODEr` (`gates/code/g_code_sweep_test.go`, `//go:build gate`) and
`G-CODEs` (`gates/code/g_code_zeroize_test.go`, `//go:build gate && livegate`) against the real,
unmodified `cmd/scd/main.go`, both RED: nothing swept or zeroized a code session's mirror directory
(`codeRoot()`, `<run-dir>/code/mirror-*`), the exact gap `gates/L3.9/CONTRACT.md §Holes` item 2 named.
`r22`'s own "Next actionable work" named the shape of the fix without designing it: "most likely a
`codeagent.MirrorHalf`-shaped function paralleling `knowledge.ComputeHalf`, wired into `main()`'s boot
sweep and `shredHalves` composition alongside the existing compute-root calls."

## 2. Built

Mirrored `ComputeHalf`'s own pattern exactly — same owner class, same reused destroyer, same two call
sites — rather than growing a second one, for the identical reason `ComputeHalf`'s own doc comment gives
for reusing `ShredStagingDir`'s core: one destruction, one set of earnings, not a second opinion that can
drift.

1. **`cmd/scd/code.go`** (`codeRoot` free function): split `codeEngine.codeRoot()`'s path derivation out
   into a package-level `codeRoot(runDir string) string`, the same shape `compute.go`'s `computeRoot`
   already has. `main()`'s boot sweep and zeroize composition run with no `codeEngine` instance in scope
   (the engine is nil in an unprovisioned build, C11) — exactly `computeRoot`'s own reason for being a
   free function rather than a method. The method now calls the free function and keeps its
   `os.MkdirAll` side effect; nothing about `openWorkspace`'s existing call changed.
2. **`services/knowledge/staging_shred.go`** (`CodeMirrorHalf`): a sixth `cryptoshred.Half` constructor,
   placed next to `ComputeHalf` in the same file so it can call the unexported `stagingPlaintextGone`
   helper directly rather than needing a cross-package export. Uses `ShredOwnedRoot`/`applianceOwned` —
   NOT `StagingHalf`'s `operatorSupplied` owner — because `ComputeHalf`'s own argument applies verbatim
   one root over: a code session's mirror is written by model-generated edits driven through the jail's
   tool set (`services/codeagent.Mirror.WriteFile`/`Remove`), never by the operator directly, so a mode or
   entry it left is an adversary move to defeat, not operator data to preserve.
3. **`cmd/scd/main.go`**: two wiring points, each placed immediately after the existing compute-root call
   it mirrors —
   - the boot sweep: `cryptoshred.Shred(knowledge.CodeMirrorHalf(codeRoot(*runDir)))`, unconditional and
     non-fatal on error (same reasoning as the compute sweep: the root is derived, not configured, and a
     refusal to boot destroys nothing either).
   - the zeroize composition: `shredHalves = append(shredHalves, knowledge.CodeMirrorHalf(codeRoot(*runDir)))`,
     the sixth half, appended right after `ComputeHalf`.

No change to `services/codeagent` itself, `Mirror.Close`, or any existing gate/CONTRACT text — the fix is
entirely in `main()`'s composition and one new half, as the gates' own header said it should be
("no implementation read beyond what the existing C2/CONTRACT text already names").

## 3. Measured

```
CGO_ENABLED=1 go build ./...                                                        clean
CGO_ENABLED=1 go vet -tags gate ./gates/code/... ./cmd/scd/... ./services/knowledge/...        clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/... ./cmd/scd/... ./services/knowledge/...  clean
gofmt -l cmd/scd/code.go cmd/scd/main.go services/knowledge/staging_shred.go        clean

go test -tags gate -run TestGCoder -v ./gates/code/
  an_orphaned_mirror_is_gone_after_a_fresh_boot:          PASS
  a_boot_with_no_orphaned_mirror_is_unaffected:           PASS

go test -tags "gate livegate" -run TestGCodes -v ./gates/code/
  TestGCodes_ZeroizeDestroysAnOpenMirror:                 PASS

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  all 23 pre-existing subtests PASS, no rot

CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...                          ok
sh scripts/citations.sh --check                                                    violations=0 (cited=410 resolving=405)
sh scripts/lineage.sh --check                                                      violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                  ok
just tripwire (foreground, to completion)                                          deterministic subset GREEN
```

## Not mine to do this round

- **The `G-CODEr`/`G-CODEs` mutant pass** — reviewer instrument, now unblocked (both gates green against
  the fix above).
- **`24CODE-P3` item 6** (`refs[]`/`check_id`) — still ungated, per `r22`'s own note that it needs a
  `D-item` framing before gating (whether v1 ships without `refs[]` at all).
- **`24CODE-P9`'s race-only half** — correctly left ungated per `gates/L3.9/CONTRACT.md §Holes` item 6;
  unchanged this round.

## HOLES

None newly found. `CodeMirrorHalf` has no package-level unit test of its own, matching `ComputeHalf`'s
and `StagingHalf`'s own precedent (neither has one either — both are exercised only at gate level); not
a gap this round introduced.

## Commits

- `cmd/scd/code.go` — `codeRoot` free function.
- `services/knowledge/staging_shred.go` — `CodeMirrorHalf`.
- `cmd/scd/main.go` — wired into the boot sweep and the zeroize composition.
- This report.
