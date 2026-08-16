# M6 Browser QA

## Unavailable truth path

- URL: `http://localhost:5174/evidence`
- Result: `UNAVAILABLE` state rendered.
- No fixture evidence id, event row, batch row, or green fallback appeared.

## Development fixture path

- URL: `http://localhost:5174/evidence?fixture=1`
- Rendered 4 event rows and 2 batch rows.
- Rendered `ANCHORED` only for the row with `tx_hash=0xabc123` and `block_number=18765432`.
- Rendered `PENDING_RECEIPT` for the row with `tx_hash=0xdef456` and no block number.
- Rendered `BATCHED` and `FAILED` rows without upgrading either state.
- Rendered `PROOF NOT_AVAILABLE` because the accepted event response has no event-to-batch proof linkage.
- Search for `PENDING_RECEIPT` reduced the table to the matching row and selected its detail.

## Responsive path

- Viewport: 390px wide.
- `document.documentElement.scrollWidth = 383` and `document.body.scrollWidth = 383`; no horizontal overflow.

Artifacts: `evidence-fixture-desktop.png`, `evidence-fixture-mobile.png`, `evidence-fixture-dom.txt`, `evidence-mobile-dom.txt`.
