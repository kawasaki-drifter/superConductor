import Foundation
import ServiceManagement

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

        register(agent: superdPlist)
        register(agent: recoveryPlist)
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
