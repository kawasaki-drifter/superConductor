# Mutant: wal-nil-not-empty
**Target:** G-WAL-b (empty record ⇒ [], never null).
**Defect:** declare `var rows []walRow` (nil) instead of `[]walRow{}`, so an empty record marshals to `null`.
**Why RED:** null is not an empty list — a client can't tell "no entries" from "field absent", and it invites
a fabricated-fallback. G-WAL-b asserts the body is not `null`; nil → RED. Certified RED 2026-07-27.
