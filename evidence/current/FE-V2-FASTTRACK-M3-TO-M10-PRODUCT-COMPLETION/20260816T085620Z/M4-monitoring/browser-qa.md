# M4 Browser QA

- `/monitoring` without fixture rendered `UNAVAILABLE` and no fixture service rows.
- `/monitoring?fixture=1` rendered the runtime service matrix, real-shaped current latency values, fleet aggregate, topology facts, and `NO HISTORY ENDPOINT` boundary.
- Returned `PARTIAL` and `SKIPPED` probes stayed visible as those states; they were not promoted to healthy.
- Desktop screenshot: `monitoring-fixture-desktop.png`.
- DOM snapshots: `monitoring-fixture-dom.txt`, `monitoring-degraded-dom.txt`.
- Browser application logs contained no application error or warning entries. The browser host emitted an unrelated external telemetry timeout, which is not part of the local application tab logs.
