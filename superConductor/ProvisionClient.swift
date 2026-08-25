import Foundation

// The provision half of the app↔appliance wire (docs/07 §3, docs/02 L5.5). Same shape as
// AskClient.swift: discovery and auth come from RunHandle, so this cannot drift onto an endpoint
// or a credential the daemon isn't serving.
//
// Two calls, because the operator flow is two acts (docs/01 §4: "provision while briefly online,
// then run dark"):
//
//   ingest — hands the daemon a corpus DIRECTORY. The daemon shells out to the separate ingestion
//            program and writes a STAGING corpus; it does not hot-swap anything the client can see
//            beyond the served store's own reopen. The reply names the staging path it wrote.
//   dark   — acknowledges the end of provisioning. It is an ACKNOWLEDGEMENT, not an action: the box
//            takes no network action of its own, and the client must not dress it up as one.
//
// Both refuse in plain text (`http.Error`), not JSON, so the body is surfaced verbatim through
// WireError.http rather than parsed. An operator reading "corpus_dir does not exist or is not a
// directory" is better served than one reading a decode failure.

struct IngestResult: Decodable {
    let ingested: Bool
    let staging: String
}

// IngestProgress mirrors GET /v1/provision/progress (24INGEST-P6): the CURRENT ingest's per-document
// state, polled separately from the blocking POST /v1/provision/ingest call itself. It is deliberately
// NOT part of that call's own response — a corpus with PDFs can take Docling tens of minutes per document,
// and /v1/provision/ingest's one-call/one-terminal-status-code contract is frozen (gates/provision
// G-PROV-a), so progress is a second, read-only, poll-only surface that never decides success or failure.
// `phase`/`file`/`index`/`total` are absent before the first document starts, so all four are optional.
struct IngestProgress: Decodable {
    let active: Bool
    let phase: String?
    let index: Int?
    let total: Int?
    let file: String?
}

struct ProvisionAPI {
    // POST /v1/provision/ingest {"corpus_dir": path} -> {"ingested":true,"staging":"<path>"}
    static func ingest(corpusDir: String, on run: RunHandle) async throws -> IngestResult {
        let req = try run.request("/v1/provision/ingest", method: "POST",
                                  jsonBody: ["corpus_dir": corpusDir])
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 200 {
            throw WireError.http(http.statusCode, String(data: data, encoding: .utf8) ?? "")
        }
        return try JSONDecoder().decode(IngestResult.self, from: data)
    }

    // GET /v1/provision/progress -> {"active":bool,"phase"?,"index"?,"total"?,"file"?}. Never throws on a
    // transient poll failure worth surfacing as an ingest error — the caller treats a decode/transport
    // failure as "no progress to show yet", not as the ingest having failed (the ingest's own POST result
    // is still the only source of truth for that).
    static func progress(on run: RunHandle) async -> IngestProgress? {
        guard let req = try? run.request("/v1/provision/progress") else { return nil }
        guard let (data, resp) = try? await URLSession.shared.data(for: req) else { return nil }
        guard let http = resp as? HTTPURLResponse, http.statusCode == 200 else { return nil }
        return try? JSONDecoder().decode(IngestProgress.self, from: data)
    }

    // POST /v1/provision/dark -> {"acknowledged":true}
    static func dark(on run: RunHandle) async throws {
        let req = try run.request("/v1/provision/dark", method: "POST", jsonBody: [:])
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 200 {
            throw WireError.http(http.statusCode, String(data: data, encoding: .utf8) ?? "")
        }
    }

}
