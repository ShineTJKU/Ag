# Console V2 browser authentication

Status: implemented as `FE-V2-AUTH-BROWSER-SESSION-COMPLETION` frontend scope.

## Accepted backend contract

Console V2 uses the existing Cloud API authentication flow. No second token
mechanism, local JWT issuer, or frontend authorization source is introduced.

| Concern | Contract |
| --- | --- |
| Login | `POST /api/v1/auth/login` |
| Request | `{ "username": string, "password": string }` |
| Success data | `{ access_token: string, token_type: "bearer", user: AuthUser }` in the accepted API envelope |
| Current user | `GET /api/v1/auth/me` |
| Logout | `POST /api/v1/auth/logout` when a token is present |
| Session type | Backend-issued JWT |
| Current lifetime | Backend-verified 24 hours |
| Browser transport | `Authorization: Bearer <access_token>` |
| Console authorization | Backend `/console/*` requires `governance:read` |

## Request flow

```text
LoginPage
  -> src/api/auth.ts
  -> V2ApiClient
  -> POST /api/v1/auth/login
  -> authSession
  -> router.replace(returned internal route)
```

Protected product routes are marked with `meta.requiresAuth`:

```text
/overview
/vehicles
/vehicles/:vehicleId
/tasks
/tasks/:operationId
/monitoring
/security
/evidence
/chain
```

Without the existing browser session key, the router sends the user to
`/login?redirect=<internal route>`. A successful login returns to that route;
otherwise it returns to `/overview`. Return targets must be same-origin paths
starting with `/`; external URLs and protocol-relative paths are rejected.

## Session source and storage

The only production session source is `access_token` returned by the accepted
backend login response. The existing browser storage contract is reused:

```text
localStorage["aegisdrive_3d_token"]
```

The token is written only after a structurally valid backend response and is
never decoded, fabricated, placed in a URL, printed, or included in evidence.
The authenticated user is held in memory from the login response and may be
refreshed from `/api/v1/auth/me`; user identity is not invented when unavailable.

This preserves the existing Console V1/V2 browser contract and its 24-hour
backend lifetime. The trade-off is that `localStorage` is readable by code in
the same origin; changing that contract to an HttpOnly cookie would require a
backend transport change and is outside this task.

## Header attachment

`V2ApiClient` is the sole request boundary. When the shared token exists, it
adds:

```text
Authorization: Bearer <backend-issued-token>
```

Page components never construct authorization headers. The public login call
explicitly skips a stale token, while logout retains the token long enough for
the accepted revocation endpoint and then clears local state.

## 401, 403, and expiry

- `401` means unauthenticated or invalid/expired/revoked session. The central
  auth event clears the browser token and in-memory identity, then routes to
  `/login` while preserving the current route. It is never converted into an
  empty dataset, unavailable business success, or fixture activation.
- `403` means authenticated but not authorized. The session remains intact;
  the shell shows `Permission Denied` and does not fabricate `governance:read`.
- Expiry is not calculated manually in the frontend. The backend remains the
  authority; a protected request that returns `401` performs invalidation.
- A network or `5xx` failure does not prove that a previously backend-issued
  token is invalid. The product surface remains truthful about unavailable
  data until a real authentication response is received.

## Logout

Topbar `Sign out` calls the accepted `/api/v1/auth/logout` endpoint when
possible. Regardless of revoke response, the frontend clears
`aegisdrive_3d_token`, in-memory identity, and permission banner state, then
navigates to `/login`.

## Fixture isolation

`?fixture=1` remains development-only presentation data for browser QA. It is
not consulted by the router guard, cannot establish a token, cannot create an
operator identity, and is never activated as a fallback after an API `401` or
other failure. Production builds do not enable fixture branches.

## Security boundary

Console V2 does not contain a hardcoded JWT, password, default admin login,
fabricated claim, frontend-created permission, URL token, or credential/token
logging. The backend remains the sole issuer and authority for identity and
permissions.
