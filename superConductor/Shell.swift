import SwiftUI
import AppKit

// L5.7 "Instrument" — the unified shell. P1: exactly one main window, a persistent left rail (~240pt)
// listing Ask · Library · System · Provision · Recovery, a 48pt top status strip that never leaves the
// screen, and a content area that swaps by selection. Re-presents L5.1–L5.5's verbs; decides nothing new.
enum ShellSurface: String, CaseIterable, Identifiable {
    case ask = "Ask"
    case library = "Library"
    case system = "System"
    case provision = "Provision"
    case recovery = "Recovery"

    var id: String { rawValue }
    var systemImage: String {
        switch self {
        case .ask: return "magnifyingglass"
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
    @State private var selection: ShellSurface = .ask

    var body: some View {
        VStack(spacing: 0) {
            StatusStripView(appliance: appliance)
            Divider().overlay(Theme.line)
            HStack(spacing: 0) {
                RailView(selection: $selection, appliance: appliance)
                Divider().overlay(Theme.line)
                content
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .background(Theme.ground)
        .frame(minWidth: 960, minHeight: 640)
        .preferredColorScheme(.dark)
        .onAppear { appliance.start() }
        .onDisappear { appliance.stop() }
        // P6 — "activating [a citation/worth-a-look row] opens that document in Library": Ask/worth-a-look
        // set LibraryNavigation.shared.pendingDocFilter and post this notification; the shell owns the
        // rail selection, so it is the one place that can actually switch surfaces in response.
        .onReceive(NotificationCenter.default.publisher(for: .openLibrarySurface)) { _ in
            selection = .library
        }
    }

    @ViewBuilder
    private var content: some View {
        switch selection {
        case .ask:       AskView(m: askModel)
        case .library:   LibraryView()
        case .system:    SystemView(appliance: appliance)
        case .provision: ProvisionView(appliance: appliance)
        case .recovery:  RecoveryLaunchView()
        }
    }
}

// P1's rail: ~240pt, persistent, the 5 surfaces (Recovery launches the separate L5.6 app rather than
// swapping content — it is a distinct process, not a surface this window renders). P2's rail footer:
// Custody / Network / Mission id, from live state, never cached.
struct RailView: View {
    @Binding var selection: ShellSurface
    @ObservedObject var appliance: ApplianceState

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            VStack(alignment: .leading, spacing: 2) {
                ForEach(ShellSurface.allCases) { surface in
                    RailRow(surface: surface, selected: selection == surface) { selection = surface }
                }
            }
            .padding(.top, 12)

            Spacer()

            Divider().overlay(Theme.line)
            VStack(alignment: .leading, spacing: 4) {
                footerRow("Custody", "—")           // H-L57-1: not served yet
                footerRow("Network", "—")           // H-L57-1: not served yet
                footerRow("Mission", "—")           // H-L57-1: not served yet
            }
            .padding(12)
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

            if let generator = appliance.roster.first(where: { $0.capability == "generation" || $0.capability == "reasoning" }) {
                Text(generator.name).font(Theme.mono(11)).foregroundColor(Theme.muted)
            }

            Spacer()

            Text("digest —").font(Theme.mono(10)).foregroundColor(Theme.dim)     // H-L57-1
            Text("tripwire —").font(Theme.mono(10)).foregroundColor(Theme.dim)   // H-L57-1
        }
        .padding(.horizontal, 16)
        .frame(height: 48)
        .background(Theme.panel)
    }
}

// Recovery (L5.6) is a separate app — this surface launches it rather than rendering it inline (P1: "no
// surface opens its own window" governs the OTHER four; Recovery is explicitly named as the one exception
// in the design doc, since it is a distinct process by design, not a swapped content pane).
struct RecoveryLaunchView: View {
    var body: some View {
        VStack(spacing: 12) {
            Text("Recovery runs as a separate application (L5.6) — a peer LaunchAgent, always alive, "
                 + "independent of this shell so it can act if superConductor itself is unhealthy.")
                .font(Theme.sans(13)).foregroundColor(Theme.muted)
                .frame(maxWidth: 420)
                .multilineTextAlignment(.center)
            Button("Open Recovery") { launchRecovery() }
                .buttonStyle(.borderedProminent)
                .tint(Theme.teal)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    private func launchRecovery() {
        let url = Bundle.main.bundleURL
            .appendingPathComponent("Contents/MacOS/superConductorRecovery.app")
        NSWorkspace.shared.open(url)
    }
}
