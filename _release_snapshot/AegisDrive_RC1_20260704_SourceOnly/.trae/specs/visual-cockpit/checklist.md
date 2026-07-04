# Checklist

## Simulator API
- [ ] `POST /simulator/scenarios/apply` 支持 9 个场景
- [ ] `GET /simulator/cockpit/state` 返回聚合状态 JSON
- [ ] `POST /simulator/events/clear` 清空事件
- [ ] `POST /simulator/state/reset` 重置状态

## Console Web 结构
- [ ] `RuntimeCockpit.vue` 主页面可渲染
- [ ] 路由 `/runtime-cockpit` 已注册
- [ ] 侧边栏菜单有入口
- [ ] `runtimeCockpit.ts` API 层完整

## Vehicle Control Panel
- [ ] Speed 按钮 0/20/40/80 + 自定义输入可用
- [ ] Gear 按钮 P/R/N/D 可用
- [ ] Battery 按钮 20/50/80 + 自定义输入可用
- [ ] Brake 按钮 0/50/100 可用
- [ ] Steering 按钮 -30/0/30 可用
- [ ] Door Open/Close 按钮可用（写 IsOpen，不写 IsLocked）
- [ ] 9 个场景预设按钮全部可用

## Vehicle Overview Panel
- [ ] 显示 speed/gear/battery/brake/steering/door_locked/door_open
- [ ] 信号变化实时刷新

## OTA Process Panel
- [ ] Load Valid OTA Request 填充正确参数
- [ ] Start OTA Install 调用 Gateway
- [ ] Test Moving Vehicle 显示 VEHICLE_MOVING
- [ ] Test Low Battery 显示 BATTERY_SOC_TOO_LOW
- [ ] 显示 version/partition/status/progress/preconditions

## Digital Key Process Panel
- [ ] UNLOCK ACTIVE → 200 ALLOW, door_locked 变化
- [ ] UNLOCK REVOKED → 403 DENY, door_locked 不变
- [ ] UNLOCK EXPIRED → 403 DENY, door_locked 不变
- [ ] UNLOCK MISSING → 403 DENY, door_locked 不变
- [ ] 显示 action/key_id/grant_status/decision/reason_code

## V2X Process Panel
- [ ] Normal → CANDIDATE
- [ ] High Support → CONFIRMED
- [ ] Replay → REJECTED REPLAY_DETECTED
- [ ] Expired → REJECTED FRESHNESS_CHECK_FAILED
- [ ] Unknown → REJECTED SENDER_UNTRUSTED

## Gateway Decision Panel
- [ ] 显示 health/profile_source/binding_status/identity_status
- [ ] 显示 last_decision/last_reason_code/active_grants_count
- [ ] 每次操作后刷新

## Runtime Timeline
- [ ] 显示最近事件列表
- [ ] Refresh / Clear Events 按钮可用

## 安全边界
- [ ] 界面无直接写 door_locked
- [ ] 界面无直接写 OTA InstallStatus/InstallProgress
- [ ] 界面无直接写 V2X decision/reason_code
- [ ] 界面无直接写 Security last_decision
- [ ] Simulator 不绕过 Gateway

## npm 构建
- [ ] `npm --prefix apps/console-web run typecheck` 通过
- [ ] `npm --prefix apps/console-web run build` 通过

## Qt 状态
- [ ] Qt SDK 存在？→ 构建运行
- [ ] Qt SDK 不存在？→ QT_COCKPIT BLOCKED_BY_MISSING_SDK

## 最终报告
- [ ] 结论：VISUAL VEHICLE CONTROL COCKPIT CLOSED / PARTIAL / REGRESSED
