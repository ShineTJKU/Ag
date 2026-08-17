# M4 Truth Audit

- No historical chart or synthetic series was added because no accepted time-series endpoint was found for this stage.
- Latency bars are normalized only against the returned current snapshot rows; they are not a health score or trend.
- Topology uses only returned nodes and edges. No coordinates, random nodes, or inferred links are present.
- Fleet counts are displayed from the fleet status response; no frontend totals are reconstructed from partial rows.
- Fixture activation is guarded by `import.meta.env.DEV && ?fixture=1`; production API failure remains unavailable.
