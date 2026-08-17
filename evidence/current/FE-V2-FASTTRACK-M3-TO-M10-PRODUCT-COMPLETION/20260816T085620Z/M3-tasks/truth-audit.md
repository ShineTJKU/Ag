# M3 Truth Audit

- List source is CPDL vehicle page plus CPDL vehicle activity; coverage is labeled `PAGE BOUNDED`.
- No global operation count or global task list was fabricated because the accepted backend has detail-by-ID but no accepted list endpoint.
- Backend raw operation status is preserved. `PLANNED`, `RUNNING`, `SETTLED`, and `FAILED` are explicitly marked as `DERIVED` UI projections.
- No target coordinates, map markers, progress history, success rate, or unsupported task type was generated.
- No mutation request is issued from Tasks or Operation360; controls are read-only.
- Evidence references are rendered only when returned by operation stages or chain.
- `ANCHORED` requires both a non-empty `tx_hash` and a positive `block_number`; otherwise the UI remains `PENDING_RECEIPT`.
- Fixture module is gated by `import.meta.env.DEV && ?fixture=1`; real API failure does not enter that branch.
