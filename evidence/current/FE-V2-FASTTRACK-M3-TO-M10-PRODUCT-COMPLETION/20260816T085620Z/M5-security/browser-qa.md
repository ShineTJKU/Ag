# M5 Browser QA

- `/security` without fixture rendered `UNAVAILABLE`; no fixture event appeared.
- `/security?fixture=1` rendered the event queue, selected event facts, high / medium counts, failed result count, and `Incident ledger = NOT_AVAILABLE`.
- Searching `unauthorized_command` reduced the queue to the matching event and preserved its Vehicle360 link.
- Response actions remained disabled and labeled `READ_ONLY` / `NO MUTATIONS`.
- The page explicitly rendered `NO THREAT MAP` because the accepted contract exposes no coordinates or risk score.
- Screenshot: `security-fixture-desktop.png`.
- DOM snapshots: `security-fixture-dom.txt`, `security-degraded-dom.txt`.
- Browser application logs contained no application error or warning entries; an unrelated host telemetry timeout was not present in the local app tab logs.
