# TODO — 24SBOX-P4 / G-SWT (builder)

Gate: `gates/sandbox-owns-its-watchdog-tool` (`G-SWT`), authored RED-by-run by reviewer r112.
Property: **the appliance owns its watchdog's process-table tool `ps`** — pin it absolute, don't
`exec.Command("ps", ...)` off the ambient PATH (fail-open on a decoy `ps`).

The reviewer gave two acceptable shapes; the CONTRACT takes no position. I chose **pin** — the
identical shape P3 used for the jail binary and the interpreter already use (`const` + `os.Stat`
fail-closed), one seam over. It removes the lookup entirely (the mutant is then a clean one-site
revert), and matches the file's existing idiom rather than inventing a refuse path.

## Plan (prioritised)

1. [x] Read gate + CONTRACT + `services/sandbox/sandbox.go`. The bare lookup is the single site
       `sandbox.go:593` `exec.Command("ps", "-axo", "pgid=,rss=")` in `rssKB`.
2. [ ] Add `const psBinary = "/bin/ps"` sibling to `jailBinary`, with the argument in its doc comment.
3. [ ] `NewRunner`: add an `os.Stat(psBinary)` fail-closed guard (naming which), sibling to the jail
       binary + interpreter guards — absence of a trustworthy `ps` is a refusal, not a silent
       unenforced cap.
4. [ ] `rssKB`: read `psBinary` (the pinned absolute) instead of bare `"ps"`.
5. [ ] Run the gate on the box: `go test -tags 'gate livegate' ./gates/sandbox-owns-its-watchdog-tool/`
       — expect G-SWT-a GREEN (was RED), G-SWT-b GREEN.
6. [ ] Bite-check: temporarily revert `rssKB` to bare `"ps"`, confirm G-SWT-a goes RED, restore.
7. [ ] Confirm the existing `gates/L1.2` still green (unchanged RSS-watchdog behaviour on genuine PATH).
8. [ ] Commit. Write `REPORT-24SBOX-P4-builder.md`.

## HOLES

- **Launchd-domain PATH pin (the environment half) NOT covered.** Distinct follow-on, spans beyond
  the Go gate harness (no launchd domain in `go test`) — same hole `G-SJB`/`G-POT` both record.
  Pinning `ps` in Go closes the class defence-in-depth; the launchd-PATH-pin would close it and the
  P3/`sandbox-exec` leg together. Recorded, not built.
- `hdiutil`/`diskutil` bare-verb spawns the finding names as a sibling census candidate — separate
  class (privileged tools, ambient PATH), not this unit. Park-and-log.

## Owed at acceptance (reviewer writes these, not me)

1. Finding-arm mutant: revert `rssKB` to bare `exec.Command("ps", ...)` → G-SWT-a RED, G-SWT-b green.
2. Control-arm mutant (`--verify-coverage`): disable the RSS watchdog → G-SWT-b `oom` assertion reds.
