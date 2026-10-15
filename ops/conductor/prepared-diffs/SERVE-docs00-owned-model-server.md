# Prepared docs/00 §6 decision row — appliance-owned model server and a lifeboat lever for it (24SERVE-P1/P2)

Operator's to apply (ADDENDUM §2 reserved set). Written by the operator's session hand from his chat words of
2026-10-14 09:16 ("Can I have options 2 and 3?") after the 07:11–09:07 model-server starvation
(`ops/24SERVE-P1-model-server-starvation-evidence/README.md`).

Append to the docs/00-PRODUCT.md §6 decision table:

| 2026-10-14 | **THE APPLIANCE OWNS ITS MODEL SERVER; THE LIFEBOAT MAY RESTART IT (24SERVE-P1, 24SERVE-P2).** Measured 2026-10-14: a foreign 262k-context job on the host's shared Ollama wedged generation for ~2 h; the appliance showed a spinner, `superd` had no Class for it, and Recovery's Restart could not reach it (it restarts `superd`, not Ollama). Ruled: (a) `scd`/`superd` reach the model server at an appliance-owned endpoint kept alive by a committed `com.superconductor.ollama` LaunchAgent over the hash-verified model store — never the host's shared instance (P2); (b) `scd` probes the model server on a budget and reports `model_server: unresponsive` on `/v1/posture` and in `probe.json`, a Class the heal loop holds (P1); (c) Recovery gains a fourth hold-to-confirm action, "Restart model server", that kickstarts ONLY that owned agent — the lifeboat never signals a process it does not own. Limits stated in the UI: a restart drops in-flight answers; it is not a health event for hysteresis (L5.6 rule). L5.6's "three actions, nothing else" becomes four, by this row. |
