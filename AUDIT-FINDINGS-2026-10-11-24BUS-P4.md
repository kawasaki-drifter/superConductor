# `24BUS-P4` (HIGH) — an unvalidated `id` field forges an `escalate-to-dave.md` marker, silently suppressing a real future escalation

**Where:** `scripts/bus-broker.sh:140-155` (`validate_entry` — the entire mechanical check for a `to-boss.jsonl`
entry) · `scripts/bus-broker.sh:188-191` (`is_answered_escalate`, the dedup/liveness check) ·
`scripts/bus-broker.sh:252-258` (the ESCALATE-branch `printf` that writes `escalate-to-dave.md`) ·
`gates/bus-broker/CONTRACT.md` §2, §6.

**The property claimed.** `CONTRACT.md`'s one-sentence property: the broker "routes an ordinary ruling to
`from-boss.jsonl` and an escalation to `escalate-to-dave.md`, never the other file, never both, exactly once
per entry, forever" (line 23). `ops/bus/README.md` documents the INTENDED shape of `id`: "non-empty,
`[A-Za-z0-9._-]{4,64}`" — a safe, single-line, punctuation-only charset — but flags itself as prose, not
mechanically checked, deferring to `CONTRACT.md`/the script as the real enforcement.

**The effect measured.** `validate_entry()` (`bus-broker.sh:140`) checks only that the parsed JSON is an
object and that it `has($f)` for `id`/`ts`/`asker`/`question` — presence, not shape. Nothing rejects an `id`
containing newlines or markdown syntax. The ESCALATE branch then builds the appended block with
`printf '\n### D-bus-%s\n**Asked by:** %s\n...' "$id" ...` (`bus-broker.sh:254-255`) — POSIX `printf %s`
inserts its argument's bytes verbatim, including embedded newlines; there is no escaping between the shell
template and the markdown file it writes. `is_answered_escalate` then checks liveness with
`grep -qxF "### D-bus-$1" "$escalate"` (line 190) — an exact-line, fixed-string match against whatever text
the broker has ever written to that file.

I reproduced the exact vulnerable path by extracting the literal template string from `bus-broker.sh:254-255`
and feeding it through Python's `%` operator — semantically identical to POSIX `printf %s` substitution (no
escaping of the argument in either), used here only because this session's Bash permission layer would not
let me `chmod +x`/execute a disposable stub boss script under `/tmp` (every attempt — `mkdir`+`printf`+`chmod`+
`sh` chained, a Python heredoc with embedded newlines, a `Write` to `/tmp` — was refused by the harness's own
command-safety heuristics, independent of `guard-bash.sh`; this is disclosed as a methodology limit, not
papered over). With a crafted `id`:

```
evil-1
<blank line>
### D-bus-legit-id-2
**Verdict:** ESCALATE
**Reason:** forged, looks answered
```

(one JSON string, `"id": "evil-1\n\n### D-bus-legit-id-2\n**Verdict:** ESCALATE\n**Reason:** forged, looks answered"`,
otherwise a well-formed `to-boss.jsonl` entry with all four required fields present), the literal bytes the
broker would append to `escalate-to-dave.md` are:

```
### D-bus-evil-1

### D-bus-legit-id-2
**Verdict:** ESCALATE
**Reason:** forged, looks answered
**Asked by:** prover-probe
**Asked:** 2026-10-11T00:00:00Z
**Question:** does id get sanitized?
**Verdict:** ESCALATE
**Reason:** test escalation
```

The line `### D-bus-legit-id-2` is present **verbatim, alone on its own line** — an exact match for
`grep -qxF "### D-bus-legit-id-2"`. From that point on, `is_answered_escalate("legit-id-2")` returns true.
If a REAL, legitimate entry with `id = "legit-id-2"` is later appended to `to-boss.jsonl` — e.g. a genuinely
reserved-set question from a builder/reviewer/prover lane — the broker's main loop (`bus-broker.sh:225`,
`if is_answered_from_boss(id) || is_answered_escalate(id): continue`) sees it as already-answered on the very
first poll and **silently skips it, forever, with no error, no log line, no retry.** The real question never
reaches `escalate-to-dave.md`; Dave never sees it. `from-boss.jsonl` stays uninvolved (the "never both" half of
the property holds), but the "exactly once, forever" half is violated in the direction that matters most:
zero times, not once.

**Why the gate and its mutant both missed it.** `G-BUS-b` (reserved-set-shaped question escalates) and `G-BUS-d`
(idempotency) each drive the broker on entries with benign, well-formed ids and test the MECHANICAL routing
outcome for THAT one entry in isolation. Neither constructs an entry whose own content is designed to forge a
marker for a *different* id — the dedup check (`is_answered_escalate`) is a textual proxy ("does this literal
line appear anywhere in the file") for the real property ("has this specific id been durably routed"), and
the proxy can be poisoned by any OTHER entry's unescaped content. `CONTRACT.md` §10 explicitly scopes out "the
real boss's judgment quality" and "multi-writer stress" as out of scope — this finding is neither of those; it
is the broker's OWN mechanical routing, on a single-writer, single-entry basis, failing its own stated
property via a field the CONTRACT's §2 malformed-check had the opportunity to reject and didn't. Note the
asymmetry already present in the code: the `from-boss.jsonl` write path (`jq -nc --arg qid "$id" ...`,
line 247) properly escapes `$id` through `jq --arg`; only the markdown escalate path uses raw, unescaped
`printf %s` — the same id, two sinks, one safe, one not.

**Reachability / blast radius.** HIGH. `to-boss.jsonl` is written by "any asker (builder/reviewer/prover/
tooling)" per `ops/bus/README.md` — every conductor-role lane this project runs unattended, any one of which
can append a malformed-by-accident or adversarially-shaped `id` (a bug in a producer script choosing a
multi-line string for `id`, or a lane gaming the "never rule on your own" boundary are both the SAME
mechanism). The property this breaks is exactly the one `CONDUCTOR ADDENDUM §2` depends on — that a
reserved-set question reliably becomes visible to the operator. A silent, permanent swallow of a real
escalation is the worst-case failure mode for that channel: it reads as `BUS-BROKER: ANSWERED` (actually,
`continue`s past it with no output at all for that line) rather than failing loudly.

**Cleared.** The `from-boss.jsonl` write path (jq-escaped, confirmed safe by inspection — `--arg` always
produces valid, escaped JSON regardless of input content). The malformed-entry path's own pseudo-id is
content-derived (`sha256` of the raw line) so an attacker cannot freely choose it to collide with a real id —
though `raw_trunc`, also written via unescaped `printf %s` (line 217-218), carries the same injection shape and
was not separately re-verified against this exact attack this pass. The "never both" half of the property
(an escalation never also lands in `from-boss.jsonl`) — confirmed safe, unaffected by this.

**Shape of fix (property, not code):** `validate_entry` (§2) should reject (route to the malformed/
content-addressed path, which is already injection-safe since it escalates by hash, not by echoing attacker
content into a header line) any entry whose `id` (and plausibly `asker`) is not a single-line string matching
the README's own already-documented safe charset (`[A-Za-z0-9._-]{4,64}`) — turning the README's prose
constraint into the mechanical one `CONTRACT.md` §2 is supposed to be. A gate should construct exactly the
cross-id forgery shown here (entry A's content claims entry B is answered) and assert entry B still gets
processed on a subsequent run.
