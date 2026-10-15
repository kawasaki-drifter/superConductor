import SwiftUI
import AppKit

// L5.7 "Instrument" — the unified shell. P1: exactly one main window, a persistent left rail (~240pt)
// listing Ask · Library · System · Provision · Recovery, a 48pt top status strip that never leaves the
// screen, and a content area that swaps by selection. Re-presents L5.1–L5.5's verbs; decides nothing new.
enum ShellSurface: String, CaseIterable, Identifiable {
    case ask = "Ask"
    case code = "Code"
    case library = "Library"
    case system = "System"
    case provision = "Provision"
    case recovery = "Recovery"

    var id: String { rawValue }
    var systemImage: String {
        switch self {
        case .ask: return "magnifyingglass"
        case .code: return "hammer"
        case .library: return "books.vertical"
        case .system: return "gauge"
        case .provision: return "square.and.arrow.down"
        case .recovery: return "lifepreserver"
        }
    }
}

struct Shell: View {
    @StateObject private var appliance = ApplianceState()
    // R3-2: session persistence — owned here, ABOVE the swapped content area, so switching to another
    // surface and back to Ask leaves the question, the result and the scroll exactly as they were. A
    // fresh AskModel per `case .ask: AskView()` (the pre-R3-2 shape) is reborn empty on every visit
    // because the switch statement below rebuilds that case's view from scratch each time.
    @StateObject private var askModel = AskModel()
    // S1: the Code rail entry is drawn only when `GET /v1/code` reports serving — codeModel owns
    // that poll, and lives here (not inside the switch) for the same R3-2 persistence reason askModel
    // does: leaving Code and coming back must not re-lose the open workspace/task/result state.
    @StateObject private var codeModel = CodeModel()
    @State private var selection: ShellSurface = .ask

    var body: some View {
        VStack(spacing: 0) {
            StatusStripView(appliance: appliance)
            Divider().overlay(Theme.line)
            HStack(spacing: 0) {
                RailView(selection: $selection, appliance: appliance, codeModel: codeModel)
                Divider().overlay(Theme.line)
                content
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .background(Theme.ground)
        .frame(minWidth: 960, minHeight: 640)
        .preferredColorScheme(.dark)
        .onAppear { appliance.start(); codeModel.start() }
        .onDisappear { appliance.stop(); codeModel.stop() }
        // P6 — "activating [a citation/worth-a-look row] opens that document in Library": Ask/worth-a-look
        // set LibraryNavigation.shared.pendingDoc and post this notification; the shell owns the
        // rail selection, so it is the one place that can actually switch surfaces in response.
        .onReceive(NotificationCenter.default.publisher(for: .openLibrarySurface)) { _ in
            selection = .library
        }
    }

    @ViewBuilder
    private var content: some View {
        switch selection {
        case .ask:       AskView(m: askModel)
        case .code:      CodeView(m: codeModel)
        case .library:   LibraryView()
        case .system:    SystemView(appliance: appliance)
        case .provision: ProvisionView(appliance: appliance)
        case .recovery:  RecoveryLaunchView()
        }
    }
}

// P1's rail: ~240pt, persistent, the 5 surfaces (Recovery launches the separate L5.6 app rather than
// swapping content — it is a distinct process, not a surface this window renders). P2's rail footer:
// Custody / Network / Mission id, from live state, never cached. S1: Code is a SIXTH entry, drawn
// only when it can work (`codeModel.serving`) — absent, not disabled, until then (`R3-7`).
struct RailView: View {
    @Binding var selection: ShellSurface
    @ObservedObject var appliance: ApplianceState
    @ObservedObject var codeModel: CodeModel

    private var visibleSurfaces: [ShellSurface] {
        ShellSurface.allCases.filter { $0 != .code || codeModel.serving }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            VStack(alignment: .leading, spacing: 2) {
                ForEach(visibleSurfaces) { surface in
                    RailRow(surface: surface, selected: selection == surface) { selection = surface }
                }
            }
            .padding(.top, 12)

            Spacer()

            // Drawn when, and only when, the appliance serves /v1/posture (docs/07 rev 2, H-L57-1). The
            // values are the appliance's own words — including the literal "unknown" — never the shell's.
            if let p = appliance.posture {
                Divider().overlay(Theme.line)
                VStack(alignment: .leading, spacing: 4) {
                    footerRow("Custody", p.custody)
                    footerRow("Network", p.network)
                    footerRow("Mission", p.missionID.count > 14 ? String(p.missionID.prefix(12)) + "…" : p.missionID)
                }
                .padding(12)
            }
        }
        .frame(width: 240)
        .background(Theme.rail)
    }

    private func footerRow(_ label: String, _ value: String) -> some View {
        HStack {
            Text(label.uppercased()).font(Theme.sans(9, weight: .semibold)).foregroundColor(Theme.dim)
            Spacer()
            Text(value).font(Theme.mono(11)).foregroundColor(Theme.muted)
        }
    }
}

private struct RailRow: View {
    let surface: ShellSurface
    let selected: Bool
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 8) {
                Image(systemName: surface.systemImage).frame(width: 18)
                Text(surface.rawValue).font(Theme.sans(13, weight: .medium))
                Spacer()
            }
            .foregroundColor(selected ? Theme.text : Theme.muted)
            .padding(.horizontal, 12).padding(.vertical, 8)
            .background(selected ? Theme.raised : Color.clear)
            .cornerRadius(6)
        }
        .buttonStyle(.plain)
        .padding(.horizontal, 6)
    }
}

// P2's top strip: serving address, generator model + digest, corpus documents + sections, tripwire —
// 48pt, never leaves the screen. Digest/tripwire are H-L57-1 holes; the serving address and generator
// model come from live roster/RunHandle state where available.
struct StatusStripView: View {
    @ObservedObject var appliance: ApplianceState

    var body: some View {
        HStack(spacing: 16) {
            Label(appliance.reachable ? "connected" : "unreachable",
                  systemImage: appliance.reachable ? "circle.fill" : "circle")
                .foregroundColor(appliance.reachable ? Theme.teal : Theme.dim)
                .font(Theme.sans(11, weight: .medium))

            if let generator = appliance.roster.first(where: { ["reason", "reasoning", "generation"].contains($0.capability) }) {
                Text(generator.name).font(Theme.mono(11)).foregroundColor(Theme.muted)
            } else if let generator = appliance.inventory?.generator {
                // The roster is empty on a cold boot (24ROSTER-P1); the inventory names the same model.
                Text(generator.name).font(Theme.mono(11)).foregroundColor(Theme.muted)
            }

            Spacer()

            if ShellFlags.showUnwired {
                Text("digest —").font(Theme.mono(10)).foregroundColor(Theme.dim)     // H-L57-1
                Text("tripwire —").font(Theme.mono(10)).foregroundColor(Theme.dim)   // H-L57-1 / 24SELF-P3
            }
        }
        .padding(.horizontal, 16)
        .frame(height: 48)
        .background(Theme.panel)
    }
}

// Recovery (L5.6) is a separate, always-resident application. R3-6 (operator LIVE read 2026-10-11): the
// "Open Recovery" button this surface used to carry opened `Contents/MacOS/superConductorRecovery.app`,
// a sub-bundle that does not exist (the lifeboat is a bare executable — 24BUNDLE-P1's direction (1) was
// never built), and it failed silently; and the lifeboat's own menu-bar item could not surface a window
// either. The button now SUMMONS the resident lifeboat — it posts the notification the lifeboat listens
// for (superConductorRecovery/Recovery.swift, summonNotification) — and says so plainly when the
// lifeboat is not running instead of failing silently. It launches nothing.
struct RecoveryLaunchView: View {
    @State private var note: String?

    private static let summon = Notification.Name("com.superconductor.recovery.summon")

    private var lifeboatRunning: Bool {
        NSWorkspace.shared.runningApplications.contains {
            $0.executableURL?.lastPathComponent == "superConductorRecovery"
        }
    }

    var body: some View {
        VStack(spacing: 14) {
            Image(systemName: "lifepreserver")
                .font(.system(size: 28)).foregroundColor(Theme.muted)
            Text("Recovery runs on its own, separately from this window, so it still works if "
                 + "superConductor itself is unhealthy. It can restart the appliance.")
                .font(Theme.sans(13)).foregroundColor(Theme.muted)
                .frame(maxWidth: 440)
                .multilineTextAlignment(.center)
            Button("Open Recovery") { openRecovery() }
                .buttonStyle(.borderedProminent)
                .tint(Theme.teal)
            Text(note ?? "You can also open it from the life-preserver icon in the menu bar.")
                .font(Theme.sans(11)).foregroundColor(note == nil ? Theme.dim : Theme.amber)
                .frame(maxWidth: 440)
                .multilineTextAlignment(.center)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    private func openRecovery() {
        guard lifeboatRunning else {
            note = "Recovery isn't running. Quit superConductor and open it again to bring it back."
            return
        }
        note = nil
        DistributedNotificationCenter.default().postNotificationName(
            Self.summon, object: nil, userInfo: nil, deliverImmediately: true)
    }
}
