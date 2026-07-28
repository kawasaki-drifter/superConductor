# FLIP WORKSHEET — 2026-07-28

> **EXECUTED 2026-07-28 under delegated adjudication (docs/00 §6 row of this date).** All suggested verdicts
> applied. VERIFY rows resolved by execution before closing: 24PROV-P2 (G-REOPEN-e/g in tripwire),
> 24PROV-P3 (G-REOPEN-f exists, reviewer-authored), 24REDACT-P2 (G-GO-wire-f/g/h mutant-certified,
> per-token screen verbs.go:328). 24REDACT-P3 (omitted from the draft) closed on the same run evidence.
> Zero rows ruled open-and-queued.

**What this is:** every OPEN-FINDINGS row lacking a final operator word, with the claim, the closure
evidence, and a SUGGESTED verdict. The suggestions are the reviewer-assistant's (drafted in the
architecture-review session); **the verdicts are Dave's** — append yours to each row's Status cell in
`OPEN-FINDINGS.md`, then tick here. House form: `**CLOSED <date> (Dave):** <grounds>` or
`**ADJUDICATED OPEN-STANDING (Dave):** until <trigger>`. A row you rule to stay open is a flip too.

**Triage legend:** [STAMP] evidence complete, reading is the work · [JUDGE] a real call, slow down ·
[VERIFY] check the pointer first; if remediation is absent the row stays OPEN and routes to the queue.

---

## Group A — standing by design (flip = ratify the standing state, no close owed)

- [x] **24DONE-P1** [STAMP] — the definition-of-done edge invariant. Row already says "STANDING
  operator-lane invariant, refreshed each session, not a defect to close." → SUGGESTED: ratify OPEN-STANDING.
- [x] **24PLUG-P1** [STAMP] — L4 wiring blocked until an in-repo pack exists (G-L4.1c by design).
  → SUGGESTED: ratify OPEN-STANDING until the first domain pack.
- [x] **24SIGN-P1** [STAMP] — field-signing experiment (Developer ID vs renewable profile), hardware day.
  You read it yesterday when it landed. → SUGGESTED: ratify OPEN-STANDING until the experiment runs.
- [x] **24LOAD-P1** [STAMP] — benign model-refresh drift; integrity mechanism worked; standing guidance
  "re-provision after any ollama pull." → SUGGESTED: CLOSE as benign-with-guidance (guidance already recorded).

## Group B — substantively resolved, formal word never written (older generation)

- [x] **23-F1** [STAMP] — loadout-verification effect gate replaced the regex as load-bearing; certified RED
  live at dcc3011. → SUGGESTED: CLOSE.
- [x] **23-F2** [STAMP] — grounding effect exercised (measured|inferred required; live: class=measured, cited).
  → SUGGESTED: CLOSE.
- [x] **23STORE-F3** [STAMP] — per-blob content verification, two-tier posture as you confirmed; revert-green
  mutants. → SUGGESTED: CLOSE.
- [x] **24L24-P1 / F3 / F3B / F3C / F4** [STAMP] — ingestion executes-not-scans; locator correctness (byte→rune
  proven on multibyte fixture); docs reconciled. F3C carries a *documented seam contract* (L2.5 consumer must
  read `.Sources`) — note it, don't reopen. → SUGGESTED: CLOSE all five.
- [x] **24TRIP-P1** [STAMP] — tripwire assembly honest (staleness visible; seal-fails-closed corrected to
  PROVEN). Superseded twice by 24TRIP-P2/P3 hardening. → SUGGESTED: CLOSE.
- [x] **24L23-UAT** [STAMP] — the seal UAT; cell already carries "CLOSED 2026-07-26 — SEAL PROVEN END TO END"
  in an appended column. Flip = make the operator word unambiguous in the Status cell. → SUGGESTED: CLOSE.
- [x] **24S6-EVAL** [STAMP] — harness built, found two real bugs (its purpose). → SUGGESTED: CLOSE, with the
  standing obligation (golden set vs first REAL corpus) already ledgered in docs/02 §5 — cross-reference it.
- [x] **24RT-P1** [JUDGE] — query-trust boundary: single-operator scope ratified, revisit trigger =
  multi-user/relayed-attacker deployment. The docs/00 edit was made under your authorization; the flip
  confirms you still stand behind the scope now that superController remote access is on the long-term map.
  → SUGGESTED: CLOSE-RATIFIED with the revisit trigger restated.
- [x] **24RET-P1** [STAMP] — query-blind grounding fixed; funnel is the served path; mutant certified.
  Interacts with the L2.5 deferral you ratified (BM25 serves). → SUGGESTED: CLOSE, cross-ref docs/02 §5 row.
- [x] **24OPACC-P1** [STAMP] — operator surface end-to-end (engage → surfaces), whole-chain gate, mutants RED.
  → SUGGESTED: CLOSE.
- [x] **24REDACT-P1** [STAMP] — content-guard layer complete + wired; mechanism since ratified in docs/00 §6.
  → SUGGESTED: CLOSE, cite the ratification row.
- [x] **24WAL-P1** [STAMP] — worth-a-look surface delivered (GET-only, cap 20, perception deferred).
  → SUGGESTED: CLOSE.

## Group C — the loop run of 2026-07-28 (evidence in that run's REVIEW/AUDIT files + gates)

- [x] **24REC-P3** [STAMP] — keyed wipe-vs-cold disambiguation (genesis anchor + keyed marker); reviewer
  mutant-pass accepted; independently re-run green in review session. → SUGGESTED: CLOSE.
- [x] **24PROV-P2** [VERIFY] — reopen destroyed the record; fix = carryRecord + G-REOPEN-e (observed live,
  hdiutil ran). The ROW's cell still ends at the prover's finding — the closure evidence lives in the run's
  REVIEW/AUDIT files, not the cell. Confirm G-REOPEN-e in the tripwire list, then rule. → SUGGESTED: CLOSE
  after the pointer check, appending the evidence refs the cell lacks.
- [x] **24PROV-P3** [VERIFY] — reopen-failure serving continuity (prior snapshot keeps serving, no
  closed-handle 500). Not named in the final builder convergence summary. Check whether a gate exists; if
  not remediated → stays OPEN, becomes Q5 candidate. → SUGGESTED: VERIFY then rule.
- [x] **24TRIP-P2** [JUDGE] — fake-control observation gap. Fixed, but you're ratifying WHICH remedy landed
  (subset addition vs package split) — read the fix shape before closing. → SUGGESTED: CLOSE if the landed
  shape is the one you want to live with.
- [x] **24TRIP-P3** [STAMP] — G-REOPEN-e added to per-round observation. → SUGGESTED: CLOSE with 24PROV-P2.
- [x] **24MUT-P1** [STAMP] — mutant-coverage invariant now observed (was silently exit-1 two days).
  → SUGGESTED: CLOSE.
- [x] **24MUT-P2** [JUDGE] — the prover's self-correction; G-WAL-c/e mutants deferred with a stated defence.
  The deferral is the judgment: accept it (state the revival trigger) or direct the loop to build them.
  → SUGGESTED: CLOSE-WITH-DEFERRAL only if you'd defend the defence yourself.
- [x] **24LOADOUT-P1/P2/P3** [STAMP ×2, JUDGE ×1] — the run.sh saga, all prover-verified live on the box
  (G1.3k standing witness). P2 is LOW and its remedy removed a preflight — glance at what replaced it before
  closing. → SUGGESTED: CLOSE all three, P2 after the glance.

## Group D — newest, pre-dating the loop run, unremediated on their face

- [x] **24REDACT-P2** [VERIFY] — does the SSE `token` stream leak blocked content in payloads (screen fires
  on the assembled answer, tokens already streamed)? REVIEWER-lane, prover pass 13. If unremediated this is
  the sharpest open product question on the guard layer (latent HIGH by destination) — and a natural Q5.
  → SUGGESTED: VERIFY; if open, rule OPEN and queue it — do not close.

---

**After the session:** commit your Status-cell edits + this worksheet's ticks in one operator commit.
Anything ruled OPEN-and-queued (candidates: 24PROV-P3, 24REDACT-P2) gets a BUILD-QUEUE row before the next
`./drive.sh` run, so the ruling has a receiver.
