import SwiftUI

// P8 — System is read-only: Custody / Network / Tripwire / Build cards, the loadout as a table of
// role · model · origin · lineage · digest, and integrity checks. No control on this surface mutates
// anything (G-L57-e: every route it depends on refuses non-GET server-side). `digest`/`lineage` are
// H-L57-1 holes — the wire serves `name/capability/tier/origin/resident` only; rendered as a dash.
struct SystemView: View {
    @ObservedObject var appliance: ApplianceState

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            Text("System").font(Theme.sans(18, weight: .semibold)).foregroundColor(Theme.text)

            HStack(spacing: 12) {
                card("Custody", value: "—", note: "not served yet (H-L57-1)")
                card("Network", value: "—", note: "not served yet (H-L57-1)")
                card("Tripwire", value: "—", note: "not served yet (H-L57-1)")
                card("Build", value: appliance.reachable ? "reachable" : "unreachable",
                     note: appliance.status.map { "\($0.capabilities.count) capabilities" } ?? "no status yet")
            }

            Text("LOADOUT").font(Theme.sans(11, weight: .semibold)).foregroundColor(Theme.dim)
            loadoutTable

            Text("Every read-only route this surface depends on refuses a non-GET method server-side "
                 + "(gates/L5.7 G-L57-e) — this page cannot mutate the appliance.")
                .font(Theme.sans(11)).foregroundColor(Theme.dim)

            Spacer()
        }
        .padding(20)
        .background(Theme.ground)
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

    private var loadoutTable: some View {
        VStack(spacing: 0) {
            HStack {
                Text("MODEL").frame(maxWidth: .infinity, alignment: .leading)
                Text("CAPABILITY").frame(width: 110, alignment: .leading)
                Text("TIER").frame(width: 80, alignment: .leading)
                Text("ORIGIN").frame(width: 90, alignment: .leading)
                Text("LINEAGE").frame(width: 80, alignment: .leading)
                Text("DIGEST").frame(width: 90, alignment: .leading)
                Text("RESIDENT").frame(width: 70, alignment: .trailing)
            }
            .font(Theme.sans(10, weight: .semibold)).foregroundColor(Theme.dim)
            .padding(.vertical, 6).padding(.horizontal, 8)
            Divider().overlay(Theme.line)

            if appliance.roster.isEmpty {
                Text("No loadout served.").font(Theme.sans(12)).foregroundColor(Theme.dim)
                    .padding(.vertical, 16)
            } else {
                ForEach(appliance.roster) { row in
                    HStack {
                        Text(row.name).font(Theme.mono(12)).foregroundColor(Theme.text)
                            .frame(maxWidth: .infinity, alignment: .leading).lineLimit(1)
                        Text(row.capability).frame(width: 110, alignment: .leading)
                        Text(row.tier).frame(width: 80, alignment: .leading)
                        Text(row.origin).frame(width: 90, alignment: .leading)
                        Text("—").frame(width: 80, alignment: .leading)
                        Text("—").frame(width: 90, alignment: .leading)
                        Text(row.resident ? "yes" : "no").frame(width: 70, alignment: .trailing)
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
