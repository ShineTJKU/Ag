# RM2 authority compatibility boundary

`AuthoritySnapshotRecord` and `AuthorizationDecisionRecord` mirror the public
shape of RM2-04P `authority_snapshots` and `authorization_decisions`. They do
not import `apps/cloud-api-go/internal`; the Cloud implementation remains the
authority and the Gateway only consumes a signed permit.

The only supported conversion is `NewPermitFromRM2`:

- `operation_id`, `decision_id`, `authority_snapshot_id`, and
  `authority_snapshot_digest` remain linked;
- the snapshot component digests (`control_digest`, `trust_digest`, and
  `risk_digest`) become the permit's stable references;
- the typed decision and restrictions are copied only for `ALLOW` or
  `ALLOW_RESTRICTED`;
- operation, action, outcome, policy, reason-root, and snapshot-digest
  mismatches fail closed before signing.

The permit is signed over the canonical CBOR map defined in
`AuthorityPermit.canonicalBytes`; the signature is never computed over a
runtime JSON representation. This keeps Cloud persistence, Gateway
verification, and later OTA/DK/V2X adapters on one protocol vocabulary.
