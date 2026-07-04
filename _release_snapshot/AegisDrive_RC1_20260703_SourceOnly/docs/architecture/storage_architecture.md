# Storage Architecture

Current phase stores runtime state in local JSON and JSONL files under `runtime/`.

- Evidence events: `runtime/evidence/events.jsonl`
- Pending anchor queue: `runtime/evidence/pending_queue.jsonl`
- Evidence batches: `runtime/evidence/batches.jsonl`
- Recovery state: `runtime/evidence/recovery_state.json`

PostgreSQL remains future work and is not claimed as implemented.
