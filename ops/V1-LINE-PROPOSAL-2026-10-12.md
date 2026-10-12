# A v1 line through the open HIGH findings — proposal, 2026-10-12

> **ACCEPTED 2026-10-12 18:14** (operator word in chat: "accept the v1 line"), read by the session hand as
> accepting it with the four changes recommended at 18:12. The line as pinned, with those changes, is
> `ops/conductor/ADDENDUM.md` section 4, top pin. Where this file and the pin differ, the pin governs.

Written by the operator's session hand at the operator's question ("How much work do we have left?").
A proposal, his to overrule. Nothing here changes a ledger row's status.

## How this was made, and how far to trust it

`OPEN-FINDINGS.md` has 318 rows. 88 of them read HIGH with a status that begins OPEN. Each of those 88 was
sorted by reading its headline and the head of its status — **not by re-running anything**, except where a
row is marked "seen" below, which means the session hand observed the thing on the appliance or measured it
today. A first pass: good enough to count with, not good enough to close a row on.

| bucket | rows | what it means |
|---|---|---|
| A — blocks dogfooding | 21 | the operator meets it on the glass, or it stops him using the app for real questions |
| B — blocks a real deployment | 28 | security, integrity and trust-path properties; not felt while dogfooding on his own Mac |
| C — the loop's own machinery | 21 | rails, ledger hygiene, mutant apparatus, the bus, the eval runner |
| D — reads OPEN, looks done | 18 | the row's own text records a later acceptance, or the fix is installed and seen working |

## A — blocks dogfooding (21)

One stream, eleven rows: **the qualifier hole and the over-refusal it opened** — `24GROUND-P41`, `P42`,
`P43`, `P44`, `P45`, `P46`, `P47`, `P48`, `P49`, plus the two retrieval rows it leans on (`24RETR-P2`
aggregation questions answered as if the corpus were empty; `24RETR-P3` the retrieval funnel). Measured
today on real answers (13 true claims, 3 correct refusals, real entailer): 4 → 7 → 9 admitted over three
fix rounds (11 with the generator's typographic hyphens folded), refusals 3 of 3 throughout, `gates/L3.8`
still red. Until it closes the installed build leaves the qualifier fix out.

The rest:
- `24PERF-P1` — a long question takes minutes before a word appears (seen).
- `R3-5` — an ask dies with a raw error when the stream is silent for 60 s (seen 2026-10-11).
- `24WALR-P3` — worth-a-look links do nothing (seen 2026-10-11).
- `24SELF-P2`, `24RETR-P1` — the appliance cannot be asked about itself in natural words.
- `24DISP-P4` — a calculation-shaped question gets HTTP 503.
- `24INGEST-P7` — ingest skips subfolders and replaces the whole corpus.
- `24INGEST-P2`, `P3`, `P4` — ingestion faults on tables and filesystem metadata (not re-checked; the
  equipment list's table rows are separate passages on the appliance today, so `P3` may be partly done).
- Not a finding, same bucket: thread memory (`L3.7`, pinned today).

## B — blocks a real deployment (28)

- Injection defence not on the served path: `24INJ-P1`.
- The record's tamper evidence: `24REC-P2`, `P10`, `P11`, `P17`, `P18`.
- Seal and zeroize wiring: `24WIRE-P1`, `24WIRE-P2`, `24ZERO-P1`, `24PROV-P6`, `24BUNDLE-P1`.
  (`24WIRE-P1` may be stale — the installed daemon runs with `--se-custody` — but it was not re-checked.)
- Availability under bad input: `24COST-P1`, `24COST-P7`.
- Content guard: `24REDACT-P4` (and `24MBOM-P2`, MED: the guard model is pinned by nothing).
- Grounding invariants beyond today's stream: `24GROUND-P14`, `P28`, `P30`, `P33`, `P34`, `P35`,
  `24ENTAIL-P4`.
- Retrieval and verifier limits: `24RETR-P4`, `P6`, `P11`, `P16`, `P20`.
- Corpus text reaching error messages: `24SCAN-P1`, `24SCAN-P3`.

## C — the loop's own machinery (21)

`24LEDGER-P3`, `P4`; `24CONF-P9`, `P11`, `P16`, `P23`, `P28`, `P29`, `P30`, `P31`, `P32`, `P33`, `P34`, `P35`,
`P36`, `P37`; `24BUS-P1`, `P4`; `24D0-P1`; `24TRIP-P25`; `24SELF-P1`.

Two of these are worth doing soon because they cost product time: `24CONF-P37` (the commit-time rail runs
no grounding gate — an accepted gate sat red on main for six hours today) and `24CONF-P28` (the mutant
sweep can destroy an unrelated file).

## D — reads OPEN, looks done (18)

`24LIB-P1` (accepted r257; seen on the glass), `24L38-P1`, `P2`, `P3` (prose answers installed and seen;
`P3`'s fix is still ungated), `R3-6` (Recovery opens; seen), `R3-7` (the control audit; its cleanup is
installed), `24INV-P3` (fixed `67a6a8828`), `24LIVE-P1` (guard in force; `D-33` amended the ruling),
`24GROUND-P4`, `P9`, `P23`, `24ENTAIL-P1`, `P2`, `24REC-P4`, `24CONF-P18`, `24EVAL-P3`, `24RETR-P21`, `P25`
(each row's own status text records a closure or acceptance after the word OPEN).

A reviewer or adjudicator pass that only re-statuses these would take 18 rows off the HIGH count.

## The proposal

1. **v1 = bucket A closed, plus L3.7.** That is the dogfood line. At today's pace: the grounding stream is
   the long pole; everything else in A is a day or two of loop time.
2. **Bucket B is the next milestone, not part of v1** — "safe to put in front of someone else". It is the
   largest bucket and most of it predates September; it needs its own ordering.
3. **Bucket C runs behind product work**, except the two rows named above.
4. **Bucket D gets one hygiene pass** so the ledger's count means something.

## Why the count did not fall today

Accepted today: `24LIB-P1`, `G-BKP`, `G-FPR`, `G-PCX`, `G-FRA`, `G-HOS`. Filed today: about twenty rows.
Most of the new rows are the grounding stream finding the next hole in the last fix. That is the loop
working as designed — and it is why a line has to be drawn by a person: the prover will always find
another row.
