# 24SIGN-P1 — Developer ID field-signing resolution plan

**Mode: OPERATOR/HARDWARE lane, ATTENDED.** This file is a plan and a procedure, not a gate and not
code — it decides nothing (docs/03 §2). It records what today's Branch-1 run measured, what the
Developer ID model is (sourced from Apple), the experiment that CLOSES the finding, and the
packaging/opsec decisions that shipping to operators forces. Status stays Dave's until the experiment runs.

**Authority:** `docs/00` §3 (no silent brick) and §5 (no terminal, ever) > `docs/02` > this file.
The finding is `OPEN-FINDINGS` `24SIGN-P1` (HIGH), OPERATOR/HARDWARE lane, adjudicated OPEN-STANDING.

---

## 1. WHERE WE ARE (measured, not assumed)

**The mechanism is confirmed cold (Branch 1, 2026-08-04, REPORT-24SIGN-P1-BRANCH1-2026-08-04.md).**
On the dev box, macOS 26.5, two byte-identical bundles differing only in the embedded profile:
- valid embedded profile → the persistent SE key cycle (create/use/delete/checkgone) all exit 0; SE
  custody PERSISTS ACROSS PROCESSES.
- NO embedded profile → AMFI SIGKILL-137 at exec.

So the **profile** authorises `keychain-access-groups`, not the identity. The installed `scd.app`'s
`Mac Team Provisioning Profile: com.superconductor.app.scd` expires 2026-08-04T19:49:18Z; after that the
fielded custody path transitions from the first state to the second, silently, offline, unrecoverable.
That is the finding, now deductive rather than predicted.

**The Developer ID experiment itself has not run:** `security find-identity` shows ZERO Developer ID
identities. A Developer ID Application cert requires a PAID Apple Developer Program enrolment; the
`AJSNGY33QQ` chain today is a FREE Apple-Development account. Branch 1 captured the still-valid baseline
the eventual Developer ID run will be compared against.

---

## 2. THE DEVELOPER ID MODEL — TWO CLOCKS, NEITHER INSIDE A FIELD HORIZON

Sourced from Apple (developer.apple.com/support/developer-id and /help/account/certificates), 2026-08-04:

- **Developer ID Application certificate:** valid 5 years. Critically, an app compiled while the cert was
  valid keeps running for users AFTER the cert expires — a live cert is needed only to sign NEW builds.
  So the cert clock governs the BUILD MACHINE, not the operator's box.
- **Developer ID provisioning profile** (needed ONLY if the SE path counts as an "advanced capability" —
  see §3): generated after 2017-02-22 → valid **18 years** from creation, independent of the cert. It is
  evaluated at install AND AT EVERY LAUNCH — the same per-launch mechanism that bricks us today, but the
  horizon is 18 years, not 7 days.

The finding is a clock INSIDE the field horizon. Developer ID moves both clocks OUTSIDE it. That is the
whole reason it is the field-signing strategy.

---

## 3. THE OPEN FORK: does the SE path need a Developer ID profile at all?

Two outcomes, both survivable, and which one holds is the experiment:

- **Outcome A — no profile needed.** The team-prefixed `keychain-access-groups` entitlement is honoured
  under a Developer ID signature with NO embedded profile. Then there is NO per-launch profile check at
  all: the box runs offline indefinitely, only the compile-time cert validity ever mattered. The finding
  essentially dissolves.
- **Outcome B — Developer ID profile needed.** Keychain access is treated as an advanced capability
  requiring a Developer ID provisioning profile, checked every launch. Then embed the 18-year profile;
  the silent-brick horizon becomes 2044, not next week.

Apple's docs name CloudKit explicitly as needing a Dev ID profile and are not explicit about
keychain-access-groups, which is why this is an EXPERIMENT and not a lookup.

### 3.1 THE EXPERIMENT (run when a Developer ID cert exists)

Precondition (operator/financial, NOT done by Claude): enrol in the paid Apple Developer Program, mint a
**Developer ID Application** certificate, install it in the keychain. Confirm:
`security find-identity -v -p codesigning | grep "Developer ID Application"` returns it.

Then, mirroring Branch 1 exactly so the comparison is one-variable:

1. **Arm A′ — Developer ID, NO profile.** Sign `SEPersistGate.app` (or the real `scd.app`) with the
   Developer ID Application identity + `keychain-access-groups=[AJSNGY33QQ.com.superconductor.app.scd]`,
   NO `embedded.provisionprofile`. Run create/use/delete/checkgone.
   - all exit 0 ⇒ **Outcome A**. The SE path needs no profile under Developer ID. Finding closes.
   - SIGKILL-137 ⇒ go to Arm B′.
2. **Arm B′ — Developer ID + 18-year profile.** Create a Developer ID provisioning profile in the portal
   authorising the keychain group for `com.superconductor.app.scd`, embed it, re-sign, re-run the cycle.
   - all exit 0 ⇒ **Outcome B**. Record the profile's 18-year expiry; the horizon is now out of field range.
3. Read the profile/entitlement state off the box (`security cms -D`, `codesign -d --entitlements -`) and
   record the expiry date reached, so the "no clock inside the horizon" claim is a measured fact.

Compare against Branch 1's still-valid Apple-Development baseline: the ONLY thing that should change is the
signing identity (and, in B′, the profile's expiry horizon). Same persistence property, same instrument.

---

## 4. SHIPPING TO OPERATORS — THE OFFLINE PIPELINE

All Apple-talking happens on YOUR ONLINE BUILD MACHINE; the operator's box never phones home.

1. **Sign** `superConductor.app` (and the nested `scd.app`, and the four executables) with the Developer
   ID Application identity, hardened runtime, the SE entitlement, and (if Outcome B) the 18-year Dev ID
   profile embedded.
2. **Notarize** — submit the signed build to Apple's notary service (`notarytool`). Apple scans for
   malware and issues a ticket. (Opsec note: this UPLOADS the compiled artifact to Apple — see §6.)
3. **Staple** the ticket to the artifact (`xcrun stapler staple superConductor.app`). This is the
   load-bearing step for an air-gapped box: with the ticket embedded, Gatekeeper verifies OFFLINE. Without
   stapling, first launch needs network and fails on an air-gapped box.
4. **Deliver** the stapled artifact to the operator by whatever offline channel (image, USB). On the
   operator's box Gatekeeper checks the stapled ticket + Developer ID signature with no network; the app
   runs; the SE custody path works per Outcome A/B; nothing expires inside the horizon.

### 4.1 THE PACKAGING CONSTRAINT THAT HITS OUR ARCHITECTURE

**You cannot staple a bare Mach-O or a `.zip`** (Apple DTS: stapling unsupported for Mach-O; staple a
`.pkg`, `.dmg`, or `.app` bundle instead). superConductor shipping as ONE signed `superConductor.app` is
exactly right: the `.app` is a stapleable container, so the nested `scd.app` and the four executables ride
under the bundle's stapled ticket. If delivery ever moves to an installer, staple the `.pkg`/`.dmg` too.
NEVER hand operators a zipped Mach-O and expect offline first-launch — that is the one packaging shape that
silently reintroduces a network dependency on an air-gapped box, i.e. re-opens this very finding by a
different door.

### 4.2 VERIFICATION (wire into the build so it fails CLOSED)

- `spctl -a -vvv superConductor.app` → must report a notarized Developer ID source. Anything else
  (unnotarized, rejected, CSSM error) fails the build.
- `codesign -v --deep --strict superConductor.app` → clean.
- `xcrun stapler validate superConductor.app` → ticket present.
- Re-run the SE persistence gate on the SIGNED, STAPLED artifact (not a fresh test bundle) to prove the
  shipped thing itself holds custody.
- Record the embedded profile expiry (if Outcome B) so a reviewer can see the horizon is out of range.

---

## 5. WHAT CLOSES 24SIGN-P1

- [ ] Paid enrolment + Developer ID Application cert exists (operator; financial action).
- [ ] Arm A′ run: Developer ID + NO profile → cycle result recorded (Outcome A or → B′).
- [ ] If B′: 18-year Dev ID profile embedded, cycle green, expiry date read off the box and recorded.
- [ ] The SIGNED+NOTARIZED+STAPLED shipping artifact passes the SE persistence gate AND `spctl`/`stapler`
      checks.
- [ ] The profile/entitlement horizon is a MEASURED fact showing no clock inside the field horizon.
- [ ] `OPEN-FINDINGS` `24SIGN-P1` Status set to CLOSED by operator, struck with the outcome (A or B) and
      the measured horizon; the no-silent-brick claim (`docs/00` §3) rests on measurement, not assumption.

## 6. OPSEC DECISION POINTS (name them; do not let them be discovered later)

1. **Notarization uploads the compiled artifact to Apple.** It is a malware scan, not source disclosure,
   and the notarized binary you get back is the one you control — but for a national-security field tool
   with opsec as a hard requirement, "the build leaves the building and goes to Apple" is a real fact
   about the pipeline. Decide deliberately what is in the submitted binary, rather than discovering the
   upload later.
2. **An air-gapped box opts out of revocation.** Apple can issue a revocation ticket to block a notarized
   app, and macOS checks for revocations in the background — a check a fielded box never performs. Downside
   for most shops; arguably a FEATURE here (Apple cannot remotely brick a field box) — but it is a choice,
   so record it as one.
3. **The `superPowers` boundary and PolyForm licence are unaffected by signing** — signing is delivery,
   not code; nothing here references or bundles the ATAK-plugin repo. Stated so a future author does not
   reach for it while wiring the build.

## 7. NOT IN THIS PLAN
No code fix (there is nothing to fix — this is a signing-strategy decision). No L5, bundle, or GROUND work.
The Developer ID experiment is the only thing that moves the Status, and it needs the paid cert first.
