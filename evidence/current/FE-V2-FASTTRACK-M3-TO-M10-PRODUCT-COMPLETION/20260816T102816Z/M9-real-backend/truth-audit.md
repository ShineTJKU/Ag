# M9 truth audit

- `HTTP 200` was not promoted to business success; endpoint payloads were parsed through typed adapters.
- `401` protected reads remained unavailable; no fixture fallback, green KPI, or fake rows were created.
- CPDL vehicle records are sourced from `/console/*`, not `/api/console/*`.
- `REGISTERED`, `BOUND`, `AVAILABLE`, and `AUTHORIZED` remain separate vehicle states.
- No vehicle GPS, country aggregate, or region aggregate was converted into a marker.
- Chain peer count was not converted into peer identities or a topology graph.
- Latest block was not converted into throughput history.
- `tx_hash` alone was not converted into `ANCHORED`.
- No operation mutation, security response, evidence proof export, or settlement action was enabled.
- The API client now binds browser `fetch` correctly and forwards the accepted bearer token only when an existing shared console session is present; it does not mint or infer credentials.
