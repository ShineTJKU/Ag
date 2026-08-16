# Browser QA — Console V2 auth completion

Environment: Browser/IAB through the in-app browser binding. A temporary
development origin on port 5175 was used so the check did not inherit a prior
authenticated browser tab. No approved operator credential was used.

## Checks

| Check | Result | Observation |
| --- | --- | --- |
| Protected route | PASS | `/vehicles?fixture=1` redirected to `/login?redirect=/vehicles?fixture=1`. |
| Login surface | PASS | AegisDrive identity, username, password, loading-capable sign-in form, and safe session note rendered. |
| Return target | PASS | Redirect query preserved the intended `/vehicles?fixture=1` route. Unit coverage also verifies `/tasks/operation-7` restoration when a session exists. |
| Backend rejection | PASS | A non-provisioned test submission produced the neutral backend-unavailable message; no stack trace, JWT, or secret was shown. |
| Fixture isolation | PASS | The fixture query did not bypass the route guard and did not render fixture records without a token. |
| Token creation on failure | PASS | No successful login transition occurred; unit coverage verifies rejected login leaves `aegisdrive_3d_token` absent. |
| Visual health | PASS | No framework error overlay; login form and error alert were visible and readable. |

Screenshot: `browser/login-invalid-backend-unavailable.png`.

The backend was unavailable during this browser run, so a real 401 response and
an authenticated operator session were not claimed from browser QA. 401/403
classification and central auth events are covered by the frontend unit tests.
