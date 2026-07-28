import Foundation

// The app↔appliance wire (docs/07). Discovery via .run/address, auth via the per-run bearer
// token in .run/token (docs/07 §2). Both are owner-readable-only files the daemon writes; the
// app reads them, never hardcodes a port or a secret.
//
// This is the CLIENT half of the wire whose SERVER half is Go-gated (gates/L5). The v1 defect
// this structure exists to prevent: "the Ask client drifted onto a retired auth protocol and
// shipped a surface that 403'd." Here the client derives its endpoint and its auth from what
// the running daemon actually wrote — it cannot drift onto a shape the server isn't serving.

enum WireError: Error, CustomStringConvertible {
    case notRunning(String)
    case http(Int, String)
    case badResponse(String)

    var description: String {
        switch self {
        case .notRunning(let s): return s
        case .http(let code, let body): return "appliance returned HTTP \(code): \(body)"
        case .badResponse(let s): return "could not read the appliance's reply: \(s)"
        }
    }
}

struct RunHandle {
    let base: URL
    let token: String

    // Finds the running appliance's .run/ dir. SC_RUN_DIR pins it explicitly; otherwise we walk UP
    // from the working directory looking for a `.run/address`, so the app finds the daemon whether it
    // was launched from the repo root or from app/ — no fragile relative path to thread through
    // `swift run`. The daemon writes .run/ at the repo root; the app just climbs to it.
    static func discover() throws -> RunHandle {
        let dir = try locateRunDir()
        let addressPath = "\(dir)/address"
        let tokenPath = "\(dir)/token"

        guard let addr = try? String(contentsOfFile: addressPath, encoding: .utf8) else {
            throw WireError.notRunning(
                "The appliance isn't running (no \(addressPath)).\n" +
                "Start it:  SC_LOADOUT=provisioning/loadout.json just run")
        }
        guard let url = URL(string: addr.trimmingCharacters(in: .whitespacesAndNewlines)) else {
            throw WireError.badResponse("\(addressPath) is not a URL: \(addr)")
        }
        guard let tok = try? String(contentsOfFile: tokenPath, encoding: .utf8) else {
            throw WireError.notRunning(
                "No auth token at \(tokenPath) — re-run the appliance (docs/07 §2).")
        }
        return RunHandle(base: url, token: tok.trimmingCharacters(in: .whitespacesAndNewlines))
    }

    // Resolves the .run directory. If SC_RUN_DIR is set, it wins (absolute or relative). Otherwise
    // climb from the current directory to the filesystem root, returning the first ancestor that holds
    // a `.run/address`. Returns "./.run" as the last resort so the error message names a real path.
    private static func locateRunDir() throws -> String {
        let env = ProcessInfo.processInfo.environment["SC_RUN_DIR"]
        if let d = env, !d.isEmpty { return d }

        let fm = FileManager.default
        var dir = URL(fileURLWithPath: fm.currentDirectoryPath)
        while true {
            let candidate = dir.appendingPathComponent(".run/address")
            if fm.fileExists(atPath: candidate.path) {
                return dir.appendingPathComponent(".run").path
            }
            let parent = dir.deletingLastPathComponent()
            if parent.path == dir.path { break } // reached the root
            dir = parent
        }
        return ".run"
    }

    func request(_ path: String, method: String = "GET", jsonBody: [String: Any]? = nil) throws -> URLRequest {
        var req = URLRequest(url: base.appendingPathComponent(path))
        req.httpMethod = method
        req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        if let body = jsonBody {
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.httpBody = try JSONSerialization.data(withJSONObject: body)
        }
        return req
    }
}
