# RM2-05A — SQLRiskAdapter 生产接线点（RM2-04P 消费入口）

## 生产适配器类型（本卡交付）
- SQLRiskAdapter 实现 authorityruntime.RiskPort 接口（ports.go: RiskPort.Evaluate(ctx, subjectID, domain, action) (RiskState, error)），
  替换 RM2-04 notwired.go 的 notWiredRisk 占位（原返回 ErrAuthorityUnavailable: risk/not-production-wired）。

## AuthorizeTyped 消费位置（RM2-D2 §34 step 8, runtime.go）
- runtime.go: risk, err := r.ports.Risk.Evaluate(ctx, req.Actor.IdentityID, req.Resource.Domain, req.ActionType)
- Risk 是 INPUT：Evaluate 返回的 RiskState 被 BuildAuthoritySnapshot（snapshot.go）编码进 RiskDigest
  （DigestText("risk:"+Policy+":"+score)），决策持久化由 MySQLDecisionStore（store.go）写入 authority_snapshots.risk_digest / authorization_decisions risk_ref。

## 错误语义（fail-closed）
- SQLRiskAdapter.Evaluate 所有失败路径（nil-DB / 无政策域 / 政策 disabled）返回包装 ErrAuthorityUnavailable；
  runtime.go blockedOrDeny 对 ErrAuthorityUnavailable -> BLOCKED + DEPENDENCY_UNAVAILABLE（永不 ALLOW）。
  reason code = authorization.ReasonDependencyUnavailable（§32）。

## RM2-04P 接线动作（后续卡，不在本卡结论内）
- 在 production Runtime 组装点把 ports.Risk 从 notWiredRisk 换成 &SQLRiskAdapter{DB: <prod db>}，
  并确保待授权域在 risk_policies 表有 enabled 政策行（否则 AuthorizeTyped 对 Risk 返回 BLOCKED）。

