import SwiftUI
import Combine   // @Published/ObservableObject: explicit under MEMBER_IMPORT_VISIBILITY (SE-0444)

// P7 — Library: a table of documents (title · category · sections · ingested · attestation), corpus
// totals, a filter, and hold-to-confirm zeroize. `category`/`ingested`/`attestation` are H-L57-1 holes —
// rendered as a visible dash, never guessed (docs/03-METHOD.md: absence is the only honest representation
// of absence).
@MainActor
final class LibraryModel: ObservableObject {
    @Published var documents: [LibraryDocument] = []
    @Published var totalPassages = 0   // ROUND 2 B: raw chunk count — "Passages" in the totals row
    @Published var filter = ""
    @Published var loading = false
    @Published var error: String?
    @Published var zeroizeMessage: String?

    // Filters by title (docID), section or chunk id — the ROUND 2 caption names all three; section
    // isn't on LibraryDocument, so the filter matches against the raw chunk rows behind each doc.
    var filtered: [LibraryDocument] {
        guard !filter.isEmpty else { return documents }
        let ids = Set(chunks.filter {
            $0.docID.localizedCaseInsensitiveContains(filter)
                || $0.id.localizedCaseInsensitiveContains(filter)
                || $0.text.localizedCaseInsensitiveContains(filter)
        }.map(\.docID))
        return documents.filter { ids.contains($0.id) }
    }

    var totalDocuments: Int { documents.count }
    // 24LIB-P1: the route this table loads from returns at most 1,000 passages per store. When the
    // mission store comes back at exactly that cap the list is a sample, and the surface must say so
    // rather than present sample counts as the corpus.
    var partialIndex: Bool { chunks.filter { $0.store == "mission" }.count >= 1000 }
    var totalSections: Int { documents.reduce(0) { $0 + $1.sectionCount } }

    private var chunks: [LibraryChunkRow] = []

    func load() {
        loading = true; error = nil
        Task {
            do {
                let run = try RunHandle.discover()
                let fetched = try await ApplianceAPI.libraryChunks(on: run)
                chunks = fetched
                totalPassages = fetched.count
                documents = groupIntoDocuments(fetched)
            } catch {
                self.error = plainError(error)
            }
            loading = false
        }
    }

    func attemptZeroize() {
        guard case .unavailable(let reason) = ZeroizeAvailability.noOperatorGrant else { return }
        zeroizeMessage = reason
    }
}

struct LibraryView: View {
    @StateObject private var m = LibraryModel()

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Text("Library").font(Theme.sans(18, weight: .semibold)).foregroundColor(Theme.text)
                Spacer()
                Text(m.loading && m.totalDocuments == 0
                     ? "loading…"
                     : "\(m.partialIndex ? "partial index · " : "")\(m.totalDocuments) documents · \(m.totalPassages) passages")
                    .font(Theme.mono(11)).foregroundColor(Theme.muted)
            }

            VStack(alignment: .leading, spacing: 4) {
                TextField("Filter by title, passage text or passage id", text: $m.filter)
                    .textFieldStyle(.plain)
                    .padding(8)
                    .background(Theme.panel)
                    .cornerRadius(6)
                    .foregroundColor(Theme.text)
                    .font(Theme.sans(13))
                Text(m.loading && m.totalDocuments == 0 ? " " : "Showing \(m.filtered.count) of \(m.totalDocuments)")
                    .font(Theme.sans(10)).foregroundColor(Theme.dim)
            }

            if let err = m.error {
                Text(err).font(Theme.sans(12)).foregroundColor(Theme.amber)
            }

            if m.partialIndex {
                Text("This build lists only the first 1,000 passages of the corpus, so the documents and "
                     + "counts shown here are incomplete. Answers still draw on the whole corpus.")
                    .font(Theme.sans(11)).foregroundColor(Theme.amber)
            }

            table

            Spacer()

            // The "Hold 3s to zeroize" control that stood here is REMOVED (operator word 2026-10-11): it
            // could never zeroize — `/v1/operator/zeroize` accepts only a signed operator grant and this
            // shell has no way to produce one (ZeroizeClient.swift) — so completing the hold only printed
            // why nothing happened. A destructive-looking control that cannot act does not belong on the
            // glass. HoldToConfirmButton stays in the tree for the change that gives zeroize a real grant.
        }
        .padding(20)
        .background(Theme.ground)
        .onAppear {
            m.load()
            if let doc = LibraryNavigation.shared.pendingDocFilter {
                m.filter = doc
                LibraryNavigation.shared.pendingDocFilter = nil
            }
        }
    }

    private var table: some View {
        VStack(spacing: 0) {
            HStack {
                Text("TITLE").frame(maxWidth: .infinity, alignment: .leading)
                if ShellFlags.showUnwired { Text("CATEGORY").frame(width: 100, alignment: .leading) }
                Text("PASSAGES").frame(width: 70, alignment: .trailing)
                if ShellFlags.showUnwired { Text("INGESTED").frame(width: 100, alignment: .leading) }
                Text("PROVENANCE").frame(width: 130, alignment: .leading)
                if ShellFlags.showUnwired { Text("ATTESTATION").frame(width: 110, alignment: .leading) }
            }
            .font(Theme.sans(10, weight: .semibold))
            .foregroundColor(Theme.dim)
            .padding(.vertical, 6).padding(.horizontal, 8)

            Divider().overlay(Theme.line)

            ScrollView {
                LazyVStack(spacing: 0) {
                    ForEach(m.filtered) { doc in
                        HStack {
                            Text(doc.title).font(Theme.mono(12)).foregroundColor(Theme.text)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .lineLimit(1)
                            if ShellFlags.showUnwired {
                                Text(doc.category ?? "—").frame(width: 100, alignment: .leading)
                            }
                            Text("\(doc.sectionCount)").font(Theme.mono(12))
                                .frame(width: 70, alignment: .trailing)
                            if ShellFlags.showUnwired {
                                Text(doc.ingestedDate ?? "—").frame(width: 100, alignment: .leading)
                            }
                            Text(doc.provenance.isEmpty ? "—" : doc.provenance)
                                .font(Theme.mono(11))
                                .frame(width: 130, alignment: .leading)
                                .lineLimit(1)
                            if ShellFlags.showUnwired {
                                Text(doc.attestation ?? "—").frame(width: 110, alignment: .leading)
                            }
                        }
                        .font(Theme.sans(12))
                        .foregroundColor(Theme.muted)
                        .padding(.vertical, 6).padding(.horizontal, 8)
                        Divider().overlay(Theme.line.opacity(0.5))
                    }
                    if m.filtered.isEmpty && !m.loading {
                        Text("No documents.")
                            .font(Theme.sans(12)).foregroundColor(Theme.dim)
                            .padding(.vertical, 20)
                    }
                }
            }
        }
        .background(Theme.panel)
        .cornerRadius(8)
    }
}
