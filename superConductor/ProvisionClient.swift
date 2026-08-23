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

    // POST /v1/provision/dark -> {"acknowledged":true}
    static func dark(on run: RunHandle) async throws {
        let req = try run.request("/v1/provision/dark", method: "POST", jsonBody: [:])
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 200 {
            throw WireError.http(http.statusCode, String(data: data, encoding: .utf8) ?? "")
        }
    }

    // After POST /v1/provision/dark, scd exits and superd respawns it (~1s). Poll until
    // the new scd is answering GET /v1/status. Returns the new RunHandle on success.
    static func waitForRestart(timeout: TimeInterval = 12) async throws -> RunHandle {
        let deadline = Date().addingTimeInterval(timeout)
        while Date() < deadline {
            try await Task.sleep(nanoseconds: 600_000_000) // 0.6s
            guard let run = try? RunHandle.discover(),
                  let req = try? run.request("/v1/status", method: "GET", jsonBody: [:]),
                  let (_, resp) = try? await URLSession.shared.data(for: req),
                  (resp as? HTTPURLResponse)?.statusCode == 200
            else { continue }
            return run
        }
        throw WireError.badResponse("scd did not restart within \(Int(timeout))s — check superd is running")
    }
}
