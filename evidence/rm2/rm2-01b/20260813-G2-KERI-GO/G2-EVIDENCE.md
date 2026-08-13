# RM2-01B G2 — Serder + Indexed Signature + Threshold Verification 证据

**日期**：2026-08-13
**STAGE**：G2（G0 冻结、G1 完成后的独立阶段）
**BRANCH**：feature/rm2-01b-keri-go

## 1. 实现内容

```text
internal/keri/serder.go      — SerderKERI-compatible 事件解析/验证（icp/rot/ixn）
internal/keri/siger.go       — CESR indexed signature wire 解析 + Ed25519 验证
internal/keri/threshold.go   — 整数阈值（weighted 拒绝，D-6 fail-closed）
internal/keri/verify.go      — VerifyEvent 统一入口（解析+验签+阈值+duplicate 防御）
internal/keri/g2_verify_test.go       — P1/P2 + N1..N16 单元测试
internal/keri/g2_differential_test.go — keripy 1.3.6 差分测试（8 vectors）
internal/keri/testdata/g2_golden_keripy.json — 冻结 golden vectors（keripy 1.3.6 生成）
```

## 2. Oracle 事实（keripy 1.3.6 容器实测）

```text
Q1  验签 message = serder.raw（preserve-order compact JSON bytes）——与 G1 canonical 一致
Q1b 有效 icp 签名 validateSigs = True
Q2  duplicate index 不满足 kt=2（False）；同一签名占 idx0+idx1 也不满足
Q3  index OOB → IndexError 异常（fail-closed）
Q4  insufficient threshold → False（不异常）
Q5  wrong key → ValidationError 异常
Q6  kt=0 → ValueError（sith < 1 拒绝）；weighted "1/2" → ValueError（1.3.6 只支持整数）
```

## 3. CESR 关键修正（G2 发现，G1 correction）

```text
ParseVerifier 的 CESR mid-padding 解码：
  44 字符 qb64 = code + 43-char body
  body = b64url(0x00||raw)[1:]  （32 字节 key → 33 字节 prepadded → 跳过首 base64 字符）
  解码 = base64url('A' + body) → 33 字节（00||raw）→ 取 [1:]
  keri Verfer.raw 实测：DAKOalYL... → 028e6a560b7f2ca677a5747e918160b2e532b89961b35c0dfa19e690b6bb1d0a
```

## 4. 验证链（正式命令，非临时脚本）

```text
go build ./...              → EXIT 0
go vet ./internal/keri/...  → EXIT 0
gofmt -l internal/keri/     → 空（已格式化）
go test ./internal/keri/... -count=1 → ok（G1 4 + G2 19 + Differential 8 全 PASS）
go test ./internal/controlstate/... -count=1 → ok（回归无损 HG-9）
```

## 5. Differential parity（HG-8）

```text
P1-icp-valid     Go=accept  keripy=accept  ✓
P2-rot-valid     Go=accept  keripy=accept  ✓
N4-said-mismatch Go=reject  keripy=reject  ✓
N11-sig-bitflip  Go=reject  keripy=reject  ✓
N12-index-oob    Go=reject  keripy=reject  ✓
N13-dup-kt2      Go=reject  keripy=reject  ✓
N14-insufficient Go=reject  keripy=reject  ✓
N15-wrong-key    Go=reject  keripy=reject  ✓
```

## 6. Hard Gates

```text
HG-1 icp 单事件验证       PASS
HG-2 rot 单事件验证       PASS
HG-3 signature bit flip  PASS
HG-4 payload tamper      PASS
HG-5 out-of-range index  PASS
HG-6 duplicate index     PASS
HG-7 insufficient thresh PASS
HG-8 differential parity PASS
HG-9 controlstate 回归   PASS
HG-10 并发任务卡零吸收    PASS（7 卡保持 unstaged）
```

## 7. 提交

```text
G2 BASE           = ea98dd57（G1 完成态）
G2 IMPLEMENTATION = a735f6ef
G2 EVIDENCE       = 83baf536（DIRECT PARENT = a735f6ef）
G2 COMMIT COUNT   = 2（impl + evidence；ea98dd57 是 base 不计入）
并发任务卡未触碰（RM2-04P/06/06C-OTA/06D/06E/09/10，全程 unstaged）
```

## 8. 验证证据边界

```text
G2-EVIDENCE.md              → sealed in 83baf536（canonical evidence）
G2-VERIFY-144133.txt        → SUPPLEMENTAL POST-COMMIT VERIFICATION（untracked，
                              83baf536 之后生成，未 seal；仅作为补充复核输出）
                              git ls-files 对该文件无输出 = 未进任何 commit
```

## 9. 边界声明（禁止提前 G3）

本阶段未实现：KELStore / AID state / sequence continuity / prior digest 链 /
next-commitment enforcement / fork / recovery / witness / HTTP / Python 删除。
G2 只回答"单个 KERI 事件解析/SAID/验签/阈值是否有效"。
