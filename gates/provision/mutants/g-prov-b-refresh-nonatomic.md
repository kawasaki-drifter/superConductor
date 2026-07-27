# Mutant: g-prov-b-refresh-nonatomic
**Target:** G-PROV-b (loadout refresh atomicity).
**Defect:** write the incoming loadout DIRECTLY to the live loadout path, skipping the temp+validate+rename
(`os.WriteFile(s.loadoutPath, body, ...)`). No validation, no atomic promote.
**Why RED:** a malformed loadout now overwrites the live loadout. G-PROV-b sends `{not valid json` and
asserts the previous loadout file is byte-identical afterward (atomic/fail-closed). With the direct write it
is corrupted → RED. Certified RED 2026-07-27.
