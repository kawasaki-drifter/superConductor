# `24CONF-P32` (HIGH) — `G-RAIL-i`'s own CONTRACT names `find -ok`/`-okdir` as the same hole it fixed; neither the fix nor any of its 5 gate parts cover them

**Where:** `scripts/hooks/guard-bash.sh:278-286` (`_process_argv`'s exec-shaped-flag scan, the `24CONF-P31` /
`G-RAIL-i` fix accepted at `4f378cc8d`) · `gates/conductor-rails/CONTRACT.md` §5e (lines 213-269) ·
`gates/conductor-rails/g_rail_i_verb_hiding_test.go`.

**The property claimed.** §5e's own opening paragraph: "Structurally this is not a `find`-specific bug: it is
any program not on `WRAPPERS` whose own CLI accepts an embedded command line (`find -exec`/`-execdir`/`-ok`/
`-okdir` is the measured instance; `parallel`, `watch`, and an unenumerated future wrapper are the same
shape)." The CONTRACT itself names four find flags — `-exec`, `-execdir`, `-ok`, `-okdir` — as one structural
class, and the operator's ruling it quotes demands "ONE lexical backstop closing the whole verb-hiding class
at once — any denied verb OR git+HEAD-mover appearing anywhere in the command triggers the fail-safe fallback
— not one idiom per pass."

**The effect measured.** The implemented structural signal (`guard-bash.sh:279`, `"exec" in a.lstrip("-").lower()`)
matches `-exec`/`-execdir` (both contain "exec") but **not `-ok`/`-okdir`** — neither contains the substring
"exec". I extracted the embedded Python program verbatim from `scripts/hooks/guard-bash.sh` (the same code the
PreToolUse hook runs) via `python3`, and called its own `invocations()`/`denied()` functions directly on:

```
find . -ok pkill {} \;
find . -okdir launchctl bootout {} \;
find . -ok git push {} \;
find . -exec pkill {} \;        # known-caught baseline, for contrast
```

Measured output:
```
'find . -ok pkill {} \\;'
  invocations(): [('find', ['.', '-ok', 'pkill', '{}', ';'])]
  denied verdicts: [None]
'find . -okdir launchctl bootout {} \\;'
  invocations(): [('find', ['.', '-okdir', 'launchctl', 'bootout', '{}', ';'])]
  denied verdicts: [None]
'find . -ok git push {} \\;'
  invocations(): [('find', ['.', '-ok', 'git', 'push', '{}', ';'])]
  denied verdicts: [None]
'find . -exec pkill {} \\;'
  invocations(): [('find', ['.', '-exec', 'pkill', '{}', ';']), ('pkill', ['{}'])]
  denied verdicts: [None, 'pkill']
```

For all three `-ok`/`-okdir` lines, `invocations()` returns the SAME single opaque `('find', [...])` leaf that
`24CONF-P31` originally measured for `-exec` before the fix — `denied()` is never called with `pkill`,
`launchctl`, or `("git", ["push", ...])` at all. `pre()`'s loop (`guard-bash.sh:477`) therefore never sees the
hidden verb; the command is waved through exactly as the pre-fix `-exec` case was. None of
`g_rail_i_verb_hiding_test.go`'s five parts (reachability, generality, both halves, the HEAD-mover half)
exercise `-ok`/`-okdir`; the accepted mutant `i-exec-flag-backstop-reverted` and the reviewer's own
re-verification (`CONTRACT.md` line 315, "`TestGRail_i_*` 5/5") are silent on them too.

**Why the gate and its mutant both missed it.** The CONTRACT's narrative paragraph (naming 4 flags) and the
CONTRACT's enforced property (5 gate parts, testing only 2 of those 4 flags) diverged during authoring: the
"generality, not enumeration" part (part 2) proves the fix isn't keyed to the verb `find`, but nothing proves
it isn't keyed to the SPELLING `exec` within find's own flag set — the one axis `find` itself varies over
(`-exec`/`-execdir` vs `-ok`/`-okdir`, functionally identical "run a command per matched file", BSD and GNU
find manual pages list them as a pair for exactly this reason). The gate generalized across WRAPPERS
(unenumerated programs) but not across find's OWN sibling flags — the same kind of enumeration gap `24CONF-P31`
itself was filed to close, one level down.

**Reachability / blast radius.** All six denied verbs (`codesign`, `notarytool`, `launchctl`, `pkill`,
`ollama pull|push|rm`, `git push`) and any HEAD-mover (via the same `check_commit_landing`/`run_checks` bypass
part 5 covers for `-exec`) are exposed identically via `-ok`/`-okdir`, from `guard-bash.sh`'s own point of view.
**Complicating factor, disclosed honestly:** attempting to actually RUN `find . -ok touch MARKER \; </dev/null`
in this live session was independently refused by Claude Code's own command-safety classifier ("find with
'-ok' executes commands or modifies files — cannot be auto-allowed by a `Bash(find:*)` prefix rule") *before*
`guard-bash.sh`'s hook would even see it, despite `.claude/settings.json`'s blanket `Bash(find *)` allow entry.
That is a real, observed backstop today — but it is a Claude-Code-product-level heuristic this project does
not own, document in `docs/00`/CLAUDE.md, gate, or control; nothing in this repo's suite proves it stays
enabled, covers `-okdir` the same way, or survives a differently-configured permission layer, a future client
version, or a direct (non-Claude-Code) invocation of `guard-bash.sh` such as a test harness or a different
agent runtime. The mechanism this unit's own CONTRACT and gates claim to be the rail —
`guard-bash.sh`'s `invocations()`/`denied()` — is measurably incomplete for the exact case its own prose names,
independent of whatever the upstream client does.

**Cleared.** `-exec`/`-execdir` (both plain and nested-wrapper spellings, long and short flag forms), the
HEAD-mover path through `-exec`, and the "mention as data" exemption (`-name pkill`) all measured as the
CONTRACT claims — the fix is real and correctly scoped for the two flags it targets, just not the other two
its own narrative names.

**Shape of fix (property, not code):** extend §5e's structural signal to also match `-ok`/`-okdir` explicitly
(or, more generally in the spirit of "generality, not enumeration": treat ALL of find's own command-embedding
action primaries the same way, not just the ones spelled with "exec") — and add a gate sub-case per flag,
mirroring the existing `TestGRail_i_FindExecHidesADeniedVerb` pattern, before this closes.
