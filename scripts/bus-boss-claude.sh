#!/bin/sh
# scripts/bus-boss-claude.sh -- the real default `--boss` adapter for scripts/bus-broker.sh.
#
# NOT INVOKED BY ANY GATE (gates/bus-broker/CONTRACT.md §10 -- every gate uses a fixture stub) and NOT
# RUN END-TO-END THIS SESSION, per the operator's explicit constraint that the first attended run of
# the live relay is Dave's, awake. This file exists so the documented real default in
# scripts/bus-broker.sh (`--boss` omitted) is an adapter that plausibly works, not a bare `claude`
# invocation that can't -- see REPORT-bus-broker.md's HOLES for what was and wasn't verified.
#
# WHY THIS ADAPTER EXISTS. CONTRACT.md §3 fixes the boss-subprocess protocol as `<cmd> <entry-file>
# [<boss-args>...]`: the broker invokes <cmd> with the entry file's PATH as its first positional
# argument. Checked against `claude --help` (not run end-to-end): `claude`'s own CLI takes its prompt
# either as literal positional TEXT (the "prompt" argument) or piped over stdin with `-p`/`--print` --
# there is no "this positional argument is a file path, open and read it" mode, so a bare file path
# handed to `claude` as an argument would be read as the literal prompt text "/tmp/xyz/entry123", not
# as an instruction to open that file. This one-line adapter is the fix: read the entry file ourselves
# and pipe its bytes to `claude -p` over stdin, exactly like `cat file | claude -p` at a terminal.
#
# WHY --agent AND NOT --system-prompt. `claude --help` documents `--agent <agent>` ("Agent for the
# current session") alongside `--agents <json-or-file>` for registering ad hoc ones -- but this repo
# already has `.claude/agents/head-of-engineering.md` (this unit's other deliverable, same frontmatter
# shape as adjudicator.md/builder.md/etc.), which Claude Code auto-discovers from `.claude/agents/` by
# filename the same way this repo's own Agent-tool `subagent_type` calls already do. `--agent
# head-of-engineering` selects it by name. The alternative -- reading the .md file ourselves and
# passing its full text via `--system-prompt <prompt>` -- was rejected: that flag takes literal text,
# and head-of-engineering.md's YAML frontmatter (name/description) would leak into the model's context
# as raw text instead of being consumed as the agent-selection metadata it is. `--agent` is the
# documented flag for exactly this; letting Claude Code parse its own convention is simpler and correct
# where hand-parsing the frontmatter would just be re-implementing it.
#
#   scripts/bus-broker.sh's boss protocol invokes this as:  bus-boss-claude.sh <entry-file> [args...]
set -u

entry_file="$1"
shift

exec claude -p --agent head-of-engineering "$@" < "$entry_file"
