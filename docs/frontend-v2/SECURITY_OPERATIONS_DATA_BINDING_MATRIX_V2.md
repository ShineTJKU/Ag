# Security Operations 数据绑定矩阵

| UI surface | accepted read entry | truth boundary |
| --- | --- | --- |
| Security event queue | `GET /api/v1/fleet/security-stream` | recent backend event, vehicle/gateway IDs, result, risk level, timestamp |
| Selected event | same stream row | returned event facts only; no incident reconstruction |
| Incident ledger | no accepted incident list/detail contract | `NOT_AVAILABLE` |
| Threat map / risk score | no accepted coordinates or score contract | not rendered |
| Response actions | no accepted security mutation contract in M5 | disabled `READ_ONLY` |

The stream parser preserves backend `risk_level` and `result`. The page does
not convert an event into an incident, score, containment outcome, or response
action. `?fixture=1` is development-only QA data and cannot activate in
production or after a real API failure.
