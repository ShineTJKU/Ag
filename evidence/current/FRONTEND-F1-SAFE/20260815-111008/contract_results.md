# CONTRACT_RESULTS（F1-01..15 映射到测试）
| Case | 验证 | 测试位置 | 结果 |
|---|---|---|---|
| F1-01 console client vehicle list success | getConsoleVehicles 解析 | api/console.spec.ts | ✅ |
| F1-02 pagination (cursor 透传/解析) | parsePage + params | api/console.spec.ts | ✅ |
| F1-03 Vehicle360 success | parseVehicle360FromRaw | api/console.spec.ts | ✅ |
| F1-04 Activity success | parseActivityFromRaw | api/console.spec.ts | ✅ |
| F1-05 401 | adapter 注入 | api/console.spec.ts | ✅ |
| F1-06 403 | adapter 注入 | api/console.spec.ts | ✅ |
| F1-07 500/unavailable | adapter 注入 + console.service unavailable | api/console.spec.ts + console.service.spec.ts | ✅ |
| F1-08 UNKNOWN preserved | parsePage/360 缺字段 → UNKNOWN | 两 spec | ✅ |
| F1-09 STALE preserved | semantic parseFreshness('STALE') | semantic.spec.ts | ✅ |
| F1-10 missing identity not trusted | identity → UNKNOWN（非 trusted/untrusted） | console.spec.ts + console.service.spec.ts | ✅ |
| F1-11 unknown reason code safe rendering | UNKNOWN_REASON(<code>) | semantic.spec.ts | ✅ |
| F1-12 no direct legacy domain route for migrated pages | fleet-vehicles DEPRECATED + getVehicles→/console | apiRegistry + fleet.service | ✅ |
| F1-13 fake/planned API not used by production path | PLANNED 条目无产品调用（inventory 核查） | api_inventory.md | ✅ |
| F1-14 tx_hash alone does not render ANCHORED | evidenceStatePresentation('TX_SUBMITTED')→PENDING_RECEIPT | semantic.spec.ts | ✅ |
| F1-15 KERI VERIFIED alone does not render Effective ACTIVE | parseVehicle360 无 effectiveAuthority 字段 + EFFECTIVE_AUTHORITY_R2_ONLY | console.spec.ts + semantic.spec.ts | ✅ |

CONTRACT = frontend DTO shape == backend /console/* response（console.go 响应结构已核对：items/next_cursor/has_more/limit/authority/freshness；vehicle/binding/identity/governance_grants/operations_summary；activity/mainline）
