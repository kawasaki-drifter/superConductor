import Foundation
import ServiceManagement
import Darwin

// §2.3 launchd anchoring. The shipped shape (docs/00-PRODUCT.md §6 row 2026-07-27, as amended in Track B
// session 1): superd and the recovery shell are each registered as their OWN SMAppService LaunchAgent
// (KeepAlive), launched from bundle-relative paths.
//
//   - superd supervises scd — its single gate-locked target (cmd/superd/main.go). LaunchAgent, not
//     Daemon: scd never runs as root and SE/keychain custody wants the user session (Dave, in-session).
//   - the recovery shell is a PEER agent, NOT superd's child — a change from row 109's "superd launches
//     the recovery shell", ratified in-session by Dave (who owes a docs/00 §6 follow-up row). superd is
//     gate-locked to one child; a peer LaunchAgent delivers L5.6's "separate, always-alive" without a
//     superd product change (§4).
//
// The two plists are governed, committed, bundle-relative artifacts (packaging/launchagents/, embedded at
// Contents/Library/LaunchAgents/). superd's install-location-specific inputs (the bundled scd it spawns +
// its run dir) are NOT baked into the committed plist; the shell injects them into the launchd user
// domain here, and superd reads them from its environment (loadConfig) — no superd code change.
enum Anchors {
    static let superdPlist = "com.superconductor.superd.plist"
    static let recoveryPlist = "com.superconductor.recovery.plist"

    // Per-user run dir for superd/scd state (probe.json, address, pids, scd.log). A shipped bundle has no
    // repo .run/, so state lives under Application Support. Created if absent.
    static var runDir: URL {
        FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
            .appendingPathComponent("superConductor/run", isDirectory: true)
    }

    // Register both anchors. Idempotent: register() on an already-registered agent is a no-op. Failures
    // (e.g. running from DerivedData rather than a real install location, or a pending Login-Items
    // approval) are surfaced, never swallowed — the shell stays a usable Ask client regardless.
    static func register() {
        let macOS = Bundle.main.bundleURL.appendingPathComponent("Contents/MacOS", isDirectory: true)
        // scd is a nested .app (its own embedded profile authorises SE DEK custody, §2.4); superd spawns
        // its inner executable.
        let scd = macOS.appendingPathComponent("scd.app/Contents/MacOS/scd").path
        let run = runDir
        try? FileManager.default.createDirectory(at: run, withIntermediateDirectories: true)

        // The staging dir /v1/provision/ingest writes the STAGING corpus to. Co-located with scd's other
        // state inside the run dir. Without -provision-staging-dir scd answers 501 and the appliance
        // cannot be provisioned from the shipped bundle at all (measured 2026-08-23, §3 exit run:
        // "provision not configured (no staging dir)").
        let staging = run.appendingPathComponent("staging", isDirectory: true)
        try? FileManager.default.createDirectory(at: staging, withIntermediateDirectories: true)

        // superd spawns scd as scripts/run.sh does — `scd --run-dir <dir>` — plus the two flags the
        // SHIPPED bundle needs and a dev binary does not. Injected into the launchd user domain so the
        // committed plist stays path-agnostic.
        //
        //   -provision-staging-dir  arms /v1/provision/ingest (above); without it scd answers 501.
        //   -se-custody             forces Secure-Enclave DEK custody instead of leaving it to scd's
        //                           signed-bundle self-check. The nested scd.app carries the
        //                           keychain-access-groups entitlement and its own profile authorises it,
        //                           so the SE path is the one this bundle is built to take; PBKDF2 is the
        //                           dev interim and must not be what a shipped appliance falls into.
        //
        // As a LIST (SUPERD_TARGET_ARGV, US-separated), never as a command STRING. The string form
        // SUPERD_TARGET_CMD is whitespace-split by superd, and OUR run dir contains a space — it lives
        // under `Library/Application Support`. MEASURED from this bundle on 2026-08-23: the string form
        // handed scd `--run-dir /Users/dave/Library/Application`, scd died six times, superd escalated.
        // The two flags above never even reached flag.Parse, which stops at the first non-flag argument.
        setLaunchdEnv("SUPERD_RUN_DIR", run.path)
        let argv = [scd,
                    "--run-dir", run.path,
                    "--provision-staging-dir", staging.path,
                    "--se-custody"]
        setLaunchdEnv("SUPERD_TARGET_ARGV", argv.joined(separator: "\u{1F}"))
        // Clear the legacy string form. Not tidiness: setLaunchdEnv cannot report failure, and superd
        // prefers ARGV only when ARGV is actually present. A stale SUPERD_TARGET_CMD left in the user
        // domain by an earlier build would therefore become the config the moment the line above fails,
        // which is the broken word-split command. Unset, the same failure falls through to superd's own
        // derivation (core/bundlepath) — an argv slice that is space-safe by construction.
        unsetLaunchdEnv("SUPERD_TARGET_CMD")

        // The embed model must be ALWAYS-RESIDENT (docs/02 L2.5). Ollama evicts a model after 5 minutes
        // idle by default, and the ingest pipeline then fails the operator's FIRST Provision with a 500 /
        // "context deadline exceeded" — the one moment the appliance has to work.
        //
        // THE VARIABLE IS `OLLAMA_KEEP_ALIVE`, NOT `KEEP_ALIVE`. Measured against ollama 0.32.15 on this
        // box: `ollama serve --help` lists `OLLAMA_KEEP_ALIVE  The duration that models stay loaded in
        // memory (default "5m")`, and the bare name appears nowhere in the shipped binary. A bare
        // KEEP_ALIVE is read by nothing and would leave L2.5 unmet while looking wired.
        //
        // `-1` means never unload. It is set in the launchd USER DOMAIN, so Ollama.app inherits it the
        // next time launchd starts it — this line does NOT affect an Ollama already running, which is why
        // provisioning also pins the embed model directly through Ollama's per-model keep_alive.
        setLaunchdEnv("OLLAMA_KEEP_ALIVE", "-1")

        // SC_LOADOUT has no static home: it is operator-generated by provisioning, after the bundle is
        // built, so it cannot live in the committed plist. Fail-open by design: if no loadout exists yet
        // (first boot, before provisioning), SC_LOADOUT is left unset and scd correctly answers 501 — the
        // honest cold state, not a half-wired one. Once the operator provisions and the file appears,
        // re-launching the app (which re-calls register()) picks it up with no launchctl setenv required.
        let home = FileManager.default.homeDirectoryForCurrentUser
        let loadout = home.appendingPathComponent(".superconductor/loadout.json")
        if FileManager.default.fileExists(atPath: loadout.path) {
            setLaunchdEnv("SC_LOADOUT", loadout.path)
        }

        // Same fail-open shape for the NLI entailment specialist's four artifacts. scd's own activateEntail
        // prefers a signed entail block inside SC_LOADOUT over these when both are present (main.go), so
        // this is the fallback path for a loadout with no entail block. Absent, the specialist stays
        // inactive and the lexical veto governs — the correct, already-shipped degradation, not an error.
        let entailDir = URL(fileURLWithPath: "/opt/homebrew/var/sc-entail/")
        let entailArtifacts: [(String, String)] = [
            ("SC_ENTAIL_BIN", "scd-entail"),
            ("SC_ENTAIL_ORT_LIB", "libonnxruntime.1.29.0.dylib"),
            ("SC_ENTAIL_MODEL", "nli.onnx"),
            ("SC_ENTAIL_TOKENIZER", "tokenizer.json"),
        ]
        for (envKey, filename) in entailArtifacts {
            let path = entailDir.appendingPathComponent(filename).path
            if FileManager.default.fileExists(atPath: path) {
                setLaunchdEnv(envKey, path)
            }
        }

        pinPythonInterpreter()

        register(agent: superdPlist)
        register(agent: recoveryPlist)

        // Hardening arc STEP 2: kickstart -k below is a BLIND kill-then-restart (24RETR-P5's own root
        // cause, this repo's CLAUDE.md — a relaunch racing a still-sealing scd). Step 1's store lock
        // (services/knowledge/storelock.go, run/store.db.lock) now makes that race impossible to
        // CORRUPT, but restartSuperd() can still needlessly kill a process mid-graceful-seal or spawn a
        // second scd that immediately loses the race it should never have entered. Wait for the lock to
        // be confirmed free (a prior instance, if any, has actually finished) before restarting, rather
        // than assume the coast is clear the instant register() happens to run.
        waitForStoreLockRelease(storeLockPath: run.appendingPathComponent("store.db.lock").path)

        restartSuperd()
    }

    // The measured seal window is 5-15s (CLAUDE.md). 20s gives margin without risking a first-launch or
    // stuck-process caller hanging indefinitely — a wait that never gives up is its own new failure mode.
    // Polled, never a fixed sleep for "is the prior process actually gone": the standing rule this whole
    // arc exists to generalise (CLAUDE.md's own words, on the exact corruption this closes).
    private static func waitForStoreLockRelease(storeLockPath: String, ceiling: TimeInterval = 20.0) {
        let deadline = Date().addingTimeInterval(ceiling)
        var attempts = 0
        repeat {
            attempts += 1
            let fd = open(storeLockPath, O_RDWR | O_CREAT, 0o600)
            guard fd >= 0 else {
                // Can't even open the lock file (e.g. the run dir vanished) -- nothing meaningful to wait
                // on; fall through to the ordinary restart, which will surface its own error if the run
                // dir is genuinely broken.
                return
            }
            let acquired = flock(fd, LOCK_EX | LOCK_NB) == 0
            if acquired {
                // We only PROBED — release immediately, we never intended to hold this lock ourselves.
                flock(fd, LOCK_UN)
            }
            close(fd)
            if acquired {
                if attempts > 1 {
                    NSLog("superConductor: store lock confirmed free after %d check(s) — proceeding with restart", attempts)
                }
                return
            }
            // EWOULDBLOCK: a live scd (or a still-sealing predecessor) holds it. Poll rather than kill.
            Thread.sleep(forTimeInterval: 0.5)
        } while Date() < deadline
        NSLog("superConductor: store lock still held after %.0fs — proceeding with restart anyway (a " +
              "seal longer than the measured 5-15s window, or a genuinely stuck process; scd's own " +
              "single-instance lock is the correctness backstop even if this wait gives up)", ceiling)
    }

    // The ingestor resolves ${SCD_PYTHON:-python3} against the launchd PATH, which is the default
    // /usr/bin:/bin:/usr/sbin:/sbin — /opt/homebrew/bin is NOT on it. On a Homebrew box that resolves
    // to /usr/bin/python3, the Command Line Tools stub, which executes but has no pypdf: PDF ingest
    // then refuses with an install instruction the operator has ALREADY followed, against a different
    // interpreter (24PROV-P7, measured 2026-08-24). Pin the one that can actually do the work.
    //
    // Fail-open: if none of the candidates has pypdf we inject nothing and the box keeps its existing
    // behaviour — text ingest works, PDF ingest refuses with the named remedy. Not having pypdf is a
    // real state and must stay reachable.
    private static let pythonCandidates = [
        "/opt/homebrew/bin/python3",
        "/usr/local/bin/python3",
        "/usr/bin/python3",
    ]

    private static func pinPythonInterpreter() {
        for candidate in pythonCandidates {
            guard FileManager.default.isExecutableFile(atPath: candidate) else { continue }
            let probe = Process()
            probe.executableURL = URL(fileURLWithPath: candidate)
            probe.arguments = ["-c", "import pypdf"]
            probe.standardOutput = FileHandle.nullDevice
            probe.standardError = FileHandle.nullDevice
            guard (try? probe.run()) != nil else { continue }
            probe.waitUntilExit()
            if probe.terminationStatus == 0 {
                setLaunchdEnv("SCD_PYTHON", candidate)
                NSLog("superConductor: pinned SCD_PYTHON=%@ (imports pypdf)", candidate)
                return
            }
        }
        NSLog("superConductor: no candidate python3 imports pypdf — SCD_PYTHON left unset; " +
              "text ingest works, PDF ingest will refuse with its remedy")
    }

    // The LaunchAgents start at login (RunAtLoad), BEFORE this shell ever runs — so superd and
    // scd are already up with a stale environment by the time we inject. A kickstart -k restarts
    // superd; its KeepAlive respawns scd, which then picks up SUPERD_TARGET_ARGV, SC_LOADOUT and
    // SC_ENTAIL_*. Without this the operator must kick superd by hand after every cold boot
    // (measured 2026-08-24). Best-effort: a failure here leaves the appliance in its honest cold
    // state, which is what it was in anyway.
    private static func restartSuperd() {
        let task = Process()
        task.executableURL = URL(fileURLWithPath: "/bin/launchctl")
        task.arguments = ["kickstart", "-k", "gui/\(getuid())/com.superconductor.superd"]
        do {
            try task.run()
            task.waitUntilExit()
            NSLog("superConductor: superd restarted to pick up the injected environment (status %d)",
                  task.terminationStatus)
        } catch {
            NSLog("superConductor: superd restart failed: %@ — the appliance keeps its prior environment " +
                  "until the next login or a manual `launchctl kickstart -k gui/$(id -u)/com.superconductor.superd`",
                  String(describing: error))
        }
    }

    private static func setLaunchdEnv(_ key: String, _ value: String) {
        let p = Process()
        p.executableURL = URL(fileURLWithPath: "/bin/launchctl")
        p.arguments = ["setenv", key, value]
        try? p.run()
        p.waitUntilExit()
    }

    private static func unsetLaunchdEnv(_ key: String) {
        let p = Process()
        p.executableURL = URL(fileURLWithPath: "/bin/launchctl")
        p.arguments = ["unsetenv", key]
        try? p.run()
        p.waitUntilExit()
    }

    private static func register(agent plistName: String) {
        let service = SMAppService.agent(plistName: plistName)
        do {
            try service.register()
            NSLog("superConductor: registered %@ (status %d)", plistName, service.status.rawValue)
        } catch {
            NSLog("superConductor: register %@ failed: %@ (status %d) — approve in System Settings › General › Login Items, or launch from a real install location (not DerivedData)",
                  plistName, String(describing: error), service.status.rawValue)
        }
    }
}
