# 24THREAD-P2 — development read of the operator's LIVE failure pair, after the fix

Read 2026-10-14 by the operator's session hand against the DEVELOPMENT instance only (never the installed
appliance). Dev `scd` rebuilt at `40f8e4fc1` (includes `cac52377a`, the thread prior-question fusion into
`retrieveKnown`; accepted by r300 at `268f12d95`) over the 1,243-chunk dev store via
`/private/tmp/sc-dev/dev-restart.sh`; questions via `/private/tmp/sc-dev/devthread2.py`. Verbatim output in
`devthread-p2-sa80.log` and `devthread-p2-ch2.log`.

## Pair 1 — the operator's 2026-10-13 20:56 LIVE failure (24GROUND-P58 / 24THREAD-P2)

Installed `7da49d359`, LIVE: "Is there a plan to replace it?" after an SA80 turn → *"No plan to replace the SA80 is
mentioned in the provided corpus"*, served `class=measured`. Diagnosed in `ops/24GROUND-P58-LIVE-evidence/`: the
bare follow-up was retrieved on its own text, so the Grayburn passage (`bc465ac4`) ranked 9th of 147 and fell
outside the admitted 8; the absence claim then measured 0.9898 against an unrelated passage.

Dev `40f8e4fc1`:

- Q1 "Tell me about the SA80 rifle." → `class=ungrounded refused=5`, CITED `46ffbb5d`, `a38f35c1` (as before;
  the five refusals are the known `24GROUND-P53` over-refusals on sight/attachment claims, e.g. the L22A2 dog-handler
  sentence that is in the 13-claim set).
- Q2 "Is there a plan to replace it?" → `class=measured refused=0`, CITED **`bc465ac4`**:
  *"There is a replacement project for the SA80 called Project Grayburn, which is expected to be delivered in 2026."*
  *"The current Out of Service Date for the SA80 rifle is 2030."*

The fix does what the gate claims: the thread's prior question text pulls the Grayburn passage into the admitted
set and the answer names the plan. The absence sentence does not appear (nothing left to assert absence about).

## Pair 2 — the Challenger regiments pair (the 24THREAD-P1 dev-read pair, re-read)

- Q1 "Tell me about the Challenger 2 tank." → `class=ungrounded refused=1`, CITED `db03ed85`.
- Q2 "Which regiments does it equip?" → `class=measured refused=0`, CITED `db03ed85`: *"Challenger 2 equips three
  Regular Armoured Regiments of the Royal Armoured Corps and the Royal Wessex Yeomanry reserve Armoured Regiment."*

Unchanged from the 24THREAD-P1 read (`ops/24THREAD-P1-devread-evidence/`): still answered, now with the regiment
named.

## Timing — and the finding it produced

Q1 of pair 1 took **3,709.6 s**. Retrieval finished at 08:19:55; generation waited behind a foreign
`gemma4:26b` 262k-context job on the host's shared Ollama until it released at ~09:20. Q2 then took 17.0 s, the
Challenger pair 50.9 s and 36.7 s — normal. The wait is `24SERVE-P1`/`24SERVE-P2`
(`ops/24SERVE-P1-model-server-starvation-evidence/`), filed on the operator's word the same morning; it is not a
property of this fix.

## Verdict

Behaviour matches the gate's claim (`gates/L3.7` T10) on the operator's own failing pair. No ledger note beyond
this record. Ship candidate for the next bundle (`ops/DEPLOY-PENDING-2026-10-14-dogfood.md`).
