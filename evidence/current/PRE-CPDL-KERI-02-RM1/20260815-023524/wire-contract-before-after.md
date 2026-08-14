# Wire Contract Before/After（KERI-R1 修复）

## Before（R1 缺陷）

### Cloud API relay 发端（api_v2_projection.go:73-83，修复前）
```json
{
  "aid": "DGmttkw2yRHy7O6jlZt9HM2cWg1tYB6bnM8pMk9ge9gT",
  "sequence_number": 0,
  "event_digest": "EIc4pAsg7a7yyokTucuaGRQB02j6dB68KTr2MPfs8B0F",
  "previous_event_digest": "",
  "ilk": "icp",
  "keys": ["0x..."],
  "next_commitment": ["0x..."],
  "key_digest": "0x...",
  "subject_id": "..."
}
```

### 真实 verifier 收端契约（api.go:111-121 verifyRequest）
```go
type verifyRequest struct {
	AID        string            `json:"aid"`
	Event      json.RawMessage   `json:"event"`        // 原始 KERI event
	Signatures []sigWire         `json:"signatures"`   // [{raw, index}]
	Receipts   []json.RawMessage `json:"receipts"`
	SubjectID  string            `json:"subject_id,omitempty"`
}
```

### 实证复现（真实 verifier，HEAD 二进制）
```
POST /v1/events/verify  (扁平 payload)
→ HTTP 400 {"valid":false,"reason":"AUTH_SIGNATURE_INVALID","detail":"keri: malformed event: empty input"}
→ kel_events / control_events 零行
```

## After（RM1 修复）

### 共享 canonical DTO（packages/canonical/keriwire.go）
```go
type KeriWireEnvelope struct {
	AID        string            `json:"aid"`
	Event      json.RawMessage   `json:"event"`        // 原始/规范事件字节，绝不复用 map re-marshal
	Signatures []KeriSigWire     `json:"signatures"`   // [{raw, index}]
	Receipts   []json.RawMessage `json:"receipts"`
	SubjectID  string            `json:"subject_id,omitempty"`
}
type KeriSigWire struct {
	Raw   string `json:"raw"`
	Index int    `json:"index"`
}
```

### Cloud API relay 发端（api_v2_projection.go，修复后）
```json
{
  "aid": "...",
  "event": "<原始 KERI event JSON 字节>",
  "signatures": [{"raw": "0x...", "index": 0}],
  "receipts": [],
  "subject_id": "<== aid 或省略>"
}
```

### 修复后行为
- legacy 扁平 body → `400 KERI_EVENT_MATERIAL_REQUIRED`（显式拒绝，不静默兼容）
- subject_id != aid → `400 SUBJECT_AID_MISMATCH`（无可信映射，fail-closed）
- verifier 不可达 → `503 KERI_VERIFIER_UNAVAILABLE`（零 mutation）
- verifier reject → `400 KERI_REJECTED`（零 mutation）
- verifier valid → 200（仅 verifier 报告成功；Cloud API 零 trusted 写入）
