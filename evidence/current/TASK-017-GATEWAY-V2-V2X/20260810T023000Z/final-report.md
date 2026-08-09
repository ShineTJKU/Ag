# Acceptance report

| Gate/evidence | Result |
|---|---|
| allocation expiry/epoch and pseudonym binding | PASS |
| counter replay and independent observation deduplication | PASS |
| freshness, location and rate limits | PASS |
| one source vs multi-source weighted quorum | PASS |
| forged support_count/sender_trusted ignored | PASS |
| Settlement LOWER_TRUST changes next evaluation weight | PASS |
| persistent counters/trust transition across restart | PASS |
| caller-supplied quorum conclusion | PASS / no such input path |

Every supporter in a returned Candidate is produced from a distinct observation
that crossed the signature verifier, counter and policy gates.
