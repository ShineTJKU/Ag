# M9 browser QA — fixture OFF

## Real route observations

- `/overview`: particle earth rendered with 3,284 land particles and 177 country boundaries. Backend-bound business metrics remained `UNKNOWN`/`LOADING`; no fake fleet, security, or evidence values appeared.
- `/vehicles`: CPDL request remained protected and the page showed `UNAVAILABLE`, zero rows, `LOCATION = NOT_AVAILABLE`, `No vehicle markers rendered`, and `No pseudo-coordinates`.
- `/vehicles/veh-m2-bound`: canonical Vehicle360 route rendered the ID and unknown truth states while the protected detail binding was unavailable; no success score or fake vehicle record appeared.
- `/tasks`: CPDL activity binding showed `UNAVAILABLE`, zero visible operations, bounded-page coverage, and no fabricated board rows.
- `/tasks/op-ota-0007`: Operation360 deep link rendered an unavailable state for the protected `/api/v2` detail request.
- `/monitoring`: current runtime binding showed `UNAVAILABLE`; no historical chart or fabricated service health appeared.
- `/security`: security stream showed `UNAVAILABLE`; incident ledger remained `NOT_AVAILABLE`.
- `/evidence`: evidence chain showed `UNAVAILABLE`; no proof panel, anchor, or fake record was rendered.
- `/chain`: real backend page rendered chain ID `20261209`, network ID `20261209`, QBFT, latest block observation, 4 validators, peer count 4, and 10 contract rows. Peer identities and topology geometry remained unavailable.

## Fixture isolation

No primary M9 route used `?fixture=1`. The development fixture branch was not
activated by any API error. Cross-page route context and production fixture
stripping remain covered by M8 evidence and tests.

## External test noise

Statsig telemetry timeout messages came from the browser host and were not
local application errors. Local app logs were otherwise clean during the
successful chain run.
