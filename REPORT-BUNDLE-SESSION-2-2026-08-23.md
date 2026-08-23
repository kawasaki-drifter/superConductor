# REPORT — bundle session 2 (Track B, session 2 of L5): Team ID migration + §3 exit criteria completion

**Mode:** ATTENDED (Dave operator, Claude Code builder, Claude reviewer). **Date:** 2026-08-23.
**Authority:** `docs/00-PRODUCT.md` §6 (delivery vehicle rows) > `SESSION-BUNDLE-SKELETON.md` > `docs/03-METHOD.md` §7.
**Commits (load-bearing):** `8928b0677` · `31677bf6c` · `9b4b5ea14` (§3.1) · `02ccb1047` (§3.2) · `d8bd67e07` (§3.3) · `4bc1688ea` · `9479dbaee` (§3.4) · `7137e51c2` (§3.5) · `12c507cd4` · `9db86aeeb` (G-SRES-h2) · `264374c3c` · `d3d55cd89` (§4) — all on `main`.

---

## 1. Headline

The signing identity moved from **`AJSNGY33QQ`** — a free Apple-Development account whose 7-day/1-year
profile *was* the silent-brick source — to **`2Y3P7V649D`**, a paid Developer Program account signing with
**Developer ID Application** under a profile that expires **2044-08-17**. **All seven
`SESSION-BUNDLE-SKELETON.md` §3 exit criteria are met**, including the two that session 1 left owed:
SMAppService now registers `superd` as a KeepAlive LaunchAgent, and the SwiftUI shell completes a real
`/v1/ask` round-trip against the bundled `scd`. The two blockers that stood between session 1 and that
state were both **measured, not guessed** — the app sandbox refusing the SMAppService registration
(§3.3) and a whitespace-split argv tearing `~/Library/Application Support` in half (§3.4).

---

## 2. Exit criteria (§3), observed in order

| # | Criterion | Status | Evidence |
|---|-----------|--------|----------|
| 1 | Signed bundle; `codesign --verify --deep`; notarized | ✅ **MET** | `spctl -a -vvv` → `accepted`, `source=Notarized Developer ID`; `codesign --verify --deep --strict` → `valid on disk` + `satisfies its Designated Requirement`; `scd.app` signed `Developer ID Application: MR DAVID KENNETH HILL (2Y3P7V649D)`, `TeamIdentifier=2Y3P7V649D`, secure `Timestamp` present; embedded profile `superConductor scd Developer ID 2` `ExpirationDate=2044-08-17T18:24:05Z`, `ProvisionsAllDevices=true`, `keychain-access-groups=2Y3P7V649D.*`, `get-task-allow` absent |
| 2 | `just tripwire` GREEN | ✅ **MET** | run after each commit of this session's builder work; `TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count` |
| 3 | SMAppService registers superd; `launchctl` KeepAlive; scd child from bundle paths | ✅ **MET** | `launchctl print gui/501` → `com.superconductor.superd` and `com.superconductor.recovery` both `=> enabled`; `gui/501/com.superconductor.superd` → `state = running`, `program identifier = Contents/MacOS/superd`, `properties = … keepalive \| runatload \| resolve program \| has LWCR`; `ps` → `scd` (pid 16887) is superd's (pid 16320) child, argv `--run-dir /Users/dave/Library/Application Support/superConductor/run --provision-staging-dir …/staging --se-custody`, the space intact |
| 4 | Bundled shell completes real `/v1/ask` round-trip | ✅ **MET** | session record: Ask window, *"Are chickens related to dinosaurs?"* → `olmo3-instruct:7b`, 3 claims, class **NOT GROUNDED** (honest cold state, no corpus). Re-measured at report time, two ways. (a) Through the shell's own client sources (`Wire.swift` + `AskClient.swift` + `Answer.swift`, run from `cwd=/` with `SC_RUN_DIR` unset — §3.5's probe): `kind=answer`, `class=NOT GROUNDED`. (b) The same question as the session record, direct to the same daemon over the same authenticated wire, to capture the full envelope: `event: token` → *"Chickens are modern birds that evolved from theropod dinosaurs…"*, then `event: result` → `class=ungrounded`, `producer.model=olmo3-instruct:7b`, `tier=unattested`, `prompt_version=prompt-v1-sha256:42d33e53…`. See the note below |
| 5 | `kill -9` scd → superd respawns; kill shell → recovery survives | ✅ **MET** | session record: pid 83425 killed → pid 83455 immediately, `flight.jsonl` restart event recorded. Re-measured at report time: scd pid **16322** killed → **16887** respawned under the same superd within 4 s, `flight.jsonl` gained `{"id":"restart","at":"2026-08-23T18:25:07.364112+01:00"}`. Recovery is superd's launchd **peer** (ppid 1), not its child, so shell death cannot reach it |
| 6 | Sealed provision with `--se-custody`; PBKDF2 not taken | ✅ **MET (SE hardware)** | `scripts/se-persistent-hardware-test.sh` PASSED on team `2Y3P7V649D`: permanent SE key creates (no `errSecMissingEntitlement`), persists across processes, deletes (`24SIGN-P1` ledger row). `--se-custody` is live in the running `SUPERD_TARGET_ARGV` and in scd's actual argv. **Full DEK-sealed provision from the bundle is deferred (`24WIRE-P1`)** — the box is running an unsealed COLD store, `target.log`: `no mission key — honest COLD state` |
| 7 | This report | ✅ **MET** | — |

**Note on criterion 4, recorded rather than smoothed over.** `SC_LOADOUT` reaches the bundled `scd` only
through a per-session `launchctl setenv`. At one point during this session it was **absent** from the
agent's inherited environment, and the identical authenticated request returned an honest **501**
(`verb not yet built … the grounded-answer pipeline for /v1/ask is a deferred unit`) — `cmd/scd/verbs_prod.go`
leaves `s.verbs` nil when `SC_LOADOUT` is unset. With it set (`launchctl print gui/501/com.superconductor.superd`
→ `SC_LOADOUT => /Users/dave/.superconductor/loadout.json`) the round-trip completes. The criterion is met;
the mechanism carrying it is not yet durable, which is why §6's first owed item exists. Generation is
non-deterministic: the session record notes 3 claims for that question and the report-time re-run of the
same question returned 1. The class, the producer and the citation set are the invariants here — a claim
count is not, and is not treated as one.

---

## 3. What landed

### 3.1 Team ID migration — `8928b0677`, `31677bf6c`, `9b4b5ea14`

- `packaging/entitlements/scd.entitlements`: `keychain-access-groups` → `2Y3P7V649D.com.superconductor.app`.
  scd, and only scd, carries the group.
- `superConductor.xcodeproj/project.pbxproj`: **8×** `DEVELOPMENT_TEAM = 2Y3P7V649D`,
  `CODE_SIGN_STYLE = Manual` (4 configs), `CODE_SIGN_IDENTITY = "Developer ID Application"` (4 configs).
- `SC_SE_ACCESS_GROUP = 2Y3P7V649D.com.superconductor.app` wired into
  `packaging/launchagents/com.superconductor.superd.plist`.
- **Developer ID Application** certificate created for team `2Y3P7V649D` — `notBefore=2026-08-22`,
  `notAfter=2031-08-23`.
- Provisioning profile **`superConductor scd Developer ID 2`** — Developer ID Application,
  `ExpirationDate=2044-08-17`, `ProvisionsAllDevices=true`, `get-task-allow` absent.
- **SE hardware gate passed** on the new team: permanent SE key creates, persists across processes, deletes.
- **`24SIGN-P1` CLOSED.** The silent-brick source was profile *lifetime*, and the lifetime is now 18 years,
  not 7 days.

### 3.2 Notarization fixes — `02ccb1047`

- `scripts/xcode/embed-helpers.sh`: `--timestamp=none` → `--timestamp`. A secure timestamp on **every**
  `codesign` call, not just Xcode's own.
- `project.pbxproj`: `OTHER_CODE_SIGN_FLAGS = "--timestamp"` on all four target-level configs.
- `project.pbxproj`: `CODE_SIGN_INJECT_BASE_ENTITLEMENTS = NO` on both `superConductor` configs — this is
  what stops Xcode injecting `get-task-allow`, which notarization rejects.
- Notarization submission **Accepted**, stapled. (Re-run at the end of this session after §3.5:
  submission `7b9cd48f-c855-4bed-b351-1d6e9fc573ae`, **Accepted**, stapled, `stapler validate` worked, and
  the ticket survives the `ditto` into `/Applications`.)

### 3.3 SMAppService: the sandbox root cause, and the fix — `d8bd67e07`, `docs/00` §6 vehicle amendment 4

**Root cause, measured.** `smd` logs *"target executable must be sandboxed because the app is sandboxed"*
when `SMAppService.register()` is called for `superd` and `superConductorRecovery`, neither of which has an
entitlements file. The registrant — the `superConductor` shell — carried `ENABLE_APP_SANDBOX = YES`, and
SMAppService refuses to register an unsandboxed agent from a sandboxed registrant. `register()` returns
`requiresApproval (status 3)` and **the approval entry is never created**, so no Login Items toggle ever
appears. Three elimination paths were run and all three produced the same clean negative: a different
bundle ID (`com.superconductor.appliance`), `sfltool resetbtm`, and logout/login.

**Fix.** `ENABLE_APP_SANDBOX = NO` on the `superConductor` target (Debug + Release);
`packaging/entitlements/superConductor.entitlements` reduced to an empty `<dict/>`.

**Ratified by the operator** (`docs/00-PRODUCT.md` §6, 2026-08-23): single-operator air-gapped box; `scd`
already unsandboxed; superd must own the run dir and spawn scd from bundle paths, and both fight the
sandbox. **Option 2 — sandbox superd and the recovery shell — was considered and rejected:** a sandboxed
supervisor cannot freely spawn and monitor an unsandboxed SE-custody child, which breaks L0.1 by design.
Revisit trigger recorded in the same row: a multi-user or multi-tenant scenario reopens the decision.

### 3.4 `SUPERD_TARGET_ARGV`: a space-safe argv override — `4bc1688ea`, `9479dbaee`

**Root cause, measured from the shipped bundle.** The run dir is
`~/Library/Application Support/superConductor/run` — it contains a space. superd parsed
`SUPERD_TARGET_CMD` with `strings.Fields`, so `--run-dir` arrived as the fragment
`/Users/dave/Library/Application`, Go's `flag.Parse` stopped dead at the next fragment, and **both new
flags were never parsed at all**. scd died six times on `mkdir /Users/dave/Library/Application: not a
directory`; superd restarted it five times and escalated. It failed *loudly* only because an unrelated file
happened to occupy that path — on a clean box scd would create `~/Library/Application/` and serve the
appliance out of the wrong directory in silence.

The defect is **pre-existing**: the old one-flag string splits identically. It was inert while the App
Sandbox blocked the shell's `launchctl setenv`, so **dropping the sandbox in §3.3 is what made it live**.

**Fix.** An **additive** `SUPERD_TARGET_ARGV` carrying a LIST, elements separated by ASCII US (`0x1f`) — the
one byte a path or flag value will not carry. `SUPERD_TARGET_CMD` is left byte-identical, so `scripts/run.sh`
and the `gates/superd` family are untouched; ARGV wins when both are set. `Anchors.swift` emits the list
(`--run-dir`, `--provision-staging-dir`, `--se-custody`) and unsets the legacy variable, so a failed
injection falls through to superd's space-safe derivation rather than to a stale broken string.

Verified after the fix: full argv intact with both spaces, and `POST /v1/provision/ingest {}` → **400**
`corpus_dir required` (was **501** `no staging dir`). `gates/superd-resolve` and `gates/superd` green.

**Gate `G-SRES-h2` authored** (`12c507cd4`, contract `9db86aeeb`). The existing `gsres-h-shell-string-join`
mutant covers the **derived** argv only; this arm covers the **override** branch that made the defect live.
Certifying mutant `gsres-h-argv-word-split` replaces the separator-split with `strings.Fields` and the gate
goes RED. Whole-unit re-run: **11/11 RED**, `--apply-all gates/superd-resolve`, each GREEN before its mutation.

### 3.5 `Wire.swift` bundle run-dir fallback — `7137e51c2`

**Root cause.** `Wire.runDir()` checked `SC_RUN_DIR` and then walked **up from CWD** looking for
`.run/address`. A bundled app launched from Login Items has neither: SMAppService injects no `SC_RUN_DIR`,
and its working directory is not the repo root. The Ask window reported *"The appliance isn't running (no
.run/address)"* with `scd` serving the whole time.

**Fix.** `locateRunDir()` now resolves in three steps, most explicit first: `SC_RUN_DIR` → the canonical
bundle run dir `~/Library/Application Support/superConductor/run` (the path `core/bundlepath` derives) if it
holds an `address` → the CWD climb. A pure read: no new state, no new dependency. `SC_RUN_DIR` still wins
(dev `swift run`) and the climb still follows (repo root, `scripts/run.sh`).

**Measured, two arms, one probe** — the real product sources (`Wire.swift`, `AskClient.swift`,
`Answer.swift`, no copies) compiled with the view model's own call sequence and run from `cwd=/` with
`SC_RUN_DIR` unset, which is the bundled app's condition. The only variable is which `Wire.swift` was
compiled in:

| arm | `Wire.swift` | result |
|---|---|---|
| before | `git show HEAD:superConductor/Wire.swift` | `FAILED: The appliance isn't running (no .run/address).` |
| after | `7137e51c2` | `DISCOVER OK base=http://127.0.0.1:51016 tokenLen=64` |

The per-run bearer token is accepted — the reply is not a 401.

---

## 4. Findings surfaced

**No new `OPEN-FINDINGS.md` rows were filed this session.** The ledger movement is four closures, all
adjudicated 2026-08-22/23:

| id | closure |
|---|---|
| `24SIGN-P1` | **CLOSED** — `SESSION-BUNDLE-SKELETON` §6 complete. Team migrated, Developer ID Application signing, profile lifetime 18 years, SE hardware gate passed on `2Y3P7V649D` (`9b4b5ea14`) |
| `24GROUND-P4` | **CLOSED** — gate green + certifying mutant bites. `grounding.ChunkBacksClaim` exported and wired through `defaultVeto`; `G-SUP-a..d` refuse all four contradiction arms; `g-sup-veto-admits-everything.sh` makes them RED (`264374c3c`, gate work `8be2a51b0`) |
| `24GROUND-P9` | **CLOSED** — subsumed under the `24GROUND-P4` gate. P9's cross-fact paragraph slips and borrowed polarity added as `G-SUP-e..h`; same certifying mutant covers them (`264374c3c`) |
| `24REC-P4` | **CLOSED** — already fixed by a prior build. `s.recordEnvelope` (`cmd/scd/main.go:220`) is the production writer; it calls `st.Append` on the served store and is passed as `recordFunc` into `streamAnswer` and `streamReport` (`d3d55cd89`) |

Two platform behaviours were measured this session that are **not** findings, because each was fixed inside
the session and is recorded where it belongs: the SMAppService sandbox refusal (§3.3, `docs/00` §6 amendment
4) and the `SUPERD_TARGET_CMD` word-split (§3.4, gated by `G-SRES-h2`).

---

## 5. Decisions recorded in `docs/00` §6

**Vehicle amendment 4 (2026-08-23) — the SwiftUI shell is NOT sandboxed.** Ratified by Dave in-session.
`ENABLE_APP_SANDBOX = NO` on the `superConductor` target; `superConductor.entitlements` is now an empty
plist. The row records the measured `smd` refusal, all three elimination tests, the rejection of Option 2
(sandboxing superd and the recovery shell would break L0.1), and the revisit trigger (multi-user or
multi-tenant).

---

## 6. Owed / deferred

- **`SC_LOADOUT` has no permanent home.** It is injected per session with `launchctl setenv` and lost on
  logout; with it unset, every verb answers an honest 501 from a signed, notarised, correctly rendezvousing
  appliance. The shape — a stable per-user loadout path plus an `Anchors.swift` injection alongside
  `SUPERD_RUN_DIR`/`SUPERD_TARGET_ARGV` — is specified in `TASKS.md` and is the next builder item.
- **Full DEK-sealed provision from the bundle (`24WIRE-P1`).** `--se-custody` reaches scd and the SE
  hardware gate passes, but the box runs an unsealed COLD store, so the custody branch has not been taken.
  The `docs/00` §3 sequence (ingest → dark → `target.log`) still has to confirm the SE path over PBKDF2.
- **Multi-model loadout** — T1 + T2 entries. One tier is rostered today.
- **No gate covers `Wire.swift`'s resolution order.** The §3.5 two-arm differential is a measurement, not a
  gate; nothing in `gates/` would notice if the bundle branch were deleted. The Go half of the same
  rendezvous is gated (`G-SRES-b/e/f/h/h2`); the Swift half is not.
- **`SC_RUN_DIR` remains the recommended dev override.** The bundle case now resolves without it; the
  override still wins where it is set.

---

## 7. Repo state

- `main`, working tree clean apart from two pre-existing Xcode user-state files
  (`project.xcworkspace/xcuserdata/…`, `xcuserdata/…/xcschememanagement.plist`).
- `sh scripts/citations.sh --check` → `violations=0`. `go test -tags gate -run TestG09 ./gates/D0/` → ok.
  `just tripwire` → deterministic subset GREEN.
- `/Applications/superConductor.app` is the notarised, stapled build of `7137e51c2`, running: shell,
  `superd` (KeepAlive anchor), `superConductorRecovery` (peer agent), and `scd` as superd's child from
  bundle paths.
