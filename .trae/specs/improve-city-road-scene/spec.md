# Improve City Road Scene Spec

## Why
当前城市道路测试场存在四个问题：右侧路灯灯臂方向反了（背离路面）、道路太短场景太小、OrbitControls 距离/角度限制过紧导致看不到完整场景、楼宇只是方盒子太粗糙。

## What Changes
- 修复右侧路灯灯臂朝向（朝路面方向旋转 180°）
- 道路长度从 60 扩大到 120，建筑数从 16 增加到 24，建筑分布跟随扩展
- 放宽 OrbitControls：`maxDistance` 从 5.6 → 14，`maxPolarAngle` 从 0.46π → 0.48π
- 建筑改为多段式结构（基座+塔楼+屋顶设备），增加凹凸细节，不再是纯方盒子

## Impact
- Affected specs: replace-frontend-3d
- Affected code:
  - `apps/console-web/src/three/modules/EnvironmentBackdropManager.ts` — 路灯朝向、道路长度、建筑生成逻辑
  - `apps/console-web/src/three/config/camera.config.ts` — maxDistance、maxPolarAngle

## MODIFIED Requirements

### Requirement: 路灯方向
系统 SHALL 使两侧路灯灯臂均朝向道路中心。

#### Scenario: 右侧路灯指向路面
- **WHEN** 场景渲染
- **THEN** X>0 侧路灯灯臂朝向 -X（指向路面），X<0 侧路灯灯臂朝向 +X（指向路面）

### Requirement: 道路与场景规模
系统 SHALL 提供足够长度的城市道路测试路段。

#### Scenario: 道路长度
- **WHEN** 场景渲染
- **THEN** 道路从 60m 扩展到 120m，建筑、人行道、路侧设备、科技线随道路等比例延伸

#### Scenario: 建筑分布
- **WHEN** 场景渲染
- **THEN** 建筑数量从 16 增加到 24，均匀分布在道路两侧 120m 范围内

### Requirement: 视角限制
系统 SHALL 提供更宽松的 OrbitControls 限制以适应城市道路场景。

#### Scenario: 缩放距离
- **WHEN** 用户缩放视角
- **THEN** maxDistance 从 5.6 放宽到 14，允许拉远观察完整道路

#### Scenario: 俯角限制
- **WHEN** 用户调整视角
- **THEN** maxPolarAngle 从 0.46π 放宽到 0.48π

### Requirement: 建筑细节
系统 SHALL 生成立体感更强的建筑，不再是纯方盒子。

#### Scenario: 建筑结构
- **WHEN** 场景渲染
- **THEN** 每栋建筑由基座层（较宽）+ 塔楼层（收窄）+ 屋顶设备层组成，产生体量变化

#### Scenario: 窗户外立面
- **WHEN** 场景渲染
- **THEN** 建筑正立面（面向道路一侧）有内凹窗户阵列，非纯平面贴线
