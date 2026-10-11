import SwiftUI
import Combine   // @Published/ObservableObject: explicit under MEMBER_IMPORT_VISIBILITY (SE-0444)

// P7 — Library: a table of the documents on board, corpus totals, a filter, and (R3-4) a reader that shows
// one document's passages in store order. `category`/`ingested`/`attestation` are H-L57-1 holes — behind
// ShellFlags.showUnwired, never guessed (docs/03-METHOD.md: absence is the only honest representation of
// absence).
//
// TWO DATA PATHS, ONE HONEST LABEL (24LIB-P1, docs/07 §3 rev 2). The complete document list and a
// document's passages come from the two SCOPED reads (`?view=documents`, `?doc_id=`). A server that
// predates them ignores the parameters and answers with the bare route's sample — at most 1,000 passages
// per store in id order, about 2% of a provisioned corpus. The shell detects that (ApplianceClient.swift)
// and falls back to the sample, and whenever it is showing the sample it SAYS so: "partial index" in the
// header, and a notice in the reader. It never presents sample counts as the corpus.
@MainActor
final class LibraryModel: ObservableObject {
    @Published var documents: [LibraryDocument] = []
    @Published var totalPassages = 0   // ROUND 2 B: raw chunk count — "Passages" in the totals row
    @Published var filter = ""
    @Published var loading = false
    @Published var error: String?
    // true when the list came from the documents view: every document on board, with true counts.
    @Published var complete = false

    private var sample: [LibraryChunkRow] = []   // fallback path only

    // Complete list: filter by title. Sample fallback: by title, passage text or passage id, as before —
    // the sample's rows are in hand, so there is something to search.
    var filtered: [LibraryDocument] {
        guard !filter.isEmpty else { return documents }
        if complete {
            return documents.filter { $0.title.localizedCaseInsensitiveContains(filter) }
        }
        let ids = Set(sample.filter {
            $0.docID.localizedCaseInsensitiveContains(filter)
                || $0.id.localizedCaseInsensitiveContains(filter)
                || $0.text.localizedCaseInsensitiveContains(filter)
        }.map(\.docID))
        return documents.filter { ids.contains($0.docID) }
    }

    var totalDocuments: Int { documents.count }
    // 24LIB-P1: the bare route returns at most 1,000 passages per store. When the mission store comes back
    // at that cap the list is a sample, and the surface must say so rather than present it as the corpus.
    var partialIndex: Bool { !complete && sample.filter { $0.store == "mission" }.count >= 1000 }

    func load() {
        loading = true; error = nil
        Task {
            do {
                let run = try RunHandle.discover()
                if let served = try await ApplianceAPI.libraryDocuments(on: run) {
                    // The operator's own corpus first, the appliance's documentation after it; the server's
                    // order is kept within each.
                    let rows = served.filter { $0.store != "appliance" } + served.filter { $0.store == "appliance" }
                    documents = rows.map {
                        LibraryDocument(docID: $0.docID, title: $0.docID, store: $0.store,
                                        sectionCount: $0.chunks, provenance: "")
                    }
                    totalPassages = rows.reduce(0) { $0 + $1.chunks }
                    sample = []
                    complete = true
                } else {
                    let fetched = try await ApplianceAPI.libraryChunks(on: run)
                    sample = fetched
                    totalPassages = fetched.count
                    documents = groupIntoDocuments(fetched)
                    complete = false
                }
            } catch {
                self.error = plainError(error)
            }
            loading = false
        }
    }
}

// What the reader is asked to open: a document, and optionally the passage a citation pointed at.
struct ReaderTarget: Equatable {
    let docID: String
    let focusChunk: String?
}

struct LibraryView: View {
    @StateObject private var m = LibraryModel()
    @State private var reading: ReaderTarget?

    var body: some View {
        Group {
            if let target = reading {
                DocumentReaderView(target: target) { reading = nil }
                    .id(target.docID + "#" + (target.focusChunk ?? ""))
            } else {
                list
            }
        }
        .padding(20)
        .background(Theme.ground)
        .onAppear {
            m.load()
            if let doc = LibraryNavigation.shared.pendingDoc {
                reading = ReaderTarget(docID: doc, focusChunk: LibraryNavigation.shared.pendingChunk)
                LibraryNavigation.shared.pendingDoc = nil
                LibraryNavigation.shared.pendingChunk = nil
            }
        }
    }

    private var firstLoad: Bool { m.loading && m.totalDocuments == 0 }

    private var list: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Text("Library").font(Theme.sans(18, weight: .semibold)).foregroundColor(Theme.text)
                Spacer()
                Text(firstLoad
                     ? "loading…"
                     : "\(m.partialIndex ? "partial index · " : "")\(m.totalDocuments) documents · \(m.totalPassages) passages")
                    .font(Theme.mono(11)).foregroundColor(Theme.muted)
            }

            VStack(alignment: .leading, spacing: 4) {
                TextField(m.complete ? "Filter by title" : "Filter by title, passage text or passage id",
                          text: $m.filter)
                    .textFieldStyle(.plain)
                    .padding(8)
                    .background(Theme.panel)
                    .cornerRadius(6)
                    .foregroundColor(Theme.text)
                    .font(Theme.sans(13))
                Text(firstLoad ? " " : "Showing \(m.filtered.count) of \(m.totalDocuments) · select a document to read it")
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
    }

    private var table: some View {
        VStack(spacing: 0) {
            HStack {
                Text("TITLE").frame(maxWidth: .infinity, alignment: .leading)
                if ShellFlags.showUnwired { Text("CATEGORY").frame(width: 100, alignment: .leading) }
                Text("PASSAGES").frame(width: 70, alignment: .trailing)
                if ShellFlags.showUnwired { Text("INGESTED").frame(width: 100, alignment: .leading) }
                Text("STORE").frame(width: 90, alignment: .leading)
                if ShellFlags.showUnwired { Text("ATTESTATION").frame(width: 110, alignment: .leading) }
            }
            .font(Theme.sans(10, weight: .semibold))
            .foregroundColor(Theme.dim)
            .padding(.vertical, 6).padding(.horizontal, 8)

            Divider().overlay(Theme.line)

            ScrollView {
                LazyVStack(spacing: 0) {
                    ForEach(m.filtered) { doc in
                        Button(action: { reading = ReaderTarget(docID: doc.docID, focusChunk: nil) }) {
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
                                Text(doc.store.isEmpty ? "—" : doc.store)
                                    .font(Theme.mono(11))
                                    .frame(width: 90, alignment: .leading)
                                    .lineLimit(1)
                                if ShellFlags.showUnwired {
                                    Text(doc.attestation ?? "—").frame(width: 110, alignment: .leading)
                                }
                            }
                            .font(Theme.sans(12))
                            .foregroundColor(Theme.muted)
                            .padding(.vertical, 6).padding(.horizontal, 8)
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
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

// R3-4 — the document reader: one document's passages, in the order the store holds them, loaded a page at
// a time. Opened from a Library row, or from a citation / footnote / worth-a-look row, in which case it
// scrolls to and marks the passage that was cited (L3.8 X4: "a footnote opens its source").
@MainActor
final class DocumentReaderModel: ObservableObject {
    let target: ReaderTarget
    @Published var rows: [LibraryChunkRow] = []
    @Published var loading = false
    @Published var finished = false
    // true when the server could not give this document's passages in order, so what is shown is whatever
    // of the document happens to be in the bare route's sample.
    @Published var partial = false
    @Published var error: String?
    @Published var focusLoaded = false

    private var task: Task<Void, Never>?
    private static let maxPages = 200   // a bound, not a limit anyone should meet: 200,000 passages

    init(target: ReaderTarget) { self.target = target }

    func load() {
        guard task == nil else { return }
        loading = true
        task = Task {
            do {
                let run = try RunHandle.discover()
                var after: String?
                for _ in 0..<Self.maxPages {
                    if Task.isCancelled { return }
                    let page = try await ApplianceAPI.libraryPassages(doc: target.docID, after: after, on: run)
                    if page.contains(where: { $0.docID != target.docID }) {
                        // An older server ignored `doc_id` and sent the sample. Keep what belongs to this
                        // document and say plainly that it may not be all of it, or in order.
                        rows = page.filter { $0.docID == target.docID }
                        partial = true
                        break
                    }
                    if page.isEmpty { break }
                    rows += page
                    noteFocus()
                    guard let last = page.last, let loc = last.locStart else {
                        partial = true   // no position on the wire: cannot ask for the next page honestly
                        break
                    }
                    let cursor = "\(loc),\(last.id)"
                    if cursor == after { break }   // a server that ignores `after` must not loop us
                    after = cursor
                }
                noteFocus()
            } catch {
                self.error = plainError(error)
            }
            loading = false
            finished = true
        }
    }

    func cancel() { task?.cancel() }

    private func noteFocus() {
        guard !focusLoaded, let f = target.focusChunk else { return }
        if rows.contains(where: { $0.id == f }) { focusLoaded = true }
    }
}

struct DocumentReaderView: View {
    let onClose: () -> Void
    @StateObject private var m: DocumentReaderModel
    @ObservedObject private var index = LibraryIndex.shared

    init(target: ReaderTarget, onClose: @escaping () -> Void) {
        self.onClose = onClose
        _m = StateObject(wrappedValue: DocumentReaderModel(target: target))
    }

    private var focus: String? { m.target.focusChunk }
    // The cited passage as the appliance itself sent it during the ask, for when the reader cannot reach
    // that passage in the document (older server, or the passage sits outside the sample).
    private var rememberedFocus: LibraryChunkRow? {
        guard let f = focus, m.finished, !m.focusLoaded else { return nil }
        return index.chunk(f)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 10) {
                Button(action: onClose) {
                    Text("‹ Library").font(Theme.sans(12, weight: .medium)).foregroundColor(Theme.teal)
                }
                .buttonStyle(.plain)
                Text(m.target.docID).font(Theme.mono(13, weight: .medium)).foregroundColor(Theme.text)
                    .lineLimit(1).truncationMode(.middle)
                Spacer()
                Text(countLabel).font(Theme.mono(11)).foregroundColor(Theme.muted)
            }

            if let err = m.error {
                Text(err).font(Theme.sans(12)).foregroundColor(Theme.amber)
            }
            if m.partial {
                Text("This build cannot list a whole document in order. The passages below are the ones it "
                     + "could reach; the document may hold more.")
                    .font(Theme.sans(11)).foregroundColor(Theme.amber)
            }
            if let r = rememberedFocus {
                VStack(alignment: .leading, spacing: 4) {
                    Text("THE PASSAGE THAT WAS CITED").font(Theme.sans(10, weight: .semibold)).foregroundColor(Theme.teal)
                    Text(r.text).font(Theme.sans(13)).foregroundColor(Theme.text).textSelection(.enabled)
                        .fixedSize(horizontal: false, vertical: true)
                    Text("passage \(r.id)").font(Theme.mono(10)).foregroundColor(Theme.dim)
                }
                .padding(10)
                .frame(maxWidth: .infinity, alignment: .leading)
                .background(Theme.teal.opacity(0.08))
                .cornerRadius(6)
            } else if focus != nil, m.finished, !m.focusLoaded {
                Text("The cited passage could not be located in this document on this build.")
                    .font(Theme.sans(11)).foregroundColor(Theme.amber)
            }

            ScrollViewReader { proxy in
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 0) {
                        ForEach(Array(m.rows.enumerated()), id: \.element.id) { i, row in
                            passage(row, number: i + 1)
                                .id(row.id)
                            Divider().overlay(Theme.line.opacity(0.5))
                        }
                        if m.rows.isEmpty && m.finished && m.error == nil {
                            Text("No passages to show for this document.")
                                .font(Theme.sans(12)).foregroundColor(Theme.dim).padding(.vertical, 20)
                        }
                    }
                }
                .onChange(of: m.focusLoaded) { _, loaded in
                    guard loaded, let f = focus else { return }
                    DispatchQueue.main.async { proxy.scrollTo(f, anchor: .center) }
                }
            }
            .background(Theme.panel)
            .cornerRadius(8)
        }
        .onAppear { m.load() }
        .onDisappear { m.cancel() }
    }

    private var countLabel: String {
        if m.loading && m.rows.isEmpty { return "loading…" }
        let n = m.rows.count
        let noun = "passage\(n == 1 ? "" : "s")"
        if m.loading { return "\(n) \(noun) so far…" }
        return m.partial ? "\(n) \(noun) reached" : "\(n) \(noun)"
    }

    private func passage(_ row: LibraryChunkRow, number: Int) -> some View {
        let cited = row.id == focus
        return HStack(alignment: .top, spacing: 10) {
            // A position in the document only when the passages really are the document, in order.
            Text(m.partial ? "·" : "\(number)").font(Theme.mono(10)).foregroundColor(cited ? Theme.teal : Theme.dim)
                .frame(width: 44, alignment: .trailing)
            VStack(alignment: .leading, spacing: 4) {
                if cited {
                    Text("CITED").font(Theme.mono(9, weight: .medium))
                        .padding(.horizontal, 5).padding(.vertical, 1)
                        .background(Theme.teal.opacity(0.2)).foregroundColor(Theme.teal).cornerRadius(3)
                }
                Text(row.text).font(Theme.sans(13)).foregroundColor(Theme.text).textSelection(.enabled)
                    .fixedSize(horizontal: false, vertical: true)
            }
            Spacer(minLength: 0)
        }
        .padding(.vertical, 8).padding(.horizontal, 8)
        .background(cited ? Theme.teal.opacity(0.08) : Color.clear)
    }
}
