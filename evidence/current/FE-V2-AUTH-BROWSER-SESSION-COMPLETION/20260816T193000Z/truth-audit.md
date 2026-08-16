# Auth truth audit

## Accepted contract reconciled

- Login: `POST /api/v1/auth/login`.
- Response: backend envelope containing `access_token`, `token_type`, and
  `user`.
- Current identity: `GET /api/v1/auth/me`.
- Logout/revocation: `POST /api/v1/auth/logout`.
- Browser storage: existing `aegisdrive_3d_token` localStorage key.
- Protected transport: central V2 API client adds `Authorization: Bearer`.
- Console authorization: backend remains the authority for `governance:read`.

## Implemented boundary

`LoginPage -> auth API contract -> V2ApiClient -> authSession -> router` is now
the only V2 login path. The login call skips a stale browser token, writes a
token only after an accepted response, and does not log credentials.

401 clears the session and routes to login with an internal return path. 403
keeps the authenticated session and surfaces `Permission Denied`; it never
creates or adds `governance:read`.

Fixture query state is presentation-only and is evaluated after route
protection. It is not a token source or an API failure fallback.

## Scope audit

V1 paths changed: 0

Backend code changed: 0

RBAC changed: 0

Database or migrations changed: 0

Protocol/API contract changed: 0

KERI changed: 0
