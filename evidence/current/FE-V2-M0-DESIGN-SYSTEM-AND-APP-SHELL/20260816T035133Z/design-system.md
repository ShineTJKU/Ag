# Design-system evidence

- tokens: `apps/console-web-v2/src/styles/tokens.css`
- global treatment: `apps/console-web-v2/src/styles/global.css`
- typography: Inter UI + JetBrains Mono numeric/identity companion
- surfaces: dark navy/black, thin borders, restrained panel depth
- accents: cyan / blue / teal with semantic success, warning, danger, info,
  unknown, and simulation tones
- layout: expanded/collapsed sidebar, sticky topbar, 12-column overview,
  workspace split, responsive 2-column and 1-column breakpoints
- truth states: availability, freshness, authority, and data origin are typed
  in `src/contracts/truth.ts` and mapped in `src/semantics/truth.ts`
- icon system: local SVG path map in `src/components/common/AppIcon.vue`
- M1 boundary: `GlobePanel` states `3D Globe available in M1`; no WebGL or
  fake nodes are shipped in M0
