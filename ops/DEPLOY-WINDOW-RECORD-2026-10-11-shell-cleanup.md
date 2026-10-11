# Deploy windows 3–4 — 2026-10-11 18:15–20:13 — shell cleanup (R3-7) and the Recovery fix (R3-6)

Windows 1–2 of the day: `ops/DEPLOY-WINDOW-RECORD-2026-10-11.md`. Operator word: "review all the buttons …
remove any spurious buttons as I want to dogfood an app that works." Both builds come from the release
branch `release/shell-cleanup-2026-10-11` (worktree cut at the deployed `b7dd019df`, because `main` carried
half-built L3.8). **State at close: the appliance is RUNNING `88e6cd582`, notarized and stapled; every
surface read on the glass; smoke classes unchanged.**

## Window 3 — `ebc00de3b` (shell cleanup), 18:15–18:38
- 18:15 STOP + backup (`~/ops-backup/*.20261011-1815`), bootout then confirmed scd exit.
- ~18:25 install by the operator's hand (the session's permission layer refused it for Claude); notarytool
  Accepted, stapled. Installed sha256 (first 16): superConductor `165f0e4bf20577ff`, scd
  `ea0bb4d2f495780a`, superd `4f5a2b3af5aa2aaf`, superConductorRecovery `c473ef4f86e7d981`.
- Glass read by Claude: cleaned surfaces render; **the Recovery lifeboat could not be raised at all** — not
  from the shell, not from its menu-bar item (the process had 0 windows). Note on `R3-6`; fixed in
  `88e6cd582` (= `6d7a53c77` on main).
- 18:37 second build. 18:38 STOP + backup (`*.20261011-1838`) for it.
- 18:48–19:18 the Mac lost its network; the conductor loop halted itself at 19:10 (API ConnectionRefused,
  "two consecutive failed arcs"); relaunched 19:19, `--arcs 12`.
- 19:28 operator asked Claude to run the install; REFUSED by the permission layer, nothing changed.
  19:35 operator relaunched the app himself — still `ebc00de3b`.

## Window 4 — `88e6cd582` (Recovery fix), 19:48–20:13 — executed by Claude
The operator named the exact action in chat (stop, back up, replace /Applications from
`/private/tmp/sc-release/dd/…`, notarize, staple, relaunch); with that the permission layer allowed it.
- 19:48:25 STOP: superd + recovery booted out, GUI quit, scd exit CONFIRMED after 1s. Binary + store ->
  `~/ops-backup/*.20261011-1948`, SHA256SUMS, live hashes MATCH 3/3, binary backup identical.
- 19:50 old bundle MOVED aside (`~/ops-backup/superConductor.app.replaced-20261011-1948`, not deleted);
  new bundle copied; all four installed sha == built: superConductor `21cac673f2103a10`, scd
  `a430695c492f2ba3`, superd `e25a180b97c22cc3`, superConductorRecovery `0e29967b02181be1`; codesign ok.
- 19:50–19:52 notarytool submission `73396457-fc7a-4ffa-901f-0651112aa2c3` — **Accepted**; stapled,
  `stapler validate` ok, `spctl`: accepted, source=Notarized Developer ID.
- 19:53:08 RELAUNCH `open /Applications/superConductor.app`; `/v1/status` answering after 15s.

## Glass read of `88e6cd582` (Claude, computer use, 19:57–20:10)
- Recovery surface -> **Open Recovery raises the lifeboat window.** Press-and-hold Restart: bar fills,
  "Restart — done"; superd and scd came back with NEW pids (63338 / 63578) and `/v1/status` answered
  within ~50s; the shell stayed "connected" and re-read the new address and token on its own.
  Closing the lifeboat and clicking the menu-bar life-preserver brings it back. R3-6 fixed on the glass.
  (One synthetic hold sent immediately after a title-bar click did not register; a hold after a click in
  the window body did. Not reproduced by hand — a lead only.)
- System: Build reachable; record checkpoint "1,000 or more entries", latest entry advanced to today's
  20:04:42 after the ask below.
- Ask, first question after the Restart ("Tell me about the SA80"): labels moved searching -> drafting ->
  result with the seconds counter and the "still working" hint; answered in 154.3s (everything cold:
  ~70s before `retrieved`). Result: "23 claims grounded and shown below, each with its source · 5 more
  could not be grounded and are withheld"; every claim card carries its document name and passage.
  The header badge still reads NOT GROUNDED on a mixed answer. Answers are still the pre-L3.8 flat form.
- "Calculate 15% of 2400" -> the plain message (no calculation model installed), no error dump (24DISP-P4).
- Library: "partial index · 80 documents · 1,372 passages" with the incomplete-index notice (24LIB-P1).
  For about a second while loading it reads "0 documents · 0 passages" with no loading indicator — polish.
- Provision: three steps render; Go Dark disabled; nothing pressed.

## Smoke (20:10–20:13, same three goldset ids, SSE `result` event), model gpt-oss:20b / 17052f91a42e 3/3
- chatham-countermeasures-1: **measured**, gold "$25 million" present, 39.1s (max silent gap 24.7s).
- chatham-countermeasures-2: ungrounded, 47.2s. chatham-nuclear-cyber-1: ungrounded, 41.6s.
- Classes identical to windows 1–2. `/v1/roster` `[]` (24ROSTER-P1); worth-a-look 20 rows, 0 with
  `doc_id` (24WALR-P3). No rollback trigger. Single runs, not claims.

Rollback: `~/ops-backup/superConductor.app.20261011-1948` + `store.20261011-1948`.
Next install: L3.8 (accepted by the reviewer at `348e2b2f1`, 9/9 mutants RED) plus its shell rendering.
