# 24SIGN-P1 — Branch 1 measurement (valid-profile baseline + no-profile control)

**Run:** 2026-08-04, ~16:36 UTC (17:36 BST), on the dev box — macOS 26.5, go1.26.4 darwin/arm64,
real hardware. Operator-authorised (Dave), attended. ALL VERDICTS RUN, NOT READ.

**Why now, and why this is perishable.** The installed `scd.app`'s embedded profile
(`Mac Team Provisioning Profile: com.superconductor.app.scd`) expires **2026-08-04T19:49:18Z**
(measured by `security cms -D` on `/Applications/superConductor.app/Contents/MacOS/scd.app/Contents/embedded.provisionprofile`).
The valid-profile PASS below cannot be reproduced after that instant under this profile. Captured with
~3h14m of validity remaining.

## The experiment as scripted could NOT run — and that is the first result

24SIGN-P1's method is "re-sign under **Developer ID** and re-run the SE persistence gate." Precondition
check on the box:

```
security find-identity -v            -> 1 identity: "Apple Development: dave@davehill.org (DUQ6HW6GK5)"
Developer ID identities present       -> 0
```

**There is no Developer ID identity in the keychain.** A Developer ID Application certificate requires a
PAID Apple Developer Program membership; the `AJSNGY33QQ` chain here is a free Apple-Development account
(the SE gate's own header notes it stays free precisely by using Mac Development profiles). So the
Developer-ID question that CLOSES 24SIGN-P1 remains unanswerable until a paid enrolment mints a Developer ID
cert — an operator/financial action, not run here. Branch 1 instead captured the perishable baseline + the
mechanism control.

## Arm A — WITH the valid embedded profile (the perishable baseline)

Bundle: `SEPersistGate.app`, `CFBundleIdentifier=com.superconductor.app.scd` (matched to the profile's
app-id), entitlement `keychain-access-groups = [AJSNGY33QQ.com.superconductor.app.scd]`, signed
`Apple Development: dave@davehill.org (DUQ6HW6GK5)`, VALID `embedded.provisionprofile` copied in.

```
(proc 1) create     -> PUB …/SIG …  OK: permanent SE key created + non-extractable + signed   exit 0
(proc 2, FRESH) use -> SIG …        OK: found the PERSISTED key in a fresh process + signed    exit 0
(proc 3) delete     ->              OK: delete                                                 exit 0
(proc 4, FRESH) gone->              OK: key is gone after delete (crypto-shred)                exit 0
```

The persistent-custody property holds under this identity + a valid profile: a permanent SE key creates
with no `errSecMissingEntitlement`, is non-extractable, PERSISTS ACROSS PROCESSES, and crypto-shreds.

## Arm B — CONTROL: same binary, same identity, same entitlement, NO embedded profile

```
codesign OK (no profile embedded); confirmed: no embedded.provisionprofile in the bundle
(proc 1) create  -> exit 137  (SIGKILL) — AMFI refused the restricted entitlement with no profile
```

## What the two arms isolate

The ONLY variable between Arm A (pass) and Arm B (SIGKILL-137) is the presence of a valid embedded
provisioning profile. Identity, Team, entitlement, and binary are byte-identical across the two. Therefore:

- It is the **profile** that authorises `keychain-access-groups`; the signing identity alone cannot.
- 24SIGN-P1's mechanism is **confirmed on today's OS** (macOS 26.5), not inferred from the 2026-07-14 note.
- The consequence follows deductively: at `2026-08-04T19:49:18Z` the fielded custody path transitions from
  Arm A to Arm B — silently, offline, with no online renewal reachable. The silent-brick class holds.

## Cleanup

Test SE key deleted and `checkgone`-confirmed gone (no keychain residue). `/tmp/sign-exp-branch1`
artefacts are throwaway. No Developer ID cert created, no enrolment, no system settings changed.

## Status — UNCHANGED, and why

24SIGN-P1 stays **OPEN · OPERATOR/HARDWARE lane**. Branch 1 strengthened the finding (mechanism now
measured cold, baseline captured before it perished) but did NOT answer the field-signing question, because
the Developer ID experiment has no cert to run against. The finding closes only when a Developer ID identity
exists and Arm A is re-run under it WITHOUT a renewable profile (or with a long-lived Developer ID profile)
and the SE entitlement still holds. Status = Dave's.
