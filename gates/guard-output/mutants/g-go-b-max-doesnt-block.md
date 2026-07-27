# Mutant: g-go-b-max-doesnt-block
**Target:** G-GO-b.
**Defect:** maximum depth returns Blocked:false (passes unsafe operator-facing content).
**Why RED:** unsafe content at maximum depth is surfaced instead of withheld. Certified RED 2026-07-27.
