# M7 Browser QA

## Unavailable truth path

- URL: `http://localhost:5174/chain`
- Result: `UNAVAILABLE` state rendered.
- No fixture block height, validator rows, or fabricated peer ids appeared.

## Development fixture path

- URL: `http://localhost:5174/chain?fixture=1`
- Rendered chain id `1337`, network id `1337`, `QBFT`, latest block `1178380`, 143 transactions in that latest block, 3 validator rows, peer count 3, and 2/3 contract code checks.
- Rendered `NO GEOMETRY CONTRACT` and `Peer identities NOT_AVAILABLE`; no topology graph or peer rows were synthesized.
- Rendered `Throughput —` with `no time-series read API`.
- Browser console logs for the local app: empty at error/warning levels.

## Responsive path

- Viewport: 390px wide.
- `document.documentElement.scrollWidth = 383` and `document.body.scrollWidth = 383`; no horizontal overflow.

Artifacts: `chain-fixture-desktop.png`, `chain-fixture-mobile.png`, `chain-fixture-dom.txt`, `chain-fixture-mobile-dom.txt`, `chain-unavailable-dom.txt`.
