import SwiftUI

// System's inventory (GET /v1/inventory): the models this appliance uses with the provenance its loadout
// records for each, and the versions of the open-source components underneath. Read-only. Every cell is
// what the appliance served; an empty value is drawn as "not recorded" and never filled in here.
struct InventoryView: View {
    let inventory: Inventory

    private var runtimes: [Inventory.Tool] { inventory.tools.filter { $0.kind == "runtime" } }
    private var goModules: [Inventory.Tool] { inventory.tools.filter { $0.kind == "go-module" } }
    private var pyPackages: [Inventory.Tool] { inventory.tools.filter { $0.kind == "python-package" } }

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            VStack(alignment: .leading, spacing: 8) {
                Text("MODELS").font(Theme.sans(11, weight: .semibold)).foregroundColor(Theme.dim)
                if inventory.loadout != "loaded" {
                    Text(inventory.loadout == "none"
                         ? "No loadout is provisioned on this appliance."
                         : "The loadout this appliance was started with could not be read.")
                        .font(Theme.sans(12)).foregroundColor(Theme.amber)
                }
                modelsTable
                Text("Origin and licence appear only where the loadout records them. Digests are sha256 — hover for the full value. "
                     + "“verified”: the engine holds exactly the pinned model right now. "
                     + "“held by engine”: in use, but no pin says which bytes it should be.")
                    .font(Theme.sans(10)).foregroundColor(Theme.dim)
                    .fixedSize(horizontal: false, vertical: true)
            }

            VStack(alignment: .leading, spacing: 8) {
                Text("OPEN-SOURCE COMPONENTS").font(Theme.sans(11, weight: .semibold)).foregroundColor(Theme.dim)
                componentsTable
                if !goModules.isEmpty {
                    libraryGroup("Go libraries compiled into the appliance", goModules, columns: 2)
                }
                if !pyPackages.isEmpty {
                    libraryGroup("Python packages in the Docling tree", pyPackages, columns: 3)
                }
            }
        }
    }

    // MARK: models

    private var modelsTable: some View {
        VStack(spacing: 0) {
            HStack(alignment: .top, spacing: 10) {
                Text("ROLE").frame(width: 100, alignment: .leading)
                Text("MODEL").frame(maxWidth: .infinity, alignment: .leading)
                Text("RUN BY").frame(width: 170, alignment: .leading)
                Text("ORIGIN").frame(width: 90, alignment: .leading)
                Text("LICENCE").frame(width: 90, alignment: .leading)
                Text("DIGEST").frame(width: 150, alignment: .leading)
                Text("PINNED BY").frame(width: 90, alignment: .leading)
                Text("STATE").frame(width: 110, alignment: .leading)
            }
            .font(Theme.sans(10, weight: .semibold)).foregroundColor(Theme.dim)
            .padding(.vertical, 6).padding(.horizontal, 10)
            Divider().overlay(Theme.line)

            if inventory.models.isEmpty {
                Text("The appliance reports no models.").font(Theme.sans(12)).foregroundColor(Theme.dim)
                    .padding(.vertical, 14)
            }
            ForEach(inventory.models) { m in
                HStack(alignment: .top, spacing: 10) {
                    Text(m.role).frame(width: 100, alignment: .leading)
                    Text(m.name).font(Theme.mono(12)).foregroundColor(Theme.text)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .fixedSize(horizontal: false, vertical: true)
                        .textSelection(.enabled)
                    Text(m.runtime).frame(width: 170, alignment: .leading)
                    recorded(m.origin).frame(width: 90, alignment: .leading)
                    recorded(m.license).frame(width: 90, alignment: .leading)
                    digestCell(m).frame(width: 150, alignment: .leading)
                    Text(m.pinnedBy).foregroundColor(m.pinnedBy == "none" ? Theme.amber : Theme.muted)
                        .frame(width: 90, alignment: .leading)
                    Text(m.state).foregroundColor(stateColor(m.state))
                        .frame(width: 110, alignment: .leading)
                }
                .font(Theme.sans(12)).foregroundColor(Theme.muted)
                .padding(.vertical, 7).padding(.horizontal, 10)
                Divider().overlay(Theme.line.opacity(0.5))
            }
        }
        .background(Theme.panel)
        .cornerRadius(8)
    }

    private func recorded(_ value: String) -> Text {
        value.isEmpty ? Text("not recorded").foregroundColor(Theme.dim) : Text(value)
    }

    @ViewBuilder
    private func digestCell(_ m: Inventory.Model) -> some View {
        if m.digest.isEmpty {
            Text("none established").foregroundColor(Theme.dim)
        } else {
            VStack(alignment: .leading, spacing: 2) {
                Text(String(m.digest.prefix(12)) + "…").font(Theme.mono(12)).foregroundColor(Theme.text)
                    .help(m.digest)
                if let how = digestNote(m.digestSource) {
                    Text(how).font(Theme.sans(10)).foregroundColor(Theme.dim)
                }
            }
        }
    }

    // Where a digest came from, when it is NOT the loadout's own pin.
    private func digestNote(_ source: String) -> String? {
        switch source {
        case "engine": return "the engine's own report"
        case "boot": return "hashed when the appliance started"
        case "environment": return "set in the environment"
        default: return nil
        }
    }

    private func stateColor(_ state: String) -> Color {
        switch state {
        case "verified", "active": return Theme.teal
        case "mismatch": return Theme.red
        case "checked at ingest": return Theme.muted
        default: return Theme.amber   // not confirmed · held by engine · inactive
        }
    }

    // MARK: components

    private var componentsTable: some View {
        VStack(spacing: 0) {
            HStack(spacing: 10) {
                Text("COMPONENT").frame(width: 220, alignment: .leading)
                Text("VERSION").frame(width: 130, alignment: .leading)
                Text("HOW THE APPLIANCE KNOWS").frame(maxWidth: .infinity, alignment: .leading)
            }
            .font(Theme.sans(10, weight: .semibold)).foregroundColor(Theme.dim)
            .padding(.vertical, 6).padding(.horizontal, 10)
            Divider().overlay(Theme.line)

            ForEach(runtimes) { t in
                HStack(spacing: 10) {
                    Text(t.name).foregroundColor(Theme.text).frame(width: 220, alignment: .leading)
                    Group {
                        if t.version.isEmpty {
                            Text("not established").foregroundColor(Theme.amber)
                        } else {
                            Text(t.version).font(Theme.mono(12)).foregroundColor(Theme.text).textSelection(.enabled)
                        }
                    }
                    .frame(width: 130, alignment: .leading)
                    Text(t.source).frame(maxWidth: .infinity, alignment: .leading)
                }
                .font(Theme.sans(12)).foregroundColor(Theme.muted)
                .padding(.vertical, 6).padding(.horizontal, 10)
                Divider().overlay(Theme.line.opacity(0.5))
            }
        }
        .background(Theme.panel)
        .cornerRadius(8)
    }

    private func libraryGroup(_ title: String, _ tools: [Inventory.Tool], columns: Int) -> some View {
        DisclosureGroup {
            LazyVGrid(columns: Array(repeating: GridItem(.flexible(), alignment: .leading), count: columns),
                      alignment: .leading, spacing: 4) {
                ForEach(tools) { t in
                    HStack(spacing: 6) {
                        Text(t.name).foregroundColor(Theme.muted).lineLimit(1).truncationMode(.middle)
                        Text(t.version).foregroundColor(Theme.text).lineLimit(1)
                    }
                    .font(Theme.mono(11))
                }
            }
            .padding(.top, 6)
        } label: {
            Text("\(title) · \(tools.count)").font(Theme.sans(12)).foregroundColor(Theme.muted)
        }
        .padding(.vertical, 8).padding(.horizontal, 10)
        .background(Theme.panel)
        .cornerRadius(8)
    }
}
