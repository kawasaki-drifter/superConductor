import Foundation
import Combine   // @Published/ObservableObject: explicit under MEMBER_IMPORT_VISIBILITY (SE-0444)

// P6 — "each citation shows document · section, the passage excerpt, and its chunk id." A citation
// object on the wire (Answer.swift's `Citation`) carries chunk_id/doc_id/section/store but never the
// chunk TEXT — that only exists on `/v1/library`'s rows. Rather than have every citation card issue its
// own request, this is a single shared, lazily-loaded index keyed by chunk id, loaded once per app run
// and reused by Ask's citation cards and the worth-a-look panel alike. A chunk id absent from the index
// (a stale citation, or the load not having completed yet) renders as an omitted excerpt — never a
// guessed one (docs/03-METHOD.md: absence is the only honest representation of absence).
@MainActor
final class LibraryIndex: ObservableObject {
    static let shared = LibraryIndex()

    @Published private(set) var byChunkID: [String: LibraryChunkRow] = [:]
    @Published private(set) var loaded = false
    private var loadTask: Task<Void, Never>?

    private init() {}

    func ensureLoaded() {
        guard !loaded, loadTask == nil else { return }
        loadTask = Task {
            if let run = try? RunHandle.discover(),
               let chunks = try? await ApplianceAPI.libraryChunks(on: run) {
                // Merge, never replace: `remember` below may already have filed sources from an ask
                // that was answered while this load was still in flight.
                var index = byChunkID
                for c in chunks { index[c.id] = c }
                byChunkID = index
            }
            loaded = true
            loadTask = nil
        }
    }

    func chunk(_ id: String) -> LibraryChunkRow? { byChunkID[id] }

    // 24LIB-P1: the bare `/v1/library` this index loads from is a sample (the first 1,000 chunk ids of a
    // ~43.8k-chunk corpus), so at corpus scale almost no cited chunk is in it and citation cards rendered
    // without their passage. The ask's own progress lane already carries the text of every admitted chunk
    // (`source` events), and a citation can only ever cite an admitted chunk — so file those here and the
    // excerpt is exactly the passage the appliance consulted. Real wire text, never a guess.
    func remember(_ s: ProgressSource) {
        guard byChunkID[s.chunkID] == nil, !s.text.isEmpty else { return }
        byChunkID[s.chunkID] = LibraryChunkRow(id: s.chunkID, docID: s.docID ?? "", provenance: "",
                                               text: s.text, store: s.store ?? "", parentText: nil)
    }
}
