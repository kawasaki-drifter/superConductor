# SESSION — bundle skeleton (Track B, session 1 of L5)

**Mode: ATTENDED.** This is not the unmanned loop. Dave is present and is the reviewer: he holds the pen on
`gates/`, adjudicates every acceptance, and makes every judgment call. You (Claude Code) build. The loop's
discipline transfers here in exactly one place — the wire seam — and its prohibitions transfer everywhere:
you never write `gates/` (in its entirety — `PROMPT-BUILD.md` §3), never edit `docs/00`–`02`, never touch
deferred items (`BUILD-QUEUE.md` NOT-QUEUED table).

**Authority:** `docs/00-PRODUCT.md` (§6 rows 2026-07-27: delivery vehicle + v1.0 set, commit `d29016b`) >
`docs/02-DELIVERABLES.md` > this file. If this file contradicts them, this file is the bug — stop and say so.

---

## §1 — The goal, one sentence

At session end, a **signed `superConductor.app`** (Team `AJSNGY33QQ` — migrating to the paid Developer ID team, see §6) contains four executables — SwiftUI
shell, `scd`, `superd`, and a minimal recovery shell — where `superd` is the launchd KeepAlive anchor
(SMAppService) launching `scd -se-custody` and the recovery shell from bundle paths, the EXISTING Ask client
works unmodified against the bundled scd, and killing the app leaves the recovery shell alive.

This session converts the project's largest remaining spec departure (PBKDF2 shipping default) into history:
`-se-custody` exercised as the default **from inside the bundle** is the exit bar, not a stretch goal.

## §2 — Concrete shape

1. **One project.** `v3/v3.xcodeproj` becomes `superConductor.xcodeproj` at repo root (or stays in place —
   Dave's call in-session; one project either way). Absorb `app/Sources/superConductorApp/` (App, AskClient,
   Answer, Wire — 4 files, working SSE client) as the shell target's sources. Delete the template
   `ContentView.swift`/`v3App.swift` scaffold. `app/` afterwards contains nothing the project doesn't own.
2. **Four targets.** (a) `superConductor` — the SwiftUI shell (existing Ask client, untouched behaviour);
   (b) `scd` and (c) `superd` — external-build-system targets invoking the EXISTING Go builds (respect
   `SCD_BUILD_TAGS`; see §5 hazard 1), products copied into `Contents/MacOS/`; (d) `superConductorRecovery` —
   a new, deliberately minimal SwiftUI executable: one window, three actions (Repair · Restart · Zeroize),
   hold-to-confirm stubs wired to superd's socket + the operator-auth endpoints, nothing else. Skeleton
   fidelity: the window exists, is launched by superd, survives the app dying. Polish is a later session.
3. **launchd anchoring.** superd registered via `SMAppService` — **as a LaunchAgent, not a Daemon**
   (recommendation, Dave ratifies in-session): the box is single-operator, scd must never run as root, and
   SE/keychain custody wants the user session. KeepAlive stays satisfied (docs/02 L0.1). The agent plist is
   an **in-repo governed artifact** embedded at `Contents/Library/LaunchAgents/` — this discharges the 21-F1
   uncommitted-plist residual. superd's child-spawn paths point into the bundle.
4. **Signing + custody.** Hardened runtime; keychain-access-group entitlement on scd (and only scd);
   Go binaries codesigned as part of the bundle build. Then run the provision path with `-se-custody`
   INSIDE the bundle: mission key SE-wrapped, PBKDF2 not exercised.

## §3 — Exit criteria (each observable, run in order)

- [ ] `xcodebuild` produces a signed `superConductor.app`; `codesign --verify --deep` passes; all four
      executables present and individually signed.
- [ ] `just tripwire` GREEN before the first commit and after the last — the dev path (`run.sh`, gates,
      loop) is untouched collateral, not a casualty.
- [ ] SMAppService registers superd; `launchctl print` shows it KeepAlive; scd and recovery shell are its
      children, launched from bundle paths.
- [ ] The bundled shell completes a real `/v1/ask` round-trip against the bundled scd (existing wire,
      existing client code).
- [ ] `kill -9` the shell → recovery window still present; `kill -9` scd → superd respawns it (the L0
      supervisor observed in the shipped shape).
- [ ] Sealed provision with `-se-custody` succeeds from inside the bundle; the PBKDF2 branch is not taken.
- [ ] Session report (`REPORT-BUNDLE-SKELETON.md`): what landed, decisions Dave made in-session (agent-vs-
      daemon, project location), holes owed to later sessions, and the docs/00 §6 follow-up row Dave owes if
      any in-session decision amends the ratified vehicle entry.

## §4 — NOT in this session

No L5.3–L5.6 UI. No Ask-client features. No asr. No touching `gates/`, `docs/00`–`02`, deferred items, or
`run.sh`'s existing behaviour. No second wire seam — the shell stays a plain client. If the bundle work
reveals a product defect in scd/superd, STOP and report; product fixes route through the loop, not here.

## §5 — Known hazards, from this repo's own history

1. **The 24LOADOUT lesson (three findings from one rewrite).** run.sh was once rewritten "believing it
   empty" and silently broke two observers. The bundle ADDS a boot path; it rewrites nothing. Any temptation
   to "clean up" run.sh or the Go build invocations is out of scope by that precedent.
2. **Codesigning Go binaries** inside app bundles: hardened-runtime + entitlement inheritance is fiddly;
   sign inside-out, verify per-executable, and treat a working `codesign --verify --deep` as a checkpoint
   commit, not a detail.
3. **SMAppService requires the app to be where launchd can bless it** — test from a real install location,
   not only the DerivedData build product.
4. **The recovery shell will tempt you to grow.** Its value is what it lacks. Three actions, one window.

## §6 — Team-ID migration (free `AJSNGY33QQ` → the paid Developer ID account)

The `AJSNGY33QQ` chain throughout this repo is a **free Apple-Development account** — the stopgap that is
itself the silent-brick source (7-day profiles, no Developer ID; see `24SIGN-P1`). The product's real
distribution identity is the **paid Apple Developer Program account** (a *separate* Apple ID — deliberate
compartmentalisation). This session swaps to it. It is **config + docs, not architecture**: the runtime code
was built for it (`SC_SE_ACCESS_GROUP` override), so no Go changes.

Once you have the new Team ID string (Apple Developer → Membership → Team ID):

1. **Entitlements** — `packaging/entitlements/scd.entitlements`: `keychain-access-groups` value
   `AJSNGY33QQ.com.superconductor.app` → `<NEWTEAMID>.com.superconductor.app`. (`superConductor.entitlements`
   too; superd + the recovery shell carry **no** keychain group — leave them.)
2. **Xcode signing** — `superConductor.xcodeproj/project.pbxproj`: 8× `DEVELOPMENT_TEAM = AJSNGY33QQ` → the new
   Team ID, and switch the signing style from Apple **Development** to **Developer ID Application** + enable
   notarisation. This is what buys the ~15-year profile (`24SIGN-P1`).
3. **Runtime access group** — no code change; the bundle's launch env sets
   `SC_SE_ACCESS_GROUP=<NEWTEAMID>.com.superconductor.app` (`cmd/scd/provision.go:35`). Confirm it's carried.
4. **Provisioning profile** — generate a **Developer ID** profile under the new team that *authorises*
   `keychain-access-groups`; embed as `Contents/embedded.provisionprofile`. Confirm its ExpirationDate is
   ~15 years out (the whole point of the move).
5. **Docs + gate contracts** — update `AJSNGY33QQ`: `docs/05 §5` (SE identity), `docs/00:109` (delivery team),
   `gates/SPINE/CONTRACT.md`, `gates/L2.3/CONTRACT.md`. (The PolyForm licence "Team `AJSNGY33QQ`" is a
   *licensing* label, separate from signing — operator's call whether it moves.)
6. **Re-proof (the exit gate)** — re-run `scripts/se-persistent-hardware-test.sh` under the
   Developer-ID-signed, notarised bundle on the new team: provision → reopen in a fresh process → shred →
   reopen-fails-closed. The mechanism is already proven this session on the free chain; this re-confirms it on
   the new identity **and, for the first time, against the ~15-year profile**. Confirm `ClaimsKeychainEntitlement`
   now reads TRUE (signed + entitled) so SE custody is the LIVE default, not the dev-PBKDF2 fallback.
7. **Notarise + staple** — `xcrun notarytool submit` + `xcrun stapler staple` so the `.app` launches cleanly
   on any field Mac.

When 1–7 pass: `24SIGN-P1`'s field-signing experiment is DONE (silent-brick resolved by profile lifetime),
`24WIRE-P1`'s SE-default runs for real, and Phase-4 (veto activation via `UseEntailer`, the verbs answering)
is unblocked. This is the critical-path unlock four findings converge on.
