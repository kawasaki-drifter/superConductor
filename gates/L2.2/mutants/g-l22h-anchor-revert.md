# mutant: g-l22h-anchor-revert (24REC-P2 teeth, verified RED 2026-07-27)

Revert the anchor cross-check in VerifyRecord (`if true { return nil }` before the 24REC-P2 block) — the
pre-fix state. Result verified live on the box:
- TestG_L22h_MiddleDeletionDetected  → GREEN (the in-record hash chain catches middle deletion independently)
- TestG_L22h_TailTruncationDetected  → RED  (anchor gone: "TAIL-TRUNCATION ... was NOT detected — the exact hole audit F1 named")
- TestG_L22h_FullWipeDetected        → RED  ("a FULL WIPE verified clean — wiped==cold")
- TestG_L22h_DropTableDetected       → RED  ("DROP TABLE + reopen-empty verified clean")
Proves the anchor is genuinely load-bearing for the two cases the chain cannot see. This is the mutant the
2026-07-26 close MISSED: the old g-l22h-verify-noop only proved VerifyRecord wasn't a literal no-op, and the
old gate only tested middle deletion — so tail-truncation and wipe passed undetected (audit F1). The fix +
these cases + this mutant close that hole with teeth.
