# Prepared: docs/05-REPO.md §8 change-log row for D-3 (delegated ruling, 2026-09-19)

Append ONE row to the table in `docs/05-REPO.md` §8. Do not edit §2's text. Applied by the reviewer lane in
the arc that lands the A05 exemption (DECISIONS-LOG D-3, binding 3); the operator applies it if a hook
refuses.

```
| 2026-09-19 | **§2's Python zoning governs the product tree; `ops/<name>-evidence/` archives and `eval/` are outside it.** Delegated ruling D-3 (`ops/conductor/DECISIONS-LOG.md`), NOT operator-reviewed; reopens at operator word. | `TestA05_PythonZoning` walked the whole tree and reddened on 17 archived probe scripts under `ops/24RETR-P19/P20/P21-evidence/` (12 committed, frozen and read-only to every conductor role). §2's rule protects the shipped tree and the self-heal path (`01-ARCHITECTURE.md` §5.3; §6 "dev Python never ships"); no product or build path reads `ops/`, measured. The gate had also skipped `eval/` without the doc saying so — recorded here so the gate is not ahead of the document. The exemption is exact-segment (`ops/*-evidence/` only) and gated both ways: Python under `cmd/ services/ api/ core/ app/` or under `ops/` outside an `-evidence` dir still fails, and a gate asserts the product tree names no `ops/` path. |
```
