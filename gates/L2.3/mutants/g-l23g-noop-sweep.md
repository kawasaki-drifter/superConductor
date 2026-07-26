# mutant: g-l23g-noop-sweep (verified RED 2026-07-26)

Neuter SweepOrphanedScratch (skip the diskutil force-unmount, `if true { continue }`) and G-L23g MUST
fail: the orphaned /Volumes/sc-* fixture stays mounted, its plaintext WAL survives, and the gate asserts
"orphan still mounted after sweep — plaintext survives". Proven RED then GREEN on restore. The gate
observes the real effect (volume gone) not the function's return value.
