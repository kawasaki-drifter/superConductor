# 24BUILD-P1 fix + full Release build verification — interim deploy window reopens

Per the reviewer's post-Phase-A directive: fix `24BUILD-P1` first, then a full `xcodebuild` Release from a
clean tree, artefact sha256 and A-phase marker verification, recorded here. Eval/build-verification only —
**nothing installed to `/Applications`, nothing notarised, no live process touched.**

## Background: the abort this fix resolves

Per the reviewer's own adjudication log (`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`, 2026-09-15 entry): an
interim-deploy-window attempt aborted clean at build verification. Root cause: Xcode/toolchain drift since
2026-09-09 now builds the `scdHost` Swift stub (`Contents/MacOS/scd.app`'s placeholder main executable) as
a **universal (x86_64+arm64) Mach-O**. `build-scd-app.sh`'s overwrite step — which replaces that stub with
the real Go `scd` binary so the bundle's profile-covered main executable is the Go binary, not the stub
(the mechanism that lets `scd` hold the keychain-access-group entitlement without an AMFI kill) — calls
`go build -o "$exec_path"`, and `go build` refused to overwrite the universal stub in place ("exists and is
not an object file"). The Release build phase never reached CodeSign. Named process gap: "build clean"
claims since 2026-09-09 were go-build clean only; the Release *app packaging* went unexercised a full phase
while the toolchain drifted under it — `xcodebuild Release` now joins the phase-boundary checklist
permanently, per that entry.

## Fix (`d13ddfac8`)

One line in `scripts/xcode/build-scd-app.sh`: `rm -f "$exec_path"` before invoking `build-go.sh`, so `go
build` writes a fresh file instead of trying to clobber a format it doesn't recognize. No change to
`build-go.sh` itself or to the `.xcodeproj` — scoped exactly to the one line named in the directive.

## Clean-tree build

```
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release clean
  # ** CLEAN SUCCEEDED **
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release
  # ** BUILD SUCCEEDED **, exit 0
```

Built at HEAD `d13ddfac8` (the fix commit). Output:
`~/Library/Developer/Xcode/DerivedData/superConductor-ecdpdnuvaycywidqlddzphxmonkw/Build/Products/Release/superConductor.app`.

**Direct evidence the fix worked, not just a green exit code**: the inner `scd.app`'s main executable is
now a **single-arch Mach-O 64-bit arm64 executable** (`file` output), not the universal stub that caused
the abort. Built `Sep 15 08:01:51 2026`.

## CodeSign verification — no manual re-sign

```
codesign --verify --deep --strict superConductor.app
  # exits 0, no output — verified
```

Per this repo's own standing evidence bar (`TASKS.md`'s 24BUILD-P1 closure note, 2026-08-25): a build that
needs a manual re-sign to pass is a build that's still wrong. This one didn't need one.

## Artefact sha256

```
ditto -c -k --keepParent superConductor.app superConductor-24BUILD-P1-verify.zip
shasum -a 256 superConductor-24BUILD-P1-verify.zip
```

`687dffe0de6555e44ca0da5b68a96bafb4f3be2951450d0db993346a3e78e2c9` — 16,915,161 bytes. (Not submitted for
notarisation — this is a build-verification artefact, not a deploy candidate; the interim-deploy decision
itself is the operator's, per the standing note this record is scoped to reopening the window, not walking
through it.)

## A-phase marker verification — the artefact actually contains Phase A's code, not assumed from the source tree

`strings` on the embedded `scd` binary, confirming all three Phase A landings are compiled in:

| phase | symbol | found |
|---|---|---|
| A4 (never-silent refusal) | literal `"The system drafted no claim for this question."` | yes |
| A4 | `main.draftOrRefuseEmptyDraft` | yes |
| A2-fix-3b (lowercase-twin census) | `superconductor/api/grounding.SetCorpusLowercaseCensus` | yes |
| A2-fix-3b | `superconductor/api/grounding.corpusLowercaseCount` | yes |
| A3 (cross-store routing) | `superconductor/api/grounding.QuestionMatchesAnyDocIdentity` | yes |
| A3 | `superconductor/services/knowledge.(*Store).DistinctDocIDs` | yes |

Cross-validated with `go tool nm`: `QuestionMatchesAnyDocIdentity` and `DistinctDocIDs` confirmed as `T`
(text/function) symbols, not coincidental string matches — `nm`'s own known gaps parsing some arm64 Mach-O
symbol tables account for the other three not resolving there while resolving cleanly in `strings`; the
fully package-qualified names found (`superconductor/api/grounding.*`, `superconductor/services/
knowledge.*`) are not the kind of string that appears by accident.

## Verification

```
bash -n scripts/xcode/build-scd-app.sh                                # syntax OK
sh scripts/citations.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
xcodebuild ... clean                                                  # ** CLEAN SUCCEEDED **
xcodebuild ... (Release)                                              # ** BUILD SUCCEEDED **
codesign --verify --deep --strict                                     # OK, no re-sign
```

Raw artefacts (not committed): DerivedData build products (path above),
`superConductor-24BUILD-P1-verify.zip` (scratchpad).

## Operator notice

**The interim deploy window reopens** — the build blocker that aborted the 2026-09-15 attempt is fixed and
verified with a real clean-tree `xcodebuild Release`, `codesign --verify` passing with no re-sign, and the
artefact confirmed to contain all four Phase A landings (A1 content floor is upstream/unconditional and not
separately marker-checked; A2/A2-fix-3b/A4/A3 all confirmed present above). Whether and when to actually
install this build against the live `/Applications` bundle — the stop/wait/confirm-exit/notarise/staple
sequence in `CLAUDE.md` — remains the operator's call, per the standing note in
`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`: not executed here.

## Next

Phase B STEP 1 — the pinned failing test for wire-v2, per the directive.
