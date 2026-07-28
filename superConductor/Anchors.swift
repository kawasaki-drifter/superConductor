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

        // superd spawns scd exactly as scripts/run.sh does: `scd --run-dir <dir>`. Injected into the
        // launchd user domain so the committed plist stays path-agnostic.
        setLaunchdEnv("SUPERD_RUN_DIR", run.path)
        setLaunchdEnv("SUPERD_TARGET_CMD", "\(scd) --run-dir \(run.path)")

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
