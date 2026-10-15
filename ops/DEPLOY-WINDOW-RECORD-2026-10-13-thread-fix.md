# Deploy window record — thread-memory fix (`24THREAD-P1`) installed 2026-10-13 20:09–20:12

On the operator's sentence in chat at 20:08 ("Stop superConductor, back it up, replace
/Applications/superConductor.app with the build at
/private/tmp/sc-release/dd-l37b/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it."). Executed by the operator's session hand. Pending note:
`ops/DEPLOY-PENDING-2026-10-13-thread-fix.md`.

| step | time | result |
|---|---|---|
| bootout `com.superconductor.superd`, `com.superconductor.recovery` | 20:09:22 | rc 0, rc 0 |
| GUI quit (osascript) | 20:09:22 | rc 0 |
| `scd` exit | 20:09:23 | CONFIRMED after 1 s |
| binary backup | 20:09:25 | `~/ops-backup/superConductor.app.20261013-2009`, `diff -rq` identical |
| store backup | 20:09:25 | `~/ops-backup/store.20261013-2009` (store.db, .dek, .mission), live hashes MATCH backup |
| old bundle moved aside | 20:10 | `~/ops-backup/superConductor.app.replaced-20261013-2009` |
| copy + compare | 20:10 | installed bundle identical to built bundle; `codesign --verify --deep --strict` ok |
| notarytool | 20:10:14–20:10:43 | id `cb4e5c93-d0a5-498a-852f-897abdd479d1`, **Accepted** |
| staple / validate / spctl | 20:10:44 | ok / ok / accepted, Notarized Developer ID |
| relaunch | 20:11 | GUI up; `superd` running; `scd` serving at a fresh port, NLI entailer and reranker active, pinned by the signed loadout |
| read on the glass | 20:12 | "connected · gpt-oss:20b"; Library **81 documents · 45,332 passages** (as before the install); returned to Ask |

Installed binaries (sha256, first 16): superConductor `90aef072f4aff07e`, scd `5f7e69eb4006a13e`, superd
`6410ea6e82610257`, superConductorRecovery `bc6720f267bf11ad` — identical to `/private/tmp/sc-release/built7.sha`.
Source: branch `release/l37-thread-fix-1013` at `7da49d359` (plain main at the time; main has since gained
the `downgrade_reason` wiring `e466f1949`, which is NOT in this install).

Not done: no question was asked on the installed appliance (the operator's own read); the store was not
opened by anything but the appliance itself. `/opt/homebrew/var/sc-entail` and `sc-rerank` untouched.

Rollback, on the operator's word: stop as above, then `~/ops-backup/superConductor.app.20261013-2009` back to
`/Applications` and `~/ops-backup/store.20261013-2009/*` back to the run dir.
