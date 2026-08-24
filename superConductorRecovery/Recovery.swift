import SwiftUI
import AppKit

// superConductorRecovery — the L5.6 lifeboat. A SEPARATE, always-alive executable kept up by its OWN
// launchd KeepAlive agent, NOT a mode of the main app: a process cannot be its own lifeboat
// (docs/00-PRODUCT.md §6 row 2026-07-27; docs/02-DELIVERABLES.md L5.6). Its value is what it LACKS —
// one window, three actions, nothing else (SESSION-BUNDLE-SKELETON.md §5 hazard 4). No terminal, ever.
//
// SKELETON fidelity (Track B session 1): the window exists, is launched by its agent, and survives the
// main app dying. The three actions are honest STUBS that name their real backends — they do not yet
// carry a signed operator grant or drive a live effect. Real wiring, the operator-SE grant path, and the
// health dot are a later session (§2.2d "Polish is a later session"). What is deliberately absent is
// shown as absent (docs/03-METHOD.md), never faked.
//
//   Restart  — WIRED. `launchctl kickstart -k gui/<uid>/com.superconductor.superd`, the same call
//              Anchors.restartSuperd() already makes; superd's own KeepAlive respawns scd. NOT
//              probe.json: that surface reports a health verdict superd counts toward hysteresis, and an
//              operator restart is not a health event (docs/02 L5.6, docs/01 §5.6).
//   Repair   — needs a working router to diagnose, which is why the lifeboat cannot offer it standalone
//              (docs/02 L5.6). Owed.
//   Zeroize  — the ONE irreversible act: POST /v1/operator/zeroize with a signed operator (SE) grant for
//              the auth.Zeroize gate (services/operator/operator.go; docs/07 §2 S.4). Grant path owed.

final class RecoveryAppDelegate: NSObject, NSApplicationDelegate {
    private var statusItem: NSStatusItem?

    func applicationDidFinishLaunching(_ note: Notification) {
        // The lifeboat is RESIDENT, not INTRUSIVE. It must be running before it is needed (its agent
        // has RunAtLoad + KeepAlive), but it must not take the screen from the Ask shell to prove it.
        // Measured 2026-08-24: .regular + activate(ignoringOtherApps:) on every launch AND every
        // KeepAlive respawn put this window over the shell, so opening superConductor.app looked
        // like a no-op to the operator.
        //
        // .accessory keeps the process alive with no dock icon and no window. The status item below
        // is the summon path — it is drawn by this same process, so it is exactly as available as the
        // lifeboat itself: if this process lives, the operator can reach it.
        NSApp.setActivationPolicy(.accessory)
        installStatusItem()
        // Do NOT activate. The window surfaces only when summoned (below) — or, later, when a health
        // check finds scd unreachable (§2.2d, owed).
        //
        // .accessory alone is NOT enough: it removes the Dock icon, but SwiftUI's WindowGroup still
        // CREATES AND SHOWS its window at launch regardless of activation policy. Measured 2026-08-24
        // after a reboot — policy was .accessory and the recovery surface still appeared unasked over
        // the Ask shell. Close it here; summon() brings it back. The async hop is required: at
        // applicationDidFinishLaunching the WindowGroup's window does not exist yet, so closing
        // synchronously closes nothing.
        // orderOut, NOT close: close() tears down a SwiftUI WindowGroup's window and SwiftUI does not
        // rebuild it on demand, so summon() below would have nothing left to bring forward — measured
        // 2026-08-24, the menu-bar item appeared to do nothing. orderOut hides the window while keeping
        // the object alive and in NSApp.windows, which is exactly what a summonable lifeboat needs.
        DispatchQueue.main.async {
            NSApp.windows.forEach { $0.orderOut(nil) }
        }
    }

    private func installStatusItem() {
        let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        item.button?.image = NSImage(systemSymbolName: "lifepreserver",
                                     accessibilityDescription: "superConductor Recovery")
        item.button?.target = self
        item.button?.action = #selector(summon)
        item.button?.toolTip = "superConductor — Recovery"
        statusItem = item
    }

    @objc private func summon() {
        // Become a real foreground app only for as long as the operator is using the lifeboat.
        NSApp.setActivationPolicy(.regular)
        NSApp.activate(ignoringOtherApps: true)
        // The window was hidden with orderOut at launch, not closed, so it is still here. Skip the
        // status item's own window, which is also in NSApp.windows and is not the lifeboat.
        let panel = NSApp.windows.first { $0.contentViewController != nil || $0.isReleasedWhenClosed == false }
        (panel ?? NSApp.windows.first)?.makeKeyAndOrderFront(nil)
    }

    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool {
        if !flag { summon() }
        return true
    }

    // The lifeboat stays resident when its window closes — KeepAlive would relaunch it regardless, but not
    // terminating on last-window-close keeps a single incarnation rather than churning.
    func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool { false }
}

@main
struct SuperConductorRecovery: App {
    @NSApplicationDelegateAdaptor(RecoveryAppDelegate.self) var delegate

    var body: some Scene {
        WindowGroup("superConductor — Recovery") {
            RecoveryView()
                .frame(minWidth: 420, minHeight: 360)
                .preferredColorScheme(.dark)
        }
        .windowResizability(.contentSize)
    }
}

struct RecoveryView: View {
    @State private var lastAction: String = "Recovery shell ready. Hold an action to confirm."

    var body: some View {
        VStack(alignment: .leading, spacing: 20) {
            VStack(alignment: .leading, spacing: 4) {
                Text("Recovery")
                    .font(.largeTitle.weight(.semibold))
                Text("Works when the app is dead.")
                    .font(.callout)
                    .foregroundStyle(.secondary)
            }

            VStack(spacing: 12) {
                HoldToConfirmButton(title: "Repair", tint: .blue) {
                    lastAction = "Repair — stub. Needs a working router to diagnose (owed)."
                }
                HoldToConfirmButton(title: "Restart", tint: .orange) {
                    restartSupervisor()
                }
                HoldToConfirmButton(title: "Zeroize", tint: .red) {
                    lastAction = "Zeroize — stub. POST /v1/operator/zeroize needs a signed operator grant (owed)."
                }
            }

            Spacer()

            Text(lastAction)
                .font(.footnote)
                .foregroundStyle(.secondary)
                .fixedSize(horizontal: false, vertical: true)
        }
        .padding(24)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    // Restart — the supervisor's blunt primitive (docs/02 L5.6). superd is restarted through its own
    // launchd agent; its KeepAlive respawns scd. NOT probe.json: that surface reports a health verdict
    // superd counts toward hysteresis, and an operator restart is not a health event — five presses
    // would trip escalation and halt all remediation (docs/01 §5.6).
    //
    // The sealed corpus survives this by construction (24WIRE-P1): it is ciphertext at rest, reopened
    // through the SE-wrapped DEK on the next boot. Measured across two restart cycles and one bundle
    // upgrade.
    private func restartSupervisor() {
        lastAction = "Restart — restarting the supervisor…"
        Task.detached {
            let task = Process()
            task.executableURL = URL(fileURLWithPath: "/bin/launchctl")
            task.arguments = ["kickstart", "-k", "gui/\(getuid())/com.superconductor.superd"]
            let errPipe = Pipe()
            task.standardError = errPipe
            let result: String
            do {
                try task.run()
                task.waitUntilExit()
                if task.terminationStatus == 0 {
                    result = "Restart — supervisor restarted. scd is respawning; the sealed corpus is unaffected."
                } else {
                    let detail = String(data: errPipe.fileHandleForReading.readDataToEndOfFile(),
                                        encoding: .utf8)?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
                    result = "Restart — launchctl exited \(task.terminationStatus)."
                        + (detail.isEmpty ? "" : " \(detail)")
                        + " The appliance is unchanged."
                }
            } catch {
                result = "Restart — could not run launchctl: \(error). The appliance is unchanged."
            }
            await MainActor.run { lastAction = result }
        }
    }
}

// A press-and-hold button: the destructive-adjacent actions require a deliberate ~1.5s hold, not a click
// (docs/02 L5.6 "hold-to-confirm"). The ring fills while held; releasing early cancels.
struct HoldToConfirmButton: View {
    let title: String
    let tint: Color
    let onConfirm: () -> Void

    private let holdDuration: TimeInterval = 1.5
    @State private var progress: Double = 0
    @State private var timer: Timer?

    var body: some View {
        ZStack {
            RoundedRectangle(cornerRadius: 10)
                .fill(tint.opacity(0.15))
            GeometryReader { geo in
                RoundedRectangle(cornerRadius: 10)
                    .fill(tint.opacity(0.35))
                    .frame(width: geo.size.width * progress)
            }
            Text(progress > 0 && progress < 1 ? "Hold…" : title)
                .font(.headline)
                .foregroundStyle(tint)
        }
        .frame(height: 48)
        .contentShape(Rectangle())
        .gesture(
            DragGesture(minimumDistance: 0)
                .onChanged { _ in if timer == nil { start() } }
                .onEnded { _ in cancel() }
        )
        .accessibilityLabel("\(title). Press and hold to confirm.")
    }

    private func start() {
        let step = 0.02
        // RunLoop.main.add(_:forMode: .common), NOT Timer.scheduledTimer. scheduledTimer installs the
        // timer in the run loop's .default mode, but while a mouse button is held AppKit runs the loop
        // in .eventTracking mode — where a .default-mode timer never fires. The hold gesture is, by
        // definition, always inside that tracking loop, so the progress bar never advanced and
        // onConfirm never ran: the operator held Restart for five seconds and nothing happened
        // (measured 2026-08-24). .common includes both modes.
        let t = Timer(timeInterval: step, repeats: true) { t in
            progress += step / holdDuration
            if progress >= 1 {
                t.invalidate(); timer = nil; progress = 0
                onConfirm()
            }
        }
        RunLoop.main.add(t, forMode: .common)
        timer = t
    }

    private func cancel() {
        timer?.invalidate(); timer = nil
        progress = 0
    }
}
