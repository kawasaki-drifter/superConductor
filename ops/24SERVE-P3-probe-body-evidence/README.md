# 24SERVE-P3 — live confirmation of prover 221's READ-not-RUN finding (model-server probe body)

Run 2026-10-14 20:12 BST by the operator's session hand against the host's real `ollama serve` on
`127.0.0.1:11434` (the dev instance's engine; nothing asked of the installed appliance). Prover pass 221 filed
`24SERVE-P3` by reading `cmd/scd/model_server_probe.go:58` — the generate leg POSTs a literal `{}` — and could
not confirm live because the exam sandbox denies network. Confirmed here:

```
POST /api/generate  body {}                                              → HTTP 404  {"error":"model '' not found"}
POST /api/generate  {"model":"gpt-oss:20b","prompt":"","stream":false}   → HTTP 200  in 2.33 s   (loads the model, generates nothing)
POST /api/generate  {"model":"gpt-oss:20b","prompt":"OK","stream":false,
                     "options":{"num_predict":1}}                        → HTTP 200  in 0.12 s   (one real token)
```

So on a HEALTHY server `probeModelServer` returns `"unresponsive"` (it treats any non-200 as unresponsive), and
`/v1/posture`'s `model_server` field — the whole point of 24SERVE-P1's verdict half — would read `unresponsive`
on every appliance, every time. The gate (`gates/posture` G-POST-model-server) passed because its fixture accepts
any body (CONTRACT.md:131-134 names exactly this hole and under-weighted it).

The shape that measures what the row asked for ("does generation actually complete") is the third line: a pinned
roster model, a one-token `num_predict`, `stream:false`, under the budget. The second line (empty prompt) is the
docs/05 §4 keep-alive LOAD idiom — it proves the model loads, not that it generates, and on a wedged runner it is
exactly the request that hangs. The prover's two in-repo precedents say the same.

Severity as filed (HIGH for dogfood) stands: a verdict field that is always red is worse than none — the heal
loop would classify a healthy appliance `ModelServerUnresponsive` the moment `repair.Select` consumes it.
