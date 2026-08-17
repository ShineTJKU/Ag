# 08 — DUPLICATION RISK MATRIX
Survey: PROTOCOL-LAYER-SURVEY-20260815 | HEAD 5e55621f (feature/rm2-01b-keri-go) | 2026-08-15
Scope: §16 internal protocol duplication — apps/cloud-api-go/internal/protocol vs apps/cloud-workers-go/internal/protocol
Method: read both copies at HEAD; byte-diff line-by-line; cross-check contract docs
(aegisdrive_protocol_contract_v1.md, evidence_integrity_contract.md, interaction_protocol_v1.md,
gateway_signed_request_contract.md, ota_install_response_contract.md, gateway_profile_fingerprint.md,
runtime_status_contract.md) and packages/canonical.

## 0. Verdict in one paragraph
apps/cloud-api-go/internal/protocol and apps/cloud-workers-go/internal/protocol are TWO verbatim copies
of the same package. canonical_json.go / evidence_hash.go / signature.go / fingerprint.go / merkle.go
(code) / merkle_test.go are BYTE-IDENTICAL; merkle.go differs only in one doc-comment line that
self-references the sibling app. states.go diverges by ROLE (workers adds the legacy OTA-phase alias
mapper MapOTAPhaseLegacyAlias, needed to ingest C++/Qt legacy names; api does not), and errors.go
diverges by DRIFT (api declares 10 extra "P2-1" error codes that are referenced NOWHERE in either app —
the comment claiming they are "referenced by handlers, workers, and the Gateway" is false). verify.go
exists only in workers and is a verbatim re-implementation of
apps/cloud-api-go/internal/infrastructure/crypto/gateway_signature.go (incl. P0-6 low-S hardening),
justified by import-cycle avoidance. The root cause of all of this is that the CONTRACT ITSELF
(aegisdrive_protocol_contract_v1.md lines 10-11) designates BOTH directories as "the Go shared
library" — the duplication is contract-sanctioned, which means no single source of truth exists and
the two copies will keep drifting (they already have in states.go/errors.go/protocol_test.go).

## 1. Existing "shared" libraries — what packages/canonical actually is
- packages/canonical implements AEGIS-DETERMINISTIC-CBOR-V1 (deterministic CBOR, envelope, schema
  registry, error-code registry) — a DIFFERENT canonical profile than RFC 8785 JCS JSON.
- It does NOT carry: JCS canonical JSON, fingerprint, ECDSA signing, event_hash, or Merkle logic.
- Conclusion: for the six primitives below, packages/canonical is NOT a drop-in replacement
  (SHOULD-REFERENCE-CANONICAL = NO for crypto/hash primitives). The real fix is ONE shared Go module
  (e.g. packages/protocol or a git submodule) that both apps import, plus contract text that names a
  single location.
- packages/canonical/errorcodes.go IS a competing third error vocabulary: it defines 12 codes
  (LEGITIMACY_REVOKED etc.) "mirroring registry/error-codes.csv" — that CSV does not exist in the repo
  (glob verified). protocol_contract_v1.md §12 defines 17 codes; api-go errors.go defines 27 (17+10);
  packages/canonical/errorcodes.go defines 12. THREE definitions of "canonical error codes" →
  CONTRACT_CONFLICT (see 09 matrix, cross-cutting row).

## 2. File-by-file matrix
| FILE | A impl (cloud-api-go) | B impl (cloud-workers-go) | DIFF (verified at HEAD) | CLASS | SHOULD-REFERENCE-CANONICAL? |
|---|---|---|---|---|---|
| canonical_json.go | CanonicalJSON RFC8785-JCS-subset; writeCanonical; json.Number path; sort.Strings | same content | BYTE-IDENTICAL (139 lines, 4322 B) | IDENTICAL | NO — packages/canonical is CBOR profile, not JCS JSON. Fix = shared module. |
| evidence_hash.go | PayloadHash / EventHash pipe-join / FirstEventPrevHash | same content | BYTE-IDENTICAL (63 lines, 1821 B) | IDENTICAL | NO — same reason. |
| merkle.go | BuildMerkleTree RFC6962 0x00/0x01 domain-sep; seq-sorted; duplicate-last; empty=error; strict hex | same code | ONE line differs: doc comment line 26 self-references the sibling app path (4 bytes). Code identical (235 lines, 7107 vs 7103 B). | IMPLEMENTATION_EQUIVALENT | NO — packages/canonical has no merkle. evidencev29/merkle.go is a DIFFERENT algorithm (string-domain length-prefixed) for the V2.9 settlement plane — separate semantic, do not merge. |
| signature.go | RequestSigningBase / PoPSigningBase / BodyHash / SHA256Hex | same content | BYTE-IDENTICAL (92 lines, 2915 B) | IDENTICAL | NO. |
| fingerprint.go | FingerprintSPKIDER / AegisECDHP256SEC1 / Pair.Equal | same content | BYTE-IDENTICAL (142 lines, 5101 B) | IDENTICAL | NO. |
| states.go | Evidence/OTA/V2X/DK/Command constants + MapV2XGatewayReasonCode (17 V2X codes) | same constants PLUS legacy OTA aliases (OTAPhaseLegacyManifestFetch…) + MapOTAPhaseLegacyAlias | WORKERS SUPERSET (169 vs 120 lines; +49 lines block). api lacks the alias mapper; C++ gateway also has it (protocol_contract.cpp:450) → api is the odd one out if it ever ingests legacy phases. | INTENTIONAL_ROLE_DIFFERENCE (workers must normalize C++/Qt legacy phase names; api currently has no legacy-ingesting path) — but drift-prone: 3 copies of the alias table (C++, workers Go) + missing api copy. | NO for states constants. NOTE: ota_install_response_contract.md defines a THIRD OTA vocabulary (install_status: MANIFEST_FETCHED/CHUNKS_DOWNLOADED/KEY_GRANT_RECEIVED/INSTALLING/INSTALL_SUCCESS…) that conflicts with protocol v1 §7.2 phases (MANIFEST_FETCHED/CHUNK_DOWNLOADING/KEY_GRANTED/INSTALLED…) → CONTRACT_CONFLICT, protocol CR required to unify. |
| errors.go | 17 contract §12 codes + 10 "P2-1" codes (IDENTITY_MISMATCH, VEHICLE_ID_MISMATCH, GATEWAY_ID_MISMATCH, CLIENT_SELF_REPORTED_AUTHORIZATION, OTA_GRANT_NOT_FOUND/EXPIRED/REVOKED, BINDING_REVOKED, RATE_LIMITED, COMMAND_PLANNED) | 17 codes only | API SUPERSET (50 vs 36 lines). The 10 extra codes have ZERO call sites in either app (grep-verified); the doc comment claims handlers/workers/Gateway reference them — FALSE. Workers copy lacks them, so if a worker ever needs OTA_GRANT_NOT_FOUND it cannot get it from its protocol package. | SEMANTIC_DRIFT — same "authoritative" vocabulary defined differently in the two copies; plus packages/canonical/errorcodes.go is a third, unrelated vocabulary. | YES conceptually — error-code registry should be ONE shared source (packages/canonical errorcodes.go is the natural home, but it references a non-existent CSV and a different code set → must be reconciled first). |
| verify.go | ABSENT (parsing/verification lives in internal/infrastructure/crypto/gateway_signature.go) | ParseGatewayPublicKey / parseSEC1P256 / VerifyGatewaySignature (P0-6 low-S) / SignGatewaySignature | Workers-only. Function-for-function duplicate of api crypto/gateway_signature.go (same errors, same low-S bounds, same DER strictness). Comment: "mirrors … so cloud-workers-go can verify evidence signatures without importing cloud-api-go (which would create an import cycle)". | INTENTIONAL_ROLE_DIFFERENCE (self-containment to avoid import cycle) — but it is a 3rd copy of gateway-signature verification logic (api protocol signing base + api infra/crypto verify + workers protocol verify). Any P0-6/curve-parameter fix must be applied to 2-3 files in lockstep. | NO — crypto logic has no packages/canonical equivalent. Fix = extract to a shared packages/signature module; breaking the import cycle is the correct engineering move. |
| merkle_test.go | same | same | BYTE-IDENTICAL (375 lines) | IDENTICAL | — |
| protocol_test.go | has TestFingerprintSharedFixture_GoCppParity (cross-language pinned fixture) | lacks it; adds TestMapOTAPhaseLegacyAlias | API SUPERSET on parity coverage; workers SUPERSET on legacy-alias coverage. Both test the same 17 error codes / 13 V2X / 13 OTA / 8 DK / 7 command constants. | SEMANTIC_DRIFT (test surface differs) | — |

## 3. Cross-cutting duplication facts
- Evidence merkle: production evidence_batches.merkle_root is computed via protocol.BuildMerkleTree in
  BOTH evidence worker (cloud-workers-go/internal/evidence/worker.go) and api handlers
  (evidence_extra.go) — consistent because the two protocol copies are identical today.
- OTA chunk merkle: apps/cloud-api-go/internal/infrastructure/crypto/hash.go MerkleRoot (sorted-at-each-level,
  hex-string concat, NO domain separation) is a THIRD merkle algorithm used for OTA release chunk roots
  (otasvc:169). No doc contract defines the OTA chunk-root formula (grep of docs/protocols: 0 hits) →
  CONTRACT_MISSING for OTA chunk merkle semantics; do not conflate with evidence merkle.
- packages/evidencev29/merkle.go (string-domain, length-prefixed h256, empty→domain commitment) is the
  V2.9.1 settlement-plane algorithm — distinct semantic (settlement/deposition), correctly NOT shared
  with the v1 evidence path. Boundary is intentional; keep separate.
- No go.work file exists; apps are separate Go modules with replace-directives only for packages/*.
  A shared packages/protocol module is feasible today (both apps already use replace for packages/*).

## 4. Recommendation summary (audit view, NOT executed)
1. Contract CR: aegisdrive_protocol_contract_v1.md lines 10-11 must name ONE Go location for the shared
   library (packages/protocol), not two.
2. Code refactor: extract protocol primitives into packages/protocol (or a shared module), have both
   apps import it; delete the two internal/protocol copies; move workers verify.go into shared
   packages/signature.
3. Reconcile the THREE error-code vocabularies (protocol §12 / api errors.go / canonical errorcodes.go)
   into one registry; delete the 10 dead P2-1 codes or give them owners.
4. Unify the TWO OTA phase vocabularies (protocol §7.2 vs ota_install_response_contract.md
   install_status) — CONTRACT_CONFLICT, requires protocol CR before code.
