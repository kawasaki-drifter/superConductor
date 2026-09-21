import SwiftUI
import AppKit

// superConductor operator app — L5.7 "Instrument", the unified shell (P1): ONE window, a persistent left
// rail and status strip, content swapping by selection. Re-presents L5.1–L5.5's verbs (Ask/Library/System/
// Provision/Recovery); decides nothing new (docs/design/L5.7-unified-shell.md). The dark, legible resting
// state is the default (docs/02 §D-L5): offline is not an error, every answer shows its provenance, and a
// NOT-GROUNDED answer is shown as such, never as sourced.

// `swift run` launches a bare SwiftPM executable, not a bundled .app — without a bundle/Info.plist
// macOS treats a SwiftUI app as a background accessory: the window may never surface or take focus.
// This delegate forces the process to be a regular, foreground UI app at launch so the window
// actually appears and comes to front. (A bundled .app would carry this in its Info.plist instead.)
final class AppDelegate: NSObject, NSApplicationDelegate {
    func applicationDidFinishLaunching(_ notification: Notification) {
        NSApp.setActivationPolicy(.regular)
        NSApp.activate(ignoringOtherApps: true)
        // P11 — the fonts are bundled, never fetched. Register before any view renders.
        BundledFonts.register()
        // Bring up the appliance: register the superd + recovery LaunchAgents (§2.3). The app IS the
        // appliance — launching it anchors superd (which spawns scd) and the recovery lifeboat. Idempotent
        // and non-fatal; the shell stays a usable Ask client even if registration is deferred for approval.
        Anchors.register()
    }
    func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool { true }
}

@main
struct SuperConductorApp: App {
    @NSApplicationDelegateAdaptor(AppDelegate.self) var delegate

    var body: some Scene {
        // P1 — exactly one main window, ever. No surface opens its own.
        WindowGroup("superConductor") {
            Shell()
        }
        .windowResizability(.contentSize)
    }
}
