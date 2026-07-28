// Build-time placeholder — NOT shipped, NEVER run. Xcode's compile/link phase produces this as
// scd.app's main executable so Xcode can provision + embed the com.superconductor.app.scd provisioning
// profile and code-sign the bundle with the keychain-access-group entitlement. A build-phase script
// (scripts/xcode/build-scd-app.sh) then OVERWRITES this executable with the real Go scd binary BEFORE
// Xcode's CodeSign, so the shipped scd.app main executable is scd (Go) — profile-covered, which is what
// AMFI requires to authorise scd's Secure-Enclave DEK custody (a bare Contents/MacOS helper is SIGKILLed).
print("scd host placeholder — replaced at build time by the Go scd binary")
