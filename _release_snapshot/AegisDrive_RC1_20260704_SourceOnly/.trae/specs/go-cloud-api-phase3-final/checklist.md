# Checklist: Go Cloud API Phase 3 — Final Backend-Gateway Closure

## 编译与 Docker
- [X] GO-FINAL-001 Go binary exists (build/cloud-api-go.exe)
- [X] GO-FINAL-002 Go build passes (exit 0)
- [X] GO-FINAL-003 go test passes (exit 0)
- [X] GO-FINAL-004 go vet passes (exit 0)
- [X] GO-FINAL-005 Docker cloud-api uses Go image
- [X] GO-FINAL-006 Docker cloud-api does not run uvicorn
- [X] GO-FINAL-007 Port 8000 served by Go Cloud API
- [X] GO-FINAL-008 Python FastAPI not runtime

## 健康检查
- [X] GO-FINAL-009 System health real (all components)
- [X] GO-FINAL-010 MySQL health real
- [X] GO-FINAL-011 MinIO health real
- [X] GO-FINAL-012 Besu health real
- [X] GO-FINAL-013 Migrations applied (22 versions)

## 密钥管理
- [X] GO-FINAL-014 firmware_releases.encryption_key not used
- [X] GO-FINAL-015 Raw AES key not stored in any table
- [X] GO-FINAL-016 ota_encryption_metadata exists
- [X] GO-FINAL-017 ota_key_grants exists with wrapped key

## OTA 加密
- [X] GO-FINAL-018 Encrypted OTA upload succeeds
- [X] GO-FINAL-019 Encrypted hash differs from plaintext hash
- [X] GO-FINAL-020 Key grant stores wrapped key only

## Key Grant 授权
- [X] GO-FINAL-021 Valid gateway gets key grant (200)
- [X] GO-FINAL-022 Wrong vehicle rejected
- [X] GO-FINAL-023 Wrong gateway rejected
- [X] GO-FINAL-024 Revoked gateway rejected (real DB test)

## C++ Gateway AES-GCM
- [X] GO-FINAL-025 C++ Gateway gets key grant from Go API
- [X] GO-FINAL-026 C++ Gateway AES-GCM decrypts (BCrypt success)
- [X] GO-FINAL-027 C++ Gateway auth tag verifies
- [X] GO-FINAL-028 Tampered auth tag fails (real test)
- [X] GO-FINAL-029 Decrypt failure does not write slot
- [X] GO-FINAL-030 Inactive slot hash equals root bin hash
- [X] GO-FINAL-031 Active slot not overwritten

## 密钥脱敏
- [X] GO-FINAL-032 latest_install.json contains no key
- [X] GO-FINAL-033 ota-install.log contains no key
- [X] GO-FINAL-034 Evidence contains no key
- [X] GO-FINAL-035 Operator audit logs contain no key

## 证据链
- [X] GO-FINAL-036 Evidence hash chain valid
- [X] GO-FINAL-037 Anchor has real tx_hash/block_number
- [X] GO-FINAL-038 OTA audit logs count > 0

## Docker 打包
- [X] GO-FINAL-039 Docker package tar exists
- [X] GO-FINAL-040 SHA256SUMS covers image tar
- [X] GO-FINAL-041 package_manifest covers image tar

## 最终验收
- [X] GO-FINAL-042 All reports consistent
- [X] GO-FINAL-043 No fake PASS
- [X] 所有验收红线 0 FAIL
- [X] 所有验收红线 0 SKIP
- [X] 所有验收红线 0 PARTIAL
- [X] 6 份最终报告统一 release_id = FINAL-GO-ENCAB-001
- [X] FINAL_BACKEND_GATEWAY_INTEGRATION_CLOSURE_REPORT.md 结论为 ACCEPT
