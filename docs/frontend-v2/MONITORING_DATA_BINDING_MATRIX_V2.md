# Monitoring 数据绑定矩阵

| UI surface | accepted read entry | rendered truth |
| --- | --- | --- |
| Runtime service matrix | `GET /api/v1/runtime/matrix` | service probe status, latency, stale flag, source, last checked time |
| Fleet runtime snapshot | `GET /api/v1/fleet/status` | vehicle / gateway counts and backend operational status |
| Topology facts | `GET /api/v1/fleet/topology` | returned node and edge counts plus returned links only |
| History / time series | no accepted history endpoint in this stage | no chart is drawn; current snapshot is labeled |

All values go through typed parser → monitoring adapter → view model → UI. A
missing endpoint produces `UNAVAILABLE`; an empty successful response produces
an explicit empty state. `PASS`, `OK`, `PARTIAL`, `FAIL`, `SKIPPED`, `STALE`,
and `UNKNOWN` remain distinguishable. No frontend health score is computed.

`?fixture=1` is a development-only browser QA path and never a production
fallback.
