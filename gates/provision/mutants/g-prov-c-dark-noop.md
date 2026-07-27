# Mutant: g-prov-c-dark-noop
**Target:** G-PROV-c (dark closes the provisioning window).
**Defect:** dark returns 200 but does NOT set the provisioning-window flag (`s.provisioningDark.set()` removed).
**Why RED:** the window stays open. G-PROV-c asserts a post-dark refresh REFUSES (non-2xx); with the no-op it
still returns 200 → RED ("the provisioning window did not close"). Certified RED 2026-07-27.
