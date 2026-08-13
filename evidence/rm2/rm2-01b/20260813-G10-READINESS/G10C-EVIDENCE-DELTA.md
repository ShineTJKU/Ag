# RM2-01B G10-C — Evidence Delta：B0 端口漂移根因措辞修正

**日期**：2026-08-13
**上游**：fd69e666（G10-B B0）/ 9acc3181（G10-B evidence）
**性质**：措辞修正（不回改旧提交；G10-B PASS 不受影响）

## 修正内容

**旧表述**（G10B-B0-PORT-NORMALIZATION.md）：

```text
8080 是 gateway 自身端口 → 默认配置死循环，从未正确连上 verifier
```

**正确根因**（用户指正）：

```text
Docker 网络里 hostname 仍是 keri-verifier（service 名未变）
AEGIS_KERI_VERIFIER_URL=http://keri-verifier:8080
→ 解析到 keri-verifier 容器，但 8080 是 verifier 未监听的端口
  （verifier 监听 8600；8080 是 gateway 自身端口）
→ 结果 = 连接失败 / connection refused（不可达）
→ 不是 "gateway 自己接收请求形成 loop"
```

**关键区别**：死循环意味着请求回到 gateway 并可能被 gateway 处理（危险语义）；实际是 **connection refused**（verifier 容器 8080 无 listener）——fail-closed 的不可达错误，gateway 会如实报错。

## 为什么是 connection refused

```text
Docker bridge 网络：
  service 名 keri-verifier → 容器 IP
  容器内 listener = 8600（EXPOSE/CMD/healthcheck 一致）
  8080 无进程监听
  gateway 请求 http://keri-verifier:8080 → TCP 连接被拒绝
  （同一容器 IP，目标端口 8080 无 listener）
```

## 结论

```text
B0 修复（fd69e666：env 默认 8080→8600）仍然正确且必要
  —— 修正后 gateway 指向 verifier 真实监听端口 8600
G10-B PASS 不受此措辞修正影响
G10-C evidence 采用正确根因表述
```
