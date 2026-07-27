# Mutant: wal-accepts-post
**Target:** G-WAL-d (worth-a-look is PULL-only).
**Defect:** remove the `if r.Method != GET` guard so the endpoint answers POST too.
**Why RED:** the Tier-2 list must have no side-effecting/push channel — reading is the only way it surfaces
(docs/01 §2.4). G-WAL-d asserts a POST is 405; without the guard it serves 200 → RED. Certified RED 2026-07-27.
