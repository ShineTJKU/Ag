# Acceptance report

| Capability | Result |
|---|---|
| Online lease requires AuthorityPermit and operation/vehicle binding | PASS |
| Offline lease use-slot and monotonic counter | PASS |
| Nonce replay, counter rollback/skip, expiry | PASS |
| Durable state across restart | PASS |
| Local + remote receipt and DISPUTED transition | PASS |
| Settlement/FROZEN next unlock | PASS / DENY |
| Infinite TTL/default lease | PASS / rejected |
| Cloud credentials in lock boundary | PASS / absent |

The lock adapter receives only the locally resolved vehicle ID. Cloud tokens,
CEKs and private-key paths are not accepted by the Digital Key package.
