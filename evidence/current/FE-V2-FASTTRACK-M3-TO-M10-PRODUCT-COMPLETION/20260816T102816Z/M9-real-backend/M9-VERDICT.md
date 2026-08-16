# M9 verdict

## BLOCKED

The accepted local Cloud API is running and the public Chain / Network read
surface passed real browser E2E. The protected product surfaces returned
`401 Unauthorized` because this task has no available operator session or
authorized credential to use for the required full-site authenticated flow.

This is an external authentication-state blocker, not a fixture or frontend
truth failure. M9 cannot be marked PASS because its gate requires all seven
primary pages to pass real-backend E2E with no fixture fallback, plus the
authenticated Vehicle360, Tasks, Monitoring, Security, and Evidence paths.

Implemented and verified before the block:

- Vite development proxy for `/api/*` and `/console/*` to the local Cloud API;
- CPDL client routed to the real `/console/*` namespace;
- browser-safe bound `fetch` invocation;
- shared bearer-token forwarding from the existing console session key;
- traceability matrix and no-data/401 browser evidence.

Required next external condition: provide or establish an authorized local
operator browser session, then rerun M9 without `?fixture=1`. No backend,
V1, protocol, or security contract was changed to bypass this boundary.
