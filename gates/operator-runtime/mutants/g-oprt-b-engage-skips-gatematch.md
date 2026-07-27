# Mutant: g-oprt-b-engage-skips-gatematch
**Target:** G-OPRT-b2.
**Defect:** EngageOpAccess calls auth.Verify directly, skipping the s.authorize gate-match.
**Why RED:** a valid Zeroize-gate grant now engages op-access — the S.4 cross-gate-replay defense is broken; TestGOPRTb2 sends a Zeroize grant + asserts refusal. Certified RED 2026-07-27.
