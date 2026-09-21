import Foundation

// The COMPUTE verb's terminal envelope (docs/07 §3, `cmd/scd/compute.go` `wireComputation`). `body` is the
// sandboxed process's stdout — the answer of record; `code` is the generated method, carried for display
// only and NEVER a citation (docs/00 §2, `gates/L1.2` CONTRACT H-compute-a). P12: renders with `computed`
// provenance, visibly not a grounded answer — there is nothing to cite here, on purpose.
struct Computation: Decodable {
    let kind: String
    let computationClass: ProvenanceClass
    let producer: Producer
    let body: String
    let code: String

    enum CodingKeys: String, CodingKey {
        case kind, producer, body, code
        case computationClass = "class"
    }
}
