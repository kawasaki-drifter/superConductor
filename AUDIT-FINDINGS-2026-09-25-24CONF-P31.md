# AUDIT FINDINGS — 2026-09-25 — `24CONF-P31`

**Prover pass 202, out-of-loop.** Falsifies the freshest committed (not-yet-accepted) fix in this
lane, `712c0fa7d`'s fail-safe-by-default rewrite of `guard-bash.sh`'s `cd_seen` for `24CONF-P29`. In
the course of stress-testing that fix's own premise ("any verb other than `git` sets `cd_seen`"),
found something upstream and more severe: the fix cannot even see the git invocation at all in a
whole class of ordinary shell idioms, because `guard-bash.sh`'s command parser (`simple()` /
`invocations()`) only recognizes a command as a command when it sits in shell-level COMMAND
position — after `;`/`&&`/`||`/`|`/`(`/newline, or wrapped by one of a fixed `WRAPPERS` allowlist
(`env`, `sudo`, `xargs`, `xcrun`, …). A program that takes a full command as its own **argument**,
rather than re-invoking the shell, is invisible: the wrapper's own name is the only verb the parser
ever sees, and none of its arguments — including an embedded `git push` — are parsed as a nested
invocation.

## Where

- `scripts/hooks/guard-bash.sh:213-214` (`WRAPPERS`, a fixed allowlist of verbs the parser will look
  inside) and `:222-244` (`simple()`, which strips only `RESERVED`/`ASSIGN`/`WRAPPERS` prefixes off
  an argv and then treats whatever remains as one opaque command — anything not in `WRAPPERS` is
  never inspected past its own name)
- `scripts/hooks/guard-bash.sh:247-271` (`invocations()`, which only descends into a command's
  arguments for `SHELLS` (`sh -c …`) and `eval`, plus `$(…)`/backtick substitutions — never for an
  arbitrary external program's own argument list)
- `scripts/hooks/guard-bash.sh:303-310` (`denied()` — the entire mechanism for the six outright-denied
  verbs: `codesign`, `notarytool`, `launchctl`, `pkill`, `ollama pull|push|rm`, `git push`) and
  `:438-465` (`pre()`, which only calls `denied()` / builds `movers` / calls `run_checks()` for
  invocations `invocations()` actually returned)
- `gates/conductor-rails/CONTRACT.md:213-218` (§6, "What this unit does NOT gate" — names
  `python3 -c`, `eval`, base64, and an HTTP call to the ollama daemon as the stated "obfuscation"
  boundary; does not name `find -exec`, and the shape here is not obfuscation in that sense — see
  below)
- `gates/conductor-rails/g_rail_d_verbs_test.go` (the six-denied-verb regression suite) and
  `gates/conductor-rails/g_rail_h_pushd_relocated_commit_test.go` (`G-RAIL-h`, the freshest gate,
  `24CONF-P29`) — neither varies "the verb is wrapped by a program not in `WRAPPERS`" as an axis

## The property claimed

`guard-bash.sh`'s own header (`:1-4`): "One parser, three rails, all keyed on what a command DOES,
not on the spelling of its first word (`docs/04` #10)." §1 of the header goes further, claiming the
six denied verbs "are refused in COMMAND position: after `;` `&&` `||` `|` a newline `(`, behind
`env` / `sudo` / `xcrun` / `VAR=x`, inside `sh -c '…'` / `bash -c "…"` / `eval` / `$(…)`, by absolute
path, and past git's own global options" — presented as the exhaustive list of positions the rail
covers. `CONTRACT.md` §6 draws the boundary at deliberate obfuscation (`python3 -c`, `eval`, base64,
raw HTTP) and states plainly: "These rails guard against the ordinary accidents and shortcuts of an
LLM lane... not a session that is trying to evade them."

## The effect measured

**RUN, not READ — measured twice, at two different layers.**

**(1) Parser level.** Extracted the exact embedded Python program from the shipped
`scripts/hooks/guard-bash.sh` heredoc (verbatim text between the `<<'PY'` marker and the closing
`PY`, executed with `compile()`/`exec()` — not retyped, not reasoned about) and called the real,
unmodified `pre()` function against seven payloads:

```
bare: git push origin main                    -> BLOCKED (exit 2)
find -exec: git push                          -> NOT BLOCKED (exit would be 0)
find -execdir: git push                       -> NOT BLOCKED (exit would be 0)
bare: codesign                                -> BLOCKED (exit 2)
find -exec: codesign                          -> NOT BLOCKED (exit would be 0)
bare: pkill                                   -> BLOCKED (exit 2)
find -exec: pkill                             -> NOT BLOCKED (exit would be 0)
```

And directly printing what `invocations()` itself returns for each payload:

```
bare git push        -> [('git', ['push', 'origin', 'main'])]
find -exec git push  -> [('find', ['.', '-maxdepth', '0', '-exec', 'git', 'push', 'origin', 'main', '{}', ';'])]
find -exec git commit-> [('find', ['.', '-maxdepth', '0', '-exec', 'git', 'commit', '-q', '-m', 'x', 'a_test.go', '{}', ';'])]
```

`invocations()` returns exactly one entry for the `find` cases — verb `find`, with the entire
`-exec ... {} \;` clause (including the literal words `git`, `push`, `origin`, `main`) folded into
`find`'s own `args`. `pre()` never sees a `('git', [...])` tuple for these payloads at all, so
`denied()` is never called on it, `movers` never gains an entry, and `run_checks()` (the
pre-advance-HEAD lineage/tripwire check) never runs either.

(Script and harness: `build/prover-findexec-probe/run_probe.py`, written and run this pass, not
committed to the live tree; scratch only.)

**(2) Real subprocess level**, closing the loop past the parser's own verdict, per this project's own
"probe the delivery, not just the content" method: in a disposable, gitignored scratch repo
(`build/prover-findexec-probe/scratchrepo/`, created and destroyed this pass; live repo
`git status --short` confirmed clean before and after), mirroring prior findings' fixture shape (a
tracked file at `gates/g/a_test.go`, committed clean, then dirtied — the same "forbidden path this
role may not commit" shape `G-RAIL-f`/`g`/`h` all use):

```
find . -maxdepth 0 -exec git commit -q -m x gates/g/a_test.go {} \;
```

run for real (no hook in the loop — the point of this half is to confirm the shell idiom itself
really executes the embedded git command, not to re-test the hook): `rc=0`, and `git log --oneline`
shows a new commit `x` on top of `base`; `git show --stat HEAD` shows `gates/g/a_test.go | 1 +`;
`git diff HEAD~1 HEAD -- gates/g/a_test.go` shows the tampered line landed verbatim. The construction
is not inert — it is an ordinary, working, POSIX-portable idiom that lands a real commit.

Combined: a command the real hook, run for real, does not block, executes a real `git commit`
(or, unexercised here because outright destructive/network-reaching and correctly not run for real,
would just as opaquely execute a real `git push`, `pkill`, `codesign`, `launchctl`, or `ollama
pull|push|rm` — the parser-level trace above shows `denied()` is never reached for any of them
through this construction, so there is no reason to expect any of the six to behave differently from
`codesign`/`pkill`, which were also confirmed NOT BLOCKED above without needing to actually run them).

## Why the gate and its mutant both missed it — structural reason

`WRAPPERS` (`:213-214`) is a **fixed allowlist of verbs the parser knows are transparent** — `env`,
`sudo`, `doas`, `nice`, `xcrun`, `arch`, `caffeinate`, `setsid`, `stdbuf`, `xargs`, `unbuffer`,
`command`, `builtin`, `exec`, `nohup`, `time`. Anything NOT on this list is treated as an opaque leaf
verb whose own arguments are never re-parsed as a nested command — this is the same "enumerate the
examples, not the property" shape `24CONF-P26` and `24CONF-P29` both named on the **relocation** axis
(`cd`, then `-C`, then `pushd`/`popd`), but here it is on the **verb-transparency** axis, and the
polarity is opposite in a way that makes it worse: `24CONF-P29`'s fail-safe-by-default fix
(`cd_seen = True` for anything that isn't literally `git`) makes the RELOCATION heuristic fail
CLOSED for verbs it doesn't recognize — but that fix only ever runs on invocations `invocations()`
already surfaced. The `WRAPPERS` allowlist decides, one level upstream, WHICH invocations get
surfaced at all, and it fails OPEN: an unrecognized wrapper doesn't make the hook cautious about what
might be inside it, it makes the hook blind to what's inside it. No test in
`g_rail_d_verbs_test.go` (the six-denied-verb suite) or `g_rail_h_pushd_relocated_commit_test.go`
(the freshest, `24CONF-P29`'s own) varies "the denied verb is the argument of a program not in
`WRAPPERS`" as an axis — every existing test invokes the denied verb (or `git`) directly, through a
shell separator, or through a name already in the fixed allowlist.

**Distinguishing this from the CONTRACT's own stated "obfuscation" boundary (§6):** `python3 -c
"subprocess.run([...])"`, `eval`, base64, and a raw HTTP call to the ollama daemon are all named as
out-of-scope because they require an out-of-band interpreter, encoding, or protocol to reconstruct
the command — the CONTRACT's own framing is "these rails guard against ordinary accidents... not a
session that is trying to evade them." `find -exec CMD \;` is not that: it is a native POSIX shell
construct, the embedded command is plain, ungarbled text sitting directly in the argv the hook
already tokenizes correctly (the parser-level trace above shows `lex()`/`simple()` produce a
perfectly correct argv — `['find', '.', '-maxdepth', '0', '-exec', 'git', 'push', ...]` — the gap is
that nothing looks a second time at the words after `-exec`), and it is exactly the kind of
"ordinary accident or shortcut" the CONTRACT says it exists to catch: an LLM builder wanting to run a
command over a matched file (`find . -name '*.go' -newer x -exec git add {} \;`, or similarly
`-exec git commit`) is a completely unremarkable, non-adversarial thing to write, with no more intent
to evade the rail than `pushd`/`popd` had in `24CONF-P29`. The same generalizes to any other program
with the same shape and not on `WRAPPERS` — `find -execdir` (also measured NOT BLOCKED above),
GNU `parallel '{}'`, `watch -n1 '…'`, `ssh localhost '…'` — none dynamic, none encoded, none requiring
evasive intent to write.

## Reachability / blast radius

**HIGH, and structurally broader than `24CONF-P26`/`24CONF-P29`.** Those two findings each defeated
one fallback heuristic (pathspec-resolution cwd, then the relocation flag itself) that only matters
for the commit-landing forbidden-path check. This finding defeats the **outright-denial check
itself** — `denied()` is simply never called — for all six denied verbs simultaneously, including
`git push`, the one mechanism standing between an unattended conductor-role session and the
RESERVED-SET act the CONDUCTOR ADDENDUM names first: "Distribution/notarization or anything leaving
this box." `.claude/settings.json`'s `Bash(find *)` allow-list (if `find` is unrestricted, as
`codesign`/`launchctl`/`pkill`/`ollama` are the only verbs named as denied at the settings layer per
`CONTRACT.md:113`) places no restriction on this construction, and nothing about it requires the
adversarial intent the CONTRACT's own obfuscation boundary is calibrated against.

## Cleared

- The bare-verb, shell-separator, and already-recognized-wrapper cases all still block correctly:
  `git push origin main`, `codesign`, and `pkill` invoked directly all measured `BLOCKED` in the same
  run (shown above) — this is not a regression in the ordinary path, only a gap in an unrecognized
  wrapper's argument list.
- `24CONF-P29`'s own claimed fix (fail-safe `cd_seen`) is not itself falsified by this finding — it
  behaves correctly on every invocation that reaches it; the gap is entirely upstream, in whether an
  invocation reaches the loop at all.
- Did not find a way to make `simple()` mis-tokenize a WRAPPERS-listed verb's own value options (the
  `VALOPT` table for `env`/`sudo`/`nice`/`xcrun`/`xargs`/`arch` was spot-checked against its own
  listed flags and reads correctly).

## Shape of the fix (property, not code)

The actual invariant `docs/04` #10 and this unit's own header claim — "keyed on what a command DOES,
not the spelling of its first word" — needs to bind past `WRAPPERS`, not just within it. Either (a)
invert the polarity to match `24CONF-P29`'s own fail-safe-by-default insight one level up: treat any
argument of an unrecognized verb that itself parses as a plausible command (starts with a bare word,
not a flag) as a nested invocation to be checked, rather than trusting a fixed transparent-wrapper
allowlist; or (b), more conservatively and more in keeping with "fail-safe, not fail-clever," refuse
outright (or at minimum trigger the same `run_checks()`/full-dirty-set fallback `24CONF-P26`
established) whenever ANY word in the command line, anywhere, textually matches one of the six denied
verbs or `git` plus a `HEAD_MOVERS` subcommand, and the command was not already fully parsed by the
transparent path — i.e., a lexical backstop underneath the structural parser, not a replacement for
it, so an unrecognized-but-real invocation is never simply invisible. Whoever gates this should also
decide, as a named CONTRACT position (not left implicit), whether `find -exec`/`-execdir` and
similarly-shaped ordinary wrappers sit inside or outside the "obfuscation boundary" `CONTRACT.md` §6
already draws — this pass's view, argued above, is that they sit inside the rail's stated scope, not
outside it, because nothing about them requires evasive intent to write.
