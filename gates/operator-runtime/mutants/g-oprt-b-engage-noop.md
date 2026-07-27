# Mutant: g-oprt-b-engage-noop
**Target:** G-OPRT-b.
**Defect:** EngageOpAccess authorizes but never sets s.opAccess=true.
**Why RED:** a valid grant is accepted (200) but the state never flips — op-access is a hollow control; TestGOPRTb asserts the state reads engaged=true after. Certified RED 2026-07-27.
