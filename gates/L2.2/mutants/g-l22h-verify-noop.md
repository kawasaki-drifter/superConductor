# mutant: g-l22h-verify-noop (verified RED 2026-07-26)

Neuter VerifyRecord (`if true { return nil }`) and G-L2.2h MUST fail: a raw-DDL row deletion goes
undetected, the gate asserts "the record is not tamper-evident". Proven RED then GREEN on restore. The
gate observes the real effect (a deleted row breaks the hash chain), not a return value.
