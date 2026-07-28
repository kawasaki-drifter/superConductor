# REPORT — bundle skeleton (Track B, session 1 of L5)

**Mode:** ATTENDED (Dave reviewer, Claude Code builder). **Date:** 2026-07-28.
**Authority:** `docs/00-PRODUCT.md` §6 row 2026-07-27 (`d29016b`, delivery vehicle) > `docs/02` > `SESSION-BUNDLE-SKELETON.md`.
**Commits:** `35ccdca` (§2.1) · `9ab2dc1` (§2.2) · `dcea8c6` (§2.3) · `af62877` (§2.4) — all on `main` (Dave: stay on main, checkpoint per section).

---

## 1. Headline

A **signed `superConductor.app`** (Team `AJSNGY33QQ`) now builds from `superConductor.xcodeproj` at repo root, carrying **four executables** — the SwiftUI shell, `superd`, the recovery shell (bare), and **`scd` as a nested `scd.app`**. `codesign --verify --deep --strict` passes. **The exit bar is met:** `-se-custody` exercised from inside the installed bundle SE-wraps the mission DEK and does **not** take the PBKDF2 branch — the shipping-default departure is retirable.

**5 of 7 exit criteria observed by execution; 2 (SMAppService KeepAlive + recovery-survives) surfaced a real app-sandbox design issue and are owed** (below).

---

## 2. Exit criteria (§3), observed in order

| # | Criterion | Status | Evidence |
|---|-----------|--------|----------|
| 1 | Signed `.app`; `codesign --verify --deep`; 4 execs individually signed | ✅ **MET** | deep-verify exit 0; `Contents/MacOS` = shell, superd, recovery, `scd.app`; all hardened-runtime, Apple Development authority |
| 2 | `just tripwire` GREEN before first + after last commit | ✅ **MET** | exit 0 at baseline (pre-`35ccdca`) and post-`af62877`; no Go/`gates/` touched — dev path untouched collateral |
| 3 | SMAppService registers superd; `launchctl` KeepAlive; scd + recovery children from bundle paths | ⚠️ **PARTIAL / OWED** | superd-supervises-scd **from the bundle path** observed live (criterion 5a); SMAppService *registration* runs but is blocked by the app sandbox — see §5 Finding B |
| 4 | Bundled shell completes a real `/v1/ask` against bundled scd | ✅ **MET (wire)** | bundled superd → bundled scd (loadout `olmo3-instruct:7b`) served a streamed `/v1/ask`: `token`→"Paris is the capital of France.", `result` class `ungrounded` (honest empty-corpus), producer T1, prompt-version stamped. GUI-client round-trip = interactive confirmation owed |
| 5 | kill scd → superd respawns; kill shell → recovery survives | ✅ **5a MET** / ⚠️ **5b owed** | 5a: killed scd (pid 50425) → superd respawned (pid 50483) + flight `{"id":"restart"}`. 5b entangled with #3 |
| 6 | Sealed provision `-se-custody` from inside bundle; PBKDF2 not taken | ✅ **MET (EXIT BAR)** | installed bundle `scd.app -se-custody` → "mission provisioned — store SEALED at rest"; serves `/v1/status`; writes SE-wrapped DEK `store.db.dek` (PBKDF2 mode writes none) |
| 7 | This report | ✅ **MET** | — |

---

## 3. What landed

**§2.1** — `v3/v3.xcodeproj` → `superConductor.xcodeproj` at repo root; target/scheme/product/bundle-id renamed `v3`→`superConductor` (`com.superconductor.app`). Absorbed the 4 working-client sources (`App`, `AskClient`, `Answer`, `Wire`) into `superConductor/`; kept `Assets.xcassets`; deleted the template scaffold (`v3App.swift`, `ContentView.swift`). Retired the SwiftPM vehicle (`app/Package.swift`) — `app/` and `v3/` gone; one project, one bundle, no orphan. One compile-fix: explicit `import Combine` (project enforces `MEMBER_IMPORT_VISIBILITY`/SE-0444).

**§2.2** — Four Xcode targets assemble one app. `superd` = `PBXAggregateTarget` invoking the existing Go build (`scripts/xcode/build-go.sh`, honours `SCD_BUILD_TAGS`; unset → production, NATSEC fixture-invariant preserved). `superConductorRecovery` = native command-line-tool target — the L5.6 lifeboat skeleton (one window; Repair/Restart/Zeroize hold-to-confirm stubs naming their real backends; hazard #4 "its value is what it lacks"). The shell depends on the helpers + runs `embed-helpers.sh`. `ENABLE_USER_SCRIPT_SANDBOXING=NO` (go build needs broad FS). pbxproj authored via the `pbxproj` lib (dry-run on a copy, plutil-lint, xcodebuild -list).

**§2.3** — superd + recovery each an SMAppService **LaunchAgent** (KeepAlive), from bundle-relative paths. Governed, committed plists at `packaging/launchagents/*.plist` embedded at `Contents/Library/LaunchAgents/` (`BundleProgram` = `Contents/MacOS/...`) — **discharges the 21-F1 uncommitted-plist residual**. `Anchors.swift` registers both agents on launch.

**§2.4** — scd repackaged as a nested `scd.app` (own `com.superconductor.app.scd` profile + keychain-access-group entitlement) so AMFI authorises its Secure-Enclave DEK custody (Finding A). A Swift stub (`scdHost/main.swift`) lets Xcode provision+embed the profile; `build-scd-app.sh` swaps the Go binary in as the profile-covered main executable before CodeSign. superd/recovery stay bare (no keychain group — only scd). Automatic signing regenerated **both** `com.superconductor.app` and `com.superconductor.app.scd` profiles **headlessly** (no Apple-account interaction).

---

## 4. In-session decisions (Dave)

1. **Project location** = repo root (§2.1).
2. **Commit cadence** = checkpoint per section, on `main`.
3. **Anchor type** = LaunchAgent, not Daemon (scd never root; SE/keychain custody wants the user session; L0.1 KeepAlive holds).
4. **Recovery keep-alive** = its OWN SMAppService LaunchAgent **peer**, not superd's child — superd is gate-locked to one supervised target (scd), so a peer agent delivers L5.6 "separate/always-alive" without a superd product change (§4).
5. **scd packaging** = own nested `scd.app` (after Finding A showed a bare helper can't hold the keychain entitlement).

---

## 5. Findings surfaced (platform constraints the session frame did not anticipate)

**Finding A — bare nested helper + restricted entitlement = AMFI SIGKILL.** A bare Mach-O in `Contents/MacOS/` carrying `keychain-access-groups` is SIGKILLed (137) at exec — bare nested execs get no provisioning-profile coverage. Proven: same scd runs cold WITHOUT the entitlement, dies WITH it, even from `/Applications`. **Resolved** by repackaging scd as a nested `scd.app` (own embedded profile). This makes row 109's "four **bare** executables" partially obsolete — scd is a sub-bundle.

**Finding B — the app-sandboxed shell cannot drive SMAppService KeepAlive as wired.** `Anchors.register()` runs (creates its run dir in the sandbox container), but under `com.apple.security.app-sandbox`:
  - it **cannot spawn `/bin/launchctl setenv`**, so superd's install-location-specific env (`SUPERD_TARGET_CMD`, `SUPERD_RUN_DIR`) is never injected → an activated superd would `Fatalf` on missing required env and KeepAlive-thrash;
  - its run dir is inside the **sandbox container**, but superd (a non-sandboxed LaunchAgent) would use the real `~/Library/Application Support` — they wouldn't share a run dir.
  SMAppService registration produced a **disabled/pending** Login-Items (BTM) entry for the app. Closing criterion 3 needs a design decision, NOT more skeleton wiring (see §6).

---

## 6. Owed to later sessions

- **[criterion 3/5b] Resolve the sandbox × superd-env-injection design.** Options: (a) the shell is not app-sandboxed (it can then `launchctl setenv` + share `~/Library/Application Support`); (b) **superd self-resolves scd + run-dir from its own executable path** (a superd product change → routes through the loop) so no shell injection is needed; (c) bake config another way. Until then, SMAppService KeepAlive + recovery-survives-app-death are unobserved. Recommend (b): it also removes the fragile `launchctl setenv` and the committed-plist path-agnosticism gymnastics.
- **Provisioning wiring for the `-se-custody` DEFAULT.** The exit bar was exercised manually (`scd.app -se-custody -mission-key-file … SC_SE_ACCESS_GROUP=AJSNGY33QQ.com.superconductor.app`). The shell/provisioning flow must launch scd with `-se-custody` + the access group by default so SE custody is the shipped default, not just reachable.
- **`scripts/run.sh:214`** prints `cd app && swift run` — stale since `app/` was retired. Not touched (§4 + 24LOADOUT hazard). Routes through the loop.
- **Recovery shell polish** (L5.6): real wiring for Repair/Restart/Zeroize + a health dot; superd has no socket (file-driven), so "Restart from the lifeboat" needs a control channel. Deliberately absent this session.
- **GUI-client `/v1/ask` round-trip** (criterion 4 via the shell UI) — interactive confirmation; the wire is proven.

---

## 7. docs/00 §6 follow-up rows Dave owes (amendments to the ratified vehicle, row 2026-07-27)

The session honoured row 109's intent but three of its specifics changed under platform reality. Dave owes §6 rows recording:

1. **scd ships as a nested `scd.app`**, not a bare `Contents/MacOS/scd` — a bare helper cannot hold the keychain entitlement SE custody needs (Finding A). "Four executables" stands; "four bare executables in Contents/MacOS" does not.
2. **The recovery shell is superd's launchd PEER, not superd's child** — superd is gate-locked to one supervised target; row 109's "superd … launching … the recovery shell" is delivered as a peer LaunchAgent.
3. **The anchor is a LaunchAgent, not a Daemon** (recommendation ratified) — scd never root; user-session custody.

(Not an amendment, but recorded: SMAppService KeepAlive is owed pending the sandbox-injection decision, §6.)

---

## 8. Repo state

- 4 commits on `main`; `just tripwire` GREEN. `packaging/entitlements/`, `packaging/launchagents/`, `scripts/xcode/`, `scdHost/`, `superConductor/` (+ `.xcodeproj`) are the new/changed product surface.
- `/Applications/superConductor.app` left installed for inspection; a **disabled** Login-Items (BTM) entry for the app is pending — approve or remove it in System Settings › General › Login Items.
- Untracked working-tree leftovers unrelated to this session: two `drive-unmanned-*.log`, one scratch memory file (pre-existing).
