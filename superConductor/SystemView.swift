import SwiftUI
import Combine   // @Published/ObservableObject: explicit under MEMBER_IMPORT_VISIBILITY (SE-0444)

// P8 — System is read-only: Custody / Network / Tripwire / Build cards, the loadout as a table of
// role · model · origin · lineage · digest, and integrity checks. No control on this surface mutates
// anything (G-L57-e: every route it depends on refuses non-GET server-side). `digest`/`lineage` are
// H-L57-1 holes — the wire serves `name/capability/tier/origin/resident` only; rendered as a dash.
//
// ROUND 2: the Integrity panel below is wired against `/v1/transparency` for its one genuinely live row
// (record checkpoint — count + latest entry). Tripwire has NO live route anywhere on this wire (searched
// `cmd/scd/*.go` for a served field — none exists; `scripts/lineage.sh`/`just tripwire` are dev-time
// checks, not appliance state) — it stays a placeholder, same as Custody/Network, rather than presenting
// a value this surface cannot actually establish.
struct SystemView: View {
    @ObservedObject var appliance: ApplianceState
    @StateObject private var record = RecordCheckpointModel()

    var body: some View {
        ScrollView {
            content.padding(20)
        }
        .background(Theme.ground)
        .onAppear {
            record.load()
            Task { await appliance.reloadInventory() }
        }
    }

    private var content: some View {
        VStack(alignment: .leading, spacing: 18) {
            Text("System").font(Theme.sans(18, weight: .semibold)).foregroundColor(Theme.text)

            HStack(spacing: 12) {
                if let p = appliance.posture {
                    card("Custody", value: p.custody, note: "as the appliance attests it")
                    card("Network", value: p.network, note: "as the appliance attests it")
                }
                if ShellFlags.showUnwired {
                    card("Tripwire", value: "—", note: "no live route on the wire")   // 24SELF-P3: undefined
                }
                card("Build", value: appliance.reachable ? "reachable" : "unreachable",
                     note: appliance.status.map {
                         "\($0.capabilities.count) capabilit\($0.capabilities.count == 1 ? "y" : "ies") reporting"
                     } ?? "no status yet")
            }

            // The roster is empty on today's wire (/v1/roster serves `[]`); the table is drawn only when
            // there is a row to put in it.
            if let inventory = appliance.inventory {
                InventoryView(inventory: inventory)
            } else if ShellFlags.showUnwired || !appliance.roster.isEmpty {
                Text("LOADOUT").font(Theme.sans(11, weight: .semibold)).foregroundColor(Theme.dim)
                loadoutTable
            }

            Text("INTEGRITY").font(Theme.sans(11, weight: .semibold)).foregroundColor(Theme.dim)
            integrityPanel

            Text("This page is read-only. Nothing on it can change the appliance.")
                .font(Theme.sans(11)).foregroundColor(Theme.dim)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var integrityPanel: some View {
        VStack(spacing: 0) {
            if ShellFlags.showUnwired {
                integrityRow("Corpus digest", "—", note: "not served yet (H-L57-1)")
            }
            integrityRow("Record checkpoint", record.summary, note: record.note)
            if ShellFlags.showUnwired {
                integrityRow("Mission generation", "—", note: "not served yet (H-L57-1)")
                integrityRow("Index custody", "—", note: "not served yet (H-L57-1)")
                integrityRow("Lineage census", "—", note: "not served yet (H-L57-1)")
                integrityRow("Undeclared objects", "—", note: "not served yet (H-L57-1)")
            }
        }
        .background(Theme.panel)
        .cornerRadius(8)
    }

    private func integrityRow(_ label: String, _ value: String, note: String) -> some View {
        HStack(alignment: .top) {
            Text(label).font(Theme.sans(12)).foregroundColor(Theme.muted)
                .frame(width: 160, alignment: .leading)
            Text(value).font(Theme.mono(12)).foregroundColor(Theme.text)
                .frame(width: 220, alignment: .leading)
            Text(note).font(Theme.sans(10)).foregroundColor(Theme.dim)
        }
        .padding(.vertical, 6).padding(.horizontal, 10)
    }

    private func card(_ title: String, value: String, note: String) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(title.uppercased()).font(Theme.sans(10, weight: .semibold)).foregroundColor(Theme.dim)
            Text(value).font(Theme.mono(15, weight: .medium)).foregroundColor(Theme.text)
            Text(note).font(Theme.sans(10)).foregroundColor(Theme.dim).lineLimit(2)
        }
        .padding(12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.panel)
        .cornerRadius(8)
    }

    // P8 / design doc: "role · model · origin · lineage · digest" — role is the roster row's capability
    // (the trust-path role a model plays); tier/resident stay off this table to match the frozen column
    // set exactly rather than adding columns the design doc did not name.
    private var loadoutTable: some View {
        VStack(spacing: 0) {
            HStack {
                Text("ROLE").frame(width: 110, alignment: .leading)
                Text("MODEL").frame(maxWidth: .infinity, alignment: .leading)
                Text("ORIGIN").frame(width: 90, alignment: .leading)
                if ShellFlags.showUnwired {
                    Text("LINEAGE").frame(width: 90, alignment: .leading)
                    Text("DIGEST").frame(width: 90, alignment: .leading)
                }
            }
            .font(Theme.sans(10, weight: .semibold)).foregroundColor(Theme.dim)
            .padding(.vertical, 6).padding(.horizontal, 8)
            Divider().overlay(Theme.line)

            if appliance.roster.isEmpty {
                Text("roster not yet exposed on the wire").font(Theme.sans(12)).foregroundColor(Theme.dim)
                    .padding(.vertical, 16)
            } else {
                ForEach(appliance.roster) { row in
                    HStack {
                        Text(row.capability).frame(width: 110, alignment: .leading)
                        Text(row.name).font(Theme.mono(12)).foregroundColor(Theme.text)
                            .frame(maxWidth: .infinity, alignment: .leading).lineLimit(1)
                        Text(row.origin).frame(width: 90, alignment: .leading)
                        if ShellFlags.showUnwired {
                            Text("—").frame(width: 90, alignment: .leading)
                            Text("—").frame(width: 90, alignment: .leading)
                        }
                    }
                    .font(Theme.sans(12)).foregroundColor(Theme.muted)
                    .padding(.vertical, 6).padding(.horizontal, 8)
                    Divider().overlay(Theme.line.opacity(0.5))
                }
            }
        }
        .background(Theme.panel)
        .cornerRadius(8)
    }
}

// The one genuinely-live Integrity row (ROUND 2): loads `/v1/transparency` once on appear and reports the
// entry count + the latest entry's id/time. Everything else in the panel has no wire route to read at all
// (searched, none found) and stays a labelled placeholder rather than presenting invented state.
@MainActor
final class RecordCheckpointModel: ObservableObject {
    @Published var summary = "—"
    @Published var note = "loading…"

    func load() {
        Task {
            guard let run = try? RunHandle.discover() else {
                note = "appliance unreachable"; return
            }
            guard let rows = try? await ApplianceAPI.record(on: run) else {
                summary = "unavailable"; note = "the record could not be read"; return
            }
            // `/v1/transparency` serves the record MOST RECENT FIRST and at most 1,000 rows (measured
            // 2026-10-11: first = today's latest ask, last = an entry from 2026-09-02). The latest entry is
            // therefore rows.first — this row used rows.last and showed a five-week-old entry as "latest" —
            // and a full page means "at least", not "exactly".
            guard let latest = rows.first else {
                summary = "0 entries"; note = "record is empty"; return
            }
            let count = rows.count >= 1000 ? "1,000 or more entries" : "\(rows.count) entries"
            summary = "\(count) · latest \(latest.id.prefix(8))"
            note = latest.time
        }
    }
}
