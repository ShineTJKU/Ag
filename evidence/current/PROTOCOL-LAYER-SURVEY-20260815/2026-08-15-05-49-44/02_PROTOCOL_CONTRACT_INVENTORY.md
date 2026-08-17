# 02_PROTOCOL_CONTRACT_INVENTORY.md — AegisDrive Protocol-Layer Survey (§3 Protocol Contract Inventory)

Audit: AEGISDRIVE PROTOCOL-LAYER SURVEY | HEAD 5e55621f296eee7b8229007ff71e7e792e3378ea (feature/rm2-01b-keri-go)
Mode: STRICT READ-ONLY independent audit subagent | Date: 2026-08-15
Method: every file in docs/protocols/ read IN FULL (7 files, line-referenced); packages/canonical/ and DB CHECK constraints inventoried below; production conformance checked against apps/cloud-api-go, apps/cloud-workers-go, apps/vehicle-ingress-go, apps/gateway-cpp, apps/console-web (vite.config.ts), infra/docker compose files.
Companion: 01_NORMATIVE_SOURCE_INVENTORY.md (all sources incl. non-docs/protocols); 01_AREA_A_ANCHORED_SEMANTICS.md + 10_PROTOCOL_GAP_MATRIX.md (sibling subagents, this dir).

---

# PART 1 — docs/protocols/ contract-by-contract inventory (all 7 files, read in full)

## 1.1 gateway_signed_request_contract.md (AEGIS-SIGN-V1)

| Field | Value |
|---|---|
| VERSION | AEGIS-SIGN-V1 (§17 line 519) |
| DATE | no explicit date; effective date = git history (§17 line 520); last committed 2026-08-09 hygiene commit |
| STATUS | BINDING (line 4) |
| OWNER | Cloud API (verifier) + C++ Gateway (signer) (line 5) |
| SCOPE | all endpoints requiring gateway authentication (line 5) |
| NORMATIVE LANGUAGE | §2 "The Cloud MUST accept either [GatewaySignature or X-Aegis-Signature]. If both are present, they MUST agree" (54-55); "X-Aegis-Signature-Algorithm MUST be present and MUST equal ECDSA-P256-SHA256" (57); §4 fields MUST equal headers (113-123); §4.4 "The nonce MUST be unique per gateway within the validity window... MUST reject a reused nonce with GATEWAY_NONCE_REPLAY" (154-155); §6.3 "The Gateway MUST convert the raw P1363 r||s to ASN.1 DER" (204); §7 endpoints MUST be invoked with valid signature, rejected 401 (229-231); §9 gateway MUST sign POST /api/v1/governance/audit (300-302); §11 Cloud MUST write operator_audit_logs row on ANY failure (337-338); §12 ±300s window (360-368); §13 nonce store semantics (382-397); §14 placeholder count == argument count normative, P0 bug (417-454); §15 7-step middleware order |
| STATE VOCABULARY | none (signature protocol); 4 failure codes only: GATEWAY_SIGNATURE_INVALID / GATEWAY_SIGNATURE_EXPIRED / GATEWAY_NONCE_REPLAY / GATEWAY_NOT_REGISTERED (§10 lines 312-317) |
| WRITER/PRODUCER | C++ Gateway signs (BCrypt P1363→DER); Cloud verifies (ecdsa.VerifyASN1) |
| CONSUMER | Cloud API GatewaySignature middleware; any gateway-authenticated endpoint |
| FAILURE SEMANTICS | 401 + one of the 4 codes; audit row on failure regardless of registration (§11); check order 1-6 (§15: headers→registration→timestamp→nonce→signature→ACTIVE) |
| PERSISTENCE SEMANTICS | nonce store Redis SET NX EX 360 or MySQL gateway_nonces unique (gateway_id,nonce) (§13); audit rows in operator_audit_logs (11 columns, up51 cols) (§14) |
| RUNTIME DEPENDENCY | gateway registered public key (gateway_identities), Redis or MySQL nonce store, operator_audit_logs table |
| LEGACY STATUS | current; newline-delimiter form "no longer valid" (§4 line 92-97) |

**AUTHORITATIVE/CURRENT:** Partially. §4 pipe signing base is byte-exact implemented in Go (apps/cloud-api-go/internal/protocol/signature.go:35-46) and C++ (apps/gateway-cpp/src/protocol/protocol_contract.cpp:155-168); window ±300s implemented (middleware gatewaySignatureFreshness = 5min, gateway_signature.go:35); ASN.1 DER + low-S enforced (gateway_signature_lows_test.go).
**REFERENCED BY PRODUCTION:** comment only — migrations.go:1248 cites §14 (error code row).
**CONTRADICTIONS:**
- INTERNAL: §4 mandates pipe delimiter and declares newline invalid; §5 worked example (lines 176-181) still renders the base with newline and says "Where \n is the literal newline character" — direct internal contradiction (CONTRACT_CONFLICT within the document; code follows §4).
- CODE: middleware returns 18 distinct GATEWAY_SIGNATURE_* codes (gateway_signature.go:81,85,92,100,108,148,150,155,159,163,167,171,175,179,188,192,198,206,225); contract §10 says these four are "the ONLY error codes" — CONTRACT_VIOLATION (doc-vs-code error-code contract).
- CODE: middleware reads only X-Aegis-Signature (gateway_signature.go:30); the contract §2 canonical GatewaySignature header (and the "MUST accept either / MUST agree" rule) is not implemented — IMPLEMENTATION_DEFECT.
- DOC-vs-DOC: protocol_contract_v1 §5.3 requires path WITH query string + timestamp RFC3339 UTC; this contract §4.1 path WITHOUT query + §4.3 timestamp unix-seconds; code uses r.URL.Path + unix int (follows this contract).

## 1.2 gateway_profile_identity_contract.md

| Field | Value |
|---|---|
| VERSION | 1.0 (§13 line 487) |
| DATE | no explicit date; git history |
| STATUS | BINDING (line 4) |
| OWNER | Cloud API, C++ Gateway, vehicle-side key material, Console Web (line 5) |
| SCOPE | public_key format (AEGIS vs PEM), fingerprint algorithms, binding_status/trust_status/profile_sync_status enumerations, ACTIVE judgment, AUTH_* codes, fixture rules |
| NORMATIVE LANGUAGE | "the format every newly enrolled vehicle MUST use" (AEGIS, line 21); "Any other value is invalid and MUST be rejected at ingestion with a 400 response" (§2.3, 79-80); Rules P1-P5 (MUST identify algorithm 151; MUST NOT compare across formats 163-168; MUST store verbatim 176-180); "A binding MUST NOT be ACTIVE while trust_status == UNVERIFIED" (227-228); "A binding MUST NOT be ACTIVE while profile_sync_status != SYNCED" (247); §8 ACTIVE iff ALL 8 conditions (253-280); "Every endpoint listed in gateway_signed_request_contract.md ... MUST evaluate this conjunction" (284-286); §8.1 live ingress admission table normative (307-319); "SQL-UPDATEing status to ACTIVE without the receipt write-back is forbidden" (323); §10 fixture rules F1-F5 (388-416) |
| STATE VOCABULARY | binding_status: PENDING_CHAIN/PENDING_RECEIPT/ACTIVE/REVOKED/EXPIRED/FINGERPRINT_MISMATCH/CLOUD_UNVERIFIED (§5); trust_status: UNVERIFIED/VERIFIED/REVOKED (§6); profile_sync_status: SYNCED/STALE/ERROR (§7); AUTH_* codes: AUTH_REVOKED/AUTH_EXPIRED/AUTH_VEHICLE_MISMATCH/AUTH_GATEWAY_MISMATCH (§9) |
| WRITER/PRODUCER | Cloud enrollment handlers (write public_key/fingerprint); Gateway computes local fingerprint |
| CONSUMER | Cloud API authorization layer (middleware), vehicle-ingress admission, C++ gateway local active check, Console Web binding views |
| FAILURE SEMANTICS | 401 with AUTH_* code; "Every inactive binding MUST be treated as not authorized" (363); other-inactive → AUTH_REVOKED default with audit (372) |
| PERSISTENCE SEMANTICS | binding record fields (§11 list incl. identity core/status core/anchoring core); fingerprint 64-hex lowercase; revocation/expiry flags |
| RUNTIME DEPENDENCY | on-chain bind tx (PENDING_CHAIN→...→ACTIVE per runtime_status_contract), trust_status verification, profile sync |
| LEGACY STATUS | current; supersedes format confusion (line 14-16); AEGIS = production, PEM = legacy compat (§2) |

**AUTHORITATIVE/CURRENT:** Partially. Middleware implements the §8-adjacent gates (identityStat ACTIVE + bindingStatus ACTIVE + trustStatus VERIFIED + fingerprint match + revoked/expiry checks, gateway_signature.go:158-195) — but NOT the full 8-condition conjunction: cloud_verified_binding_status, profile_sync_status, and all-required-fields checks are absent. vehicle-ingress implements ACTIVE-only admission per §8.1 (registry/store.go:27-36).
**REFERENCED BY PRODUCTION:** middleware query of gateway_identities columns (gateway_signature.go:138-145); store.go:33 cites §8.1.
**CONTRADICTIONS:**
- DOC-vs-DOC: protocol_contract_v1 §3 inverts format roles (SPKI_PEM = Standard, AEGIS = legacy "until SPKI DER generation is added to the C++ side"); code comment labels AEGIS "legacy" and PEM "standard v1" (gateway_signature.go:251-252) — CONTRACT_CONFLICT on which format is production.
- DB: gateway_identities.status/binding_status DEFAULT 'ACTIVE', trust_status DEFAULT 'VERIFIED' (up50, migrations.go:1216-1223) vs §6 "UNVERIFIED is the initial state" — DDL default contradicts contract default; no CHECK constraints enforce §5/§6 vocabularies (CONTRACT_VIOLATION latent, class VEH-F08).
- DB: fingerprint column is VARCHAR(128) named fingerprint (up50) vs contract §11 public_key_fingerprint 64-hex; no fingerprint_algorithm column (fingerprint doc §2.1 confirms missing) — §4 Rule P1 (algorithm MUST be identified alongside) unimplemented (IMPLEMENTATION_DEFECT).
- BOUND status used in §8.1 admission table but not defined in §5 binding_status nor runtime contract §2 — CONTRACT_AMBIGUOUS.

## 1.3 runtime_status_contract.md

| Field | Value |
|---|---|
| VERSION | 1.0 (§12 line 611) |
| DATE | no explicit date; git history |
| STATUS | BINDING; "Supersedes: All historical status-name mixing" (line 5) |
| OWNER | Cloud API, C++ Gateway, Vue3 Console Web, Besu anchoring workers, vehicle-ingress (line 6) |
| SCOPE | runtime lifecycle statuses for evidence anchor batches + gateway bindings + vehicle enrollment; UI/API rendering rules; R1/R2 invariants |
| NORMATIVE LANGUAGE | §2 "No other value is a legal runtime status" (47); forbidden SUCCESS/DONE/OK/COMPLETED/CONFIRMED/PROCESSING/WAITING (48-57); §3.1 "MUST NOT transition directly to ACTIVE" (91); §3.2 "MUST NOT transition to ACTIVE from here" (122); §3.3 "MUST NOT transition directly to ANCHORED or ACTIVE without passing through PENDING_RECEIPT" (154); §3.4 entry requires receipt 0x1 + anchored_at (173-177); §3.5 ACTIVE entry = ANCHORED + tx_hash + block_number + all identity conditions (210-218); §3.5.1 live ingress "MUST reject signed envelopes from any gateway whose status != ACTIVE" (248); §3.5.2 seq MUST be monotonically increasing, reject with SEQ_ROLLBACK (269-272); §5 rendering table (green reserved for ANCHORED/ACTIVE only, 404-426); §6 R1 "MUST NOT be promoted to ACTIVE unless tx_hash and block_number NOT NULL... P0 bug" (436-440); R2 "MUST NOT be considered successfully anchored unless a mined receipt... status 0x1" (442-447); R3 "A status column value of SUCCESS is forbidden" (449); §10 supersession rules 1-5 (552-576); §11 every transition MUST be audited (585-599) |
| STATE VOCABULARY | PENDING_CHAIN / PENDING_RECEIPT / ANCHORING / ANCHORED / ACTIVE / FAILED / RETRYABLE_FAILED (§2); batch terminal = ANCHORED (§8), ACTIVE not for batches (496-497); vehicle-side WAITING_GATEWAY (§9.1); BOUND mentioned in admission tables (253, 315) but not enumerated |
| WRITER/PRODUCER | cloud workers (anchor worker, evidence worker), governance outbox→receipt write-back, enrollment handlers |
| CONSUMER | anchor/evidence workers, vehicle-ingress, Console Web rendering, Cloud API authorization |
| FAILURE SEMANTICS | 0x0 receipt → FAILED (deterministic, §6 R2); transient → RETRYABLE_FAILED; terminal FAILED never resurrected (§3.6); violation of R1/R2 → block + audit 'contract_violation_blocked' (§11) |
| PERSISTENCE SEMANTICS | tx_hash/block_number/receipt_status/anchored_at/worker_lease_owner/leased_at/retry fields per status; operator_audit_logs transition rows (§11) |
| RUNTIME DEPENDENCY | Besu RPC (receipt polling), MySQL persistence, workers |
| LEGACY STATUS | current; explicitly resolves historical PENDING_CHAIN/PENDING_RECEIPT/ANCHORED=ACTIVE/SUCCESS/RETRYABLE_FAILED-as-success confusions (§10) |

**AUTHORITATIVE/CURRENT:** Partially. R1/R2 enforced by anchor worker integration tests (worker_p1_5_test.go, worker_integration_test.go:354-393 — PENDING_RECEIPT with NULL block_number must NOT promote); vehicle-ingress ACTIVE gate implemented; UI/rendering not re-verified (console-web not this scope). §3.5.2 seq monotonicity: vehicle-ingress protocol implements seq (not deep-checked here).
**REFERENCED BY PRODUCTION:** store.go:32 (ingress); vehicle.go:494 comment ("Per runtime_status_contract.md: enrollment sets binding to PENDING_RECEIPT") — code does NOT actually set PENDING_RECEIPT correctly (VEH-F02 forces vehicle ACTIVE).
**CONTRADICTIONS:**
- DOC-vs-CODE/DB: §2 canonical batch vocabulary starts at PENDING_CHAIN and has NO BATCHED; evidence worker + anchor worker use BATCHED as entry batch state (anchor worker UPDATE status IN ('BATCHED','RETRYABLE_FAILED'), worker.go:217-219; evidence golden cases batch_state_machine states BATCHED/ANCHORING/PENDING_RECEIPT/ANCHORED/RETRYABLE_FAILED/FAILED) — CONTRACT_CONFLICT (two vocabularies for evidence_batches.status; DB has NO CHECK constraint on evidence_batches.status so both are storable).
- DOC-internal: "BOUND" appears in §3.5.1 admission table (line 253) and identity contract §8.1 (line 315) but is not in the §2 enumeration or identity §5 binding_status — CONTRACT_AMBIGUOUS (undefined status that the admission tables claim exists as "intermediate DB state").
- CODE: vehicle.go:494 comment claims enrollment sets PENDING_RECEIPT; actual code forces vehicles.status='ACTIVE' (VEH-F02, prior audit) — comment-vs-code drift.
- DOC-vs-DOC: protocol_contract_v1 §8.3 batch states (BATCHED entry, no PENDING_CHAIN) conflicts; §8.2 evidence event states (UPLOADED/PENDING/LOCAL_ONLY/BATCHING/BATCHED/FAILED) are a separate un-contracted vocabulary (no runtime-status contract coverage).

## 1.4 evidence_integrity_contract.md

| Field | Value |
|---|---|
| VERSION | 2nd revision (batch_root fully deleted), dated 2026-07-04 (line 3) |
| DATE | 2026-07-04 |
| STATUS | FULL (merkle-only; true merkle_root is the only integrity root, line 6) |
| OWNER | Evidence team + anchor worker + C++ gateway |
| SCOPE | RFC 6962 domain-separated Merkle tree; strict 64-hex validation; per-event leaf_hash/merkle_index/merkle_proof; anchor uses merkle_root only; verification closed loop; HTTP endpoints; cross-language parity golden vectors |
| NORMATIVE LANGUAGE | "event_hash 必须 是合法 64 字符 hex；非法输入返回 error，不允许 fallback" (§2.1, 57); strict hex 硬约束 (§2.1.1, 61-72: Go/C++ error behavior, forbidden raw-string fallback); "merkle_root 是唯一完整性证明根" (§1.3, 36); "禁止 把 concat-hash 冒充 Merkle root 上链" (§5.3, 171); §6.1 all batches: merkle_root+levels+leaf+proof non-empty, recompute, compare (181-185); §8.1 golden vectors pinned, "不得运行时重算" (269); §10 migration declaration (322-350) |
| STATE VOCABULARY | none new; anchor_status values PENDING_CHAIN/PENDING_RECEIPT/ANCHORED (§5 references runtime contract); batch status from runtime contract (but see conflict) |
| WRITER/PRODUCER | evidence worker (batch assembly: merkle_root/levels/leaf/proof), anchor worker (submitBatch uses MerkleRoot only) |
| CONSUMER | evidencesvc verify-integrity/verify-proof handlers, verify-onchain-merkle CLI, C++ gateway (proof verification) |
| FAILURE SEMANTICS | not-merkle-enabled batch → 409 MERKLE_NOT_ENABLED "reset/rebatch required" (142-147); invalid hex → error/false; empty batch → BuildMerkleTree error |
| PERSISTENCE SEMANTICS | evidence_batches.merkle_root/merkle_levels_json; evidence_events.leaf_hash/merkle_index/merkle_proof; batch_root/is_legacy_merkle columns DROPPED by up45 (lines 23-24, 330-332) |
| RUNTIME DEPENDENCY | Besu (on-chain root comparison §6.2, ChainBatchViewer injection), MySQL |
| LEGACY STATUS | merkle-only; no legacy concat-hash compatibility path (line 39); C++ BatchRoot claimed to be empty stub |

**AUTHORITATIVE/CURRENT:** Mostly. Go merkle implemented in apps/cloud-api-go/internal/protocol/merkle.go + cloud-workers-go mirror; golden vector parity tests Go+C++ exist (merkle_golden_test.go; test_protocol_contract.cpp:243 cites §8); up45 dropped batch_root columns.
**REFERENCED BY PRODUCTION:** C++ test_protocol_contract.cpp:243 (golden parity per §8); capabilities.yaml evidence-policy requirements cite it (line 47).
**CONTRADICTIONS:**
- DOC-vs-CODE: contract claims C++ BatchRoot is "保留 stub 仅作链接兼容，返回空字符串" (§1.1 line 25, §3.2 line 120, §10 line 333); actual C++ code has a FULL concat-hash implementation (protocol_contract.cpp:222-236) exercised by tests (test_protocol_contract.cpp:191,199,428,448) — DOCUMENTATION_DRIFT/CONTRACT_VIOLATION of the migration declaration (the concat-hash semantic still exists in the C++ codebase).
- Coverage gap: contract defines the merkle algorithm but not "who may write evidence_events rows" (single-writer) nor hash-base authority — sibling area B finding (CONTRACT_MISSING).

## 1.5 gateway_profile_fingerprint.md

| Field | Value |
|---|---|
| VERSION | n/a (protocol spec + gap record) |
| DATE | 2026-07-03 (line 3) |
| STATUS | PARTIAL (self-declared: DB schema lacks fingerprint_algorithm column, shape-routing in Cloud read path, line 6) |
| OWNER | Gateway/Cloud teams |
| SCOPE | fingerprint computation objects (public_key only), algorithm table, Cloud write/read paths, C++ local computation, comparison logic, enrollment flow, FULL upgrade path |
| NORMATIVE LANGUAGE | "仅公钥字符串参与 fingerprint 计算" (§1.1, 14); algorithm table incl. FORBIDDEN SHA256(PEM_body) (§1.2, 24); §2 documents current gaps (write path stores client value without recompute, 54-58; read path recomputes by shape, 60-64; C++ always AEGIS, 66-70; pure string comparison without algorithm, 72-76); "必须使用 AEGIS string 格式 enroll" (§3, 82); §5 repair principles (145-151); §6 FULL path (fingerprint_algorithm column + (algorithm,fingerprint) pair) |
| STATE VOCABULARY | none (algorithm identifiers: SHA256_AEGIS_ECDH_P256_SEC1 / SHA256_SPKI_DER) |
| WRITER/PRODUCER | enrollment scripts (client-supplied fingerprint), Cloud write path (stores as-is), C++ gateway (always AEGIS-string) |
| CONSUMER | Cloud profile read path (shape-routing recompute), C++ identity manager (string compare) |
| FAILURE SEMANTICS | PROFILE_FINGERPRINT_MISMATCH on string inequality; FINGERPRINT_ALGORITHM_MISMATCH proposed for FULL (not implemented) |
| PERSISTENCE SEMANTICS | gateway_identities.public_key_pem (holds PEM or AEGIS string, no constraint), public_key_fingerprint VARCHAR(128), key_algorithm VARCHAR(32) (NOT fingerprint algorithm) (§2.1) |
| RUNTIME DEPENDENCY | none external |
| LEGACY STATUS | PARTIAL — documents the current gap; FULL path proposed (§6) |

**AUTHORITATIVE/CURRENT:** This doc is honest that the implementation is PARTIAL — it contradicts the BINDING identity contract's Rules P1/P3 (algorithm MUST be identified alongside fingerprint; cross-format comparison MUST be rejected with fingerprint_format_mismatch audit): DB has no fingerprint_algorithm column; comparison is plain string compare (gateway_identity_manager.cpp:499-504 per §2.5). Middleware computes fingerprint by shape (gateway_signature.go:249-260) matching this doc's description, and labels AEGIS "legacy" (consistent with protocol_contract_v1 §3, NOT with identity contract).
**REFERENCED BY PRODUCTION:** protocol_test.go:123 + test_protocol_contract.cpp:142 cite §5 principle 5 (same fixture both languages).
**CONTRADICTIONS:** vs gateway_profile_identity_contract (BINDING) — P1/P3 normative rules unimplemented by the very implementation this doc records (CONTRACT_CONFLICT between the two docs/protocols files; the fingerprint doc is effectively the gap record proving the identity contract is violated).

## 1.6 ota_install_response_contract.md

| Field | Value |
|---|---|
| VERSION | RC1 (line 4) — no version number field |
| DATE | n/a |
| STATUS | Authoritative for AegisDrive RC1 (line 4) |
| OWNER | Gateway team, Cloud API team, Security Audit (line 5) |
| SCOPE | OTA install response: status/install_status/decision/evidence_result/error/error_code; runtime artifacts (manifest.json, chunks/, staging/, install/installed_version.json, ota_progress.json, ota_evidence.jsonl); nlohmann::json parsing rules |
| NORMATIVE LANGUAGE | "TWO independent status fields. They MUST NOT be merged, aliased, or implied" (§2, 13); status allowed success/failed/pending (§2.1, 18); install_status 9 values in lifecycle order (§2.2, 26-37); "Any other combination is a contract violation and MUST be rejected by auditors" (§3, 56); decision PROCEED only after BOTH guards pass; guard failure MUST set REJECT or RETRY (§4, 66); "error MUST NEVER be an object or array" (§6.1, 96); non-null error_code MUST pair with non-null error (§6.2, 111); ota_evidence.jsonl "Append-only. MUST NOT be rewritten or truncated" (§7.3, 159); §8 nlohmann forbidden pattern .value("...", nullptr) — "This rule is non-negotiable" (161-202) |
| STATE VOCABULARY | status: success/failed/pending; install_status: MANIFEST_FETCHED/CHUNKS_DOWNLOADED/KEY_GRANT_RECEIVED/DECRYPTED/INSTALLING/INSTALL_SUCCESS/INSTALL_FAILED/EVIDENCE_GENERATED/ANCHORED; decision: PROCEED/REJECT/RETRY; anchor_status: PENDING_CHAIN/PENDING_RECEIPT/ANCHORED (§5) |
| WRITER/PRODUCER | C++ Gateway install state machine (install_status), Cloud API transport layer (status), Gateway policy guards (decision) |
| CONSUMER | Cloud API (synthesize/audit), Console Web display, alerting/retry policy (error_code) |
| FAILURE SEMANTICS | install_status→status mapping table (§3); INSTALL_FAILED terminal on failure path, ANCHORED terminal on success (§2.2, 38) |
| PERSISTENCE SEMANTICS | runtime/vehicles/{vehicle_id}/ota/{campaign_id}/{release_id}/ files (§7); installed_version RFC3339 (§7.1) |
| RUNTIME DEPENDENCY | campaign_policy_guard + ota_install_policy_guard (§4) |
| LEGACY STATUS | RC1-authoritative; fixes type_error.302 class (§8) |

**AUTHORITATIVE/CURRENT:** Mostly implemented in C++ (gateway_ota_runtime.cpp:760 MANIFEST_FETCHED evidence, 950-952 KEY_GRANT_RECEIVED, 1228 INSTALL_SUCCESS, ota_progress.json/ota_evidence.jsonl/installed_version.json paths at 678-679, 1354-1366; gateway_api_routes.cpp:787-789 status/install_status).
**REFERENCED BY PRODUCTION:** C++ gateway runtime (above).
**CONTRADICTIONS:**
- CODE: gateway_ota_runtime.cpp:1266 writes install_status "INSTALLED" — NOT in the contract's 9-value enumeration (CONTRACT_VIOLATION; either the value or the doc is wrong).
- DOC-vs-DOC: protocol_contract_v1 §7.2 defines 13 OTA phases (INIT, PROFILE_FETCHED, MANIFEST_FETCHED, MANIFEST_VERIFIED, CHUNK_DOWNLOADING, CHUNK_VERIFIED, PACKAGE_REASSEMBLED, KEY_GRANTED, DECRYPTED, INSTALLED, EVIDENCE_CREATED, ANCHORED, FAILED) — a different vocabulary (CONTRACT_CONFLICT on OTA lifecycle vocabulary across two docs; C++ uses both "INSTALLED" (v1) and "INSTALL_SUCCESS" (this contract)).

## 1.7 docker_network_contract.md (docs/protocols/)

| Field | Value |
|---|---|
| VERSION | n/a |
| DATE | Last updated 2026-08-02 (line 4) |
| STATUS | Normative (line 3) |
| OWNER | Infra/Console teams |
| SCOPE | Docker Compose service registry (aegisdrive-cloud-api:8000, aegisdrive-console-web:80/5173, besu-rpc:8545, aegisdrive-mysql:3306, aegisdrive-redis:6379, aegisdrive-minio:9000, aegisdrive-signal-hub:8082, aegisdrive-vehicle-twin:8081, aegisdrive-gateway-cpp:8080), inter-container addressing (service names not 127.0.0.1), Vite proxy env (VITE_API_PROXY_TARGET priority, CONSOLE_API_TARGET, PROXY_API_TARGET legacy), nginx rules, health endpoints |
| NORMATIVE LANGUAGE | "All Docker Compose services and Console Web containers MUST conform" (3); "Containers MUST address peer services by Docker Compose service name, NOT by 127.0.0.1" (32-34); Forbidden examples (43-47); "The nginx config MUST contain" (76); Vite fallback chain rule (72-73) |
| STATE VOCABULARY | none |
| WRITER/PRODUCER | compose files, console-web Vite config |
| CONSUMER | all containers + console-web |
| FAILURE SEMANTICS | ECONNREFUSED 127.0.0.1:<port> inside container (§6 violations); proxy misconfig → all API calls fail |
| PERSISTENCE SEMANTICS | n/a |
| RUNTIME DEPENDENCY | Docker Compose network |
| LEGACY STATUS | n/a |

**AUTHORITATIVE/CURRENT:** STALE — see below. The other docs/protocols contracts (runtime_status, gateway_profile_identity, gateway_signed_request) reference network topology (deployment/docker_network_contract.md line 6) but the deployment version of the contract has different normative content.
**REFERENCED BY PRODUCTION:** no code reference found.
**CONTRADICTIONS (C1, major):** docs/deployment/docker_network_contract.md (BINDING, "single source of truth", line 25-26) defines: bare service names (cloud-api/gateway-cpp/vehicle-ingress/besu/mysql/redis/minio), gateway-cpp port 8200, host MySQL 3307, env PROXY_API_TARGET, network aegisdrive-net, three compose profiles (default/demo/testbench/planned-command). Actual compose files follow the deployment version: docker-compose.aegisdrive-final.yml uses cloud-api + PROXY_API_TARGET: http://cloud-api:8000 + PROXY_GATEWAY_TARGET: http://gateway-cpp:8200 (lines 38-40); docker-compose.qbft-final.yml uses gateway-cpp 8200 + AEGIS_GATEWAY_URL=http://gateway-cpp:8200 (lines 250,278). docs/protocols/docker_network_contract.md's service names (aegisdrive-cloud-api as the compose service name), gateway port 8080, host MySQL 3306, and VITE_API_PROXY_TARGET/CONSOLE_API_TARGET as the docker defaults are NOT what production compose uses (vite.config.ts reads VITE_API_PROXY_TARGET || PROXY_API_TARGET — the protocols name first, but final.yml sets PROXY_API_TARGET only). PRIMARY: CONTRACT_CONFLICT between two normative docs; the docs/protocols copy is DEPLOYMENT_STALE.

---

# PART 2 — packages/canonical normative claims (CANONICAL_CODE inventory)

| Artifact | Normative claim | Evidence | Status |
|---|---|---|---|
| packages/canonical/envelope.go | Envelope preimage H(domain||schema_id||schema_version||algorithm_id||length||bytes); uint64 BE length fields; domain "AEGIS:TRUST:EVENT:v1" | envelope.go:10-16, 25-38 | implemented; references missing "canonical-encoding.md rule 10" (line 11) |
| packages/canonical/schema.go | CanonicalEncodingProfile = "AEGIS-DETERMINISTIC-CBOR-V1" (line 11); 6 registered object types; schema_id = SHA256(profile||0x00||object_type||0x00||be32(version)) (67-82); enum maps frozen (severity 5, status PROVISIONAL/VALIDATED/FINALIZED/REJECTED/REVERSED) | schema.go:11,19-52,67-82,113-125 | implemented; references registry/schema-registry.yaml + registry/crypto-registry.yaml (lines 10,14,41) — FILES ABSENT in checkout + git history (CONTRACT_MISSING provenance) |
| packages/canonical/errorcodes.go | Frozen error-code catalog (12 codes) mirroring registry/error-codes.csv | errorcodes.go:5-34 | implemented; registry/error-codes.csv ABSENT; code list differs from protocol_contract_v1 §12 and gateway_signed_request §10 (CONTRACT_CONFLICT across error-code catalogs) |
| packages/canonical/signed_operation.go | SignedOperationEnvelope v1 (protocol v1, ECDSA_P256 sole algo, OTA/DIGITAL_KEY/V2X domains, RM2 §37 ext fields optional) | signed_operation.go:16-57 | implemented |
| packages/canonical/trustevent.go | TrustEvent schema v1; required 0x64 hex fields; enum via CheckEnum | trustevent.go:7-33 | implemented |
| packages/canonical/keriwire.go | Cloud API→KERI verifier ONE wire contract (KeriWireEnvelope: aid/event verbatim/signatures indexed/receipts/subject_id NOT rebind) | keriwire.go:1-43 | implemented (KERI boundary — UPSTREAM_KERI_OWNED beyond the DTO) |
| packages/canonical/cbor.go | Deterministic CBOR: sorted keys, no floats, uint times, enum-as-int, missing≠empty | cbor.go:1-13 | implemented; references "spec: 05 canonical-encoding.md" (line 2) — ABSENT |
| packages/canonical/operationstate/operationstate.go | SINGLE canonical Operation Lifecycle: vocabulary = up83 chk_operations_status_16 (RM2-D2 §41); Order = up83 order; transitions monotone forward; terminal COMPLETED/BLOCKED/FAILED; same-state = idempotent no-op; DB CHECK = vocabulary gate, package = edge gate | operationstate.go:1-27, 32-57, 83-101 | implemented + frozen 2026-08-15; matches up83 CHECK (up83.go:117-121) and RM2-00B §3.6 — the one clean doc-code-DB agreement found |

# PART 3 — DB CHECK constraints / status columns (DATABASE_CONSTRAINT inventory; grep CHECK/ENUM/status across apps/cloud-api-go/internal/infrastructure/migrations)

| Migration | Constraint | Vocabulary | Writer | Contract alignment |
|---|---|---|---|---|
| up77 (migrations.go:4356) | chk_operations_status | REQUESTED,AUTHORIZED,EXECUTING,EXECUTED,EVIDENCED,ANCHORED,SETTLED,TRANSITIONED,COMPLETED (9) | legacy operations | SUPERSEDED by up83 (dropped, up83.go:112-115) |
| up83 (up83.go:117) | chk_operations_status_16 | RECEIVED,AUTHORIZING,AUTHORIZED,DENIED,EXECUTING,EXECUTED,EVIDENCED,ANCHOR_PENDING,ANCHORED,SETTLEMENT_PENDING,SETTLED,TRANSITION_PENDING,TRANSITIONED,COMPLETED,BLOCKED,FAILED (16) | operationssvc + settlement worker | MATCHES operationstate.go + RM2-00B §3.6 ✓ |
| up80 (up80.go:52) | chk_control_states_status | ACTIVE,ROTATING,DISPUTED,FORKED,RECOVERY_REQUIRED,REVOKED,CLOSED | keri-verifier sink | KERI boundary (UPSTREAM_KERI_OWNED); ADR-012 will downgrade this table to derived cache |
| up81 (up81.go:52) | chk_key_state_checkpoints_status | PROPOSED,VERIFIED,FINALIZED,DISPUTED,SUPERSEDED | (no production writer — OTA-F03) | matches RM2-00B §3.2; 0 rows live |
| up89 (up89.go:57,89) | chk_ota_pre_state_status / chk_ota_permits_status | RECORDED,CONSUMED,EXPIRED,INVALIDATED / ACTIVE,CONSUMED,EXPIRED,REVOKED | OTA permit gate | RM2 OTA governance design; permit issuance blocked (OTA-F03) |
| up90 (up90.go:65-92) | chk_odkl_* / chk_odkus_* | offline DK lease/slot enums + invariants (validity_end>validity_start, remaining<=max_use_count) | offline DK svc | schema columns validity_start/validity_end; runtime.go query uses valid_from/valid_until → live 1054 (DK-F1) — COLUMN-NAME CONTRACT GAP |
| up92 (up92.go:57-59) | chk_v2x_alloc_* | ACTIVE,EXHAUSTED,EXPIRED,REVOKED + counter/validity invariants | RM2-09 | n/a |
| up93 (up93.go:46) | chk_propagation_effect | FREEZE,LOWER_TRUST,NONE | propagation worker | n/a |
| up95 (up95.go:41,52) | chk_root_status / chk_root_binding_evtype | ACTIVE,MONITORED,SUSPENDED / ENROLLMENT,HARDWARE_ATTESTATION | v2x root_governance | n/a |
| up96 (up96.go:51-53) | chk_loc_state / chk_traj_state / chk_risk_class | TRUSTED,DEGRADED,SUSPECT,UNTRUSTED / PLAUSIBLE,DEGRADED,IMPLAUSIBLE,INSUFFICIENT_DATA / R1_NORMAL,R2_HIGH_IMPACT | v2x worker (location SIMULATED — WG-04) | n/a |
| up97 (up97.go:37) | chk_witness_class | RSU_SIGNED_LOCATION_WITNESS,CO_LOCATION_EDGE,INFRA_TRAFFIC_STATE | (no production writer — V2X-F08) | n/a |
| up82/84/86/87/88 | eligibility profile / risk snapshot / ota supplier/approver/proposal/approval/ecu enums | various | RM2 svc/workers | n/a |
| up50 (migrations.go:1216-1223) | gateway_identities status/binding_status DEFAULT 'ACTIVE', trust_status DEFAULT 'VERIFIED' (NO CHECK) | — | middleware gates | CONFLICTS identity contract §6 (default UNVERIFIED) + runtime R1/R2 — latent DDL trap |
| evidence_batches.status | NO CHECK constraint | — | evidence + anchor workers | CONFLICT: runtime_status_contract §2 (7 values, PENDING_CHAIN entry) vs code/golden (BATCHED entry) — storage does not arbitrate |

ENUM() column types: 0 hits in migrations — all statuses are VARCHAR with optional CHECK (or none). Therefore BINDING contract enumerations are enforced ONLY where a CHECK exists; evidence_batches.status, gateway_identities lifecycle columns, vehicles.status, ota_install_tasks.status are unconstrained.

---

# PART 4 — Summary verdicts per contract (authoritative/current/referenced/contradicted)

| Contract | Still authoritative/current? | Referenced by production? | Contradicted by |
|---|---|---|---|
| gateway_signed_request_contract (AEGIS-SIGN-V1) | PARTIAL (core format current; error-code + header contract not) | comment-level (migrations.go:1248); behavior-level via middleware | its own §5 (newline example); middleware 18 codes; missing GatewaySignature header; protocol_contract_v1 §5 (timestamp/path) |
| gateway_profile_identity_contract | PARTIAL (ACTIVE gates implemented w/o full conjunction) | middleware query + ingress | protocol_contract_v1 §3 (format roles); fingerprint doc (PARTIAL gap); up50 DDL defaults |
| runtime_status_contract | PARTIAL (R1/R2 enforced in tests; batch vocab not) | ingress + code comments | code/golden batch vocabulary (BATCHED); undefined BOUND; vehicle.go comment-vs-code |
| evidence_integrity_contract | MOSTLY (merkle real) | parity tests | C++ BatchRoot full impl vs "empty stub" claim |
| gateway_profile_fingerprint | SELF-DECLARED PARTIAL (gap record) | tests cite §5 | identity contract Rules P1/P3 (unimplemented) |
| ota_install_response_contract | MOSTLY (C++ implements) | C++ gateway runtime | C++ "INSTALLED" (line 1266); protocol_contract_v1 §7.2 phases |
| docker_network_contract (protocols/) | STALE | none | deployment/docker_network_contract.md + actual compose (final.yml/qbft-final.yml) |

UNKNOWNs / not verified: (1) live cloud-api/worker processes not running → runtime conformance of middleware/rendering not exercised this round; (2) whether DEPLOYMENT_MANIFEST_PATH is set in the running profile; (3) which registry address the live anchor-worker resolves; (4) KERI internals (controlstate/kel_*) classified UPSTREAM_KERI_OWNED, not evaluated; (5) console-web status rendering per runtime_status_contract §5 not re-verified (frontend scope).
