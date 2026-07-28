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
//   Restart  — the recovery supervisor (superd) already KeepAlive-respawns scd; a field Restart is the
//              supervisor's blunt primitive with no dependencies (docs/02 L5.6). superd's control surface
//              is its run-dir (probe.json / deploy.json), not a socket — wiring owed.
//   Repair   — needs a working router to diagnose, which is why the lifeboat cannot offer it standalone
//              (docs/02 L5.6). Owed.
//   Zeroize  — the ONE irreversible act: POST /v1/operator/zeroize with a signed operator (SE) grant for
//              the auth.Zeroize gate (services/operator/operator.go; docs/07 §2 S.4). Grant path owed.

final class RecoveryAppDelegate: NSObject, NSApplicationDelegate {
    func applicationDidFinishLaunching(_ note: Notification) {
        // A bare Mach-O SwiftUI executable is otherwise treated as a background accessory; force it to be
        // a real, foreground UI process so the lifeboat window actually surfaces (mirrors the shell).
        NSApp.setActivationPolicy(.regular)
        NSApp.activate(ignoringOtherApps: true)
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
                    lastAction = "Restart — stub. superd (the supervisor) respawns scd via its run-dir (owed)."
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
        timer = Timer.scheduledTimer(withTimeInterval: step, repeats: true) { t in
            progress += step / holdDuration
            if progress >= 1 {
                t.invalidate(); timer = nil; progress = 0
                onConfirm()
            }
        }
    }

    private func cancel() {
        timer?.invalidate(); timer = nil
        progress = 0
    }
}
