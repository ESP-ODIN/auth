# API Routes

All routes are prefixed with `/api/v1/auth` and protected by a global rate limiter (1 req/s, burst of 5).

Swagger UI is available at `/swagger/index.html` when the server is running.

---

## POST /api/v1/auth/register

Create a new user account and return a signed JWT.

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `email` | string | Required. Valid email, unique (case-insensitive). |
| `password` | string | Required. 8–72 characters; must not exceed 72 bytes (bcrypt limit). Stored as bcrypt hash. |
| `username` | string | Required. 3–50 characters. Unique (case-insensitive). |
| `first_name` | string | Required. 3–100 characters. |
| `last_name` | string | Required. 2–100 characters. |
| `date_of_birth` | string | Required. Format `YYYY-MM-DD`. Must be at least 18 years old. |

**Responses:**

| Status | Description |
| --- | --- |
| `201 Created` | `{ "message": "...", "data": { "user": {...}, "token": "..." } }` |
| `400 Bad Request` | Invalid fields (names listed in message), wrong date format, user under 18, or password exceeds 72 bytes. |
| `409 Conflict` | Email or username already exists. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## POST /api/v1/auth/login

Authenticate a user and return a signed JWT.

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `email` | string | Required. Valid email. |
| `password` | string | Required. 8–72 characters; must not exceed 72 bytes (bcrypt limit). |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | `{ "message": "...", "data": { "user": {...}, "access_token": "...", "refresh_token": "..." } }` |
| `400 Bad Request` | Invalid request body (generic message). Returned for validation errors or password exceeding 72 bytes. |
| `401 Unauthorized` | Invalid credentials (same message for unknown email, wrong password, or inactive account). |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## GET /api/v1/auth/availability

Check whether an email and/or username is available for registration. Only the requested fields are returned in the response.

**Query parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `email` | string | Optional. Valid email format. Normalized to lowercase before lookup. |
| `username` | string | Optional. 3–50 characters. Case-insensitive lookup. |

At least one parameter must be provided.

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | `{ "message": "...", "data": { "email_available": true, "username_available": false } }` — only the requested fields are present. |
| `400 Bad Request` | No parameter provided, invalid email format, or username outside 3–50 characters. |
| `429 Too Many Requests` | Rate limit exceeded. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

**Notes:**
- This route is rate-limited (same as `/register`) because it allows probing whether an email has an account.
- The email is normalized to lowercase and the username lookup is case-insensitive, matching `/register` behavior.

---

## POST /api/v1/auth/forgot-password

Request a password reset link. An email with a reset token is sent if the account exists and is active.

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `email` | string | Required. Valid email. |

**Responses:**

| Status | Description |
| --- | --- |
| `202 Accepted` | `{ "message": "if this email is registered, a reset link has been sent" }` — always returned regardless of whether the email exists, to prevent user enumeration. |
| `400 Bad Request` | Missing or invalid email field. |

**Notes:**
- The reset token expires after 1 hour.
- Response time is kept constant to prevent timing-based enumeration.
- Requires SMTP configuration (see [README.md](README.md#smtp-configuration)).

---

## POST /api/v1/auth/reset-password

Validate a reset token and set a new password.

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `token` | string | Required. The token received in the reset email. |
| `new_password` | string | Required. 8–72 characters. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | `{ "message": "password reset successfully" }` |
| `400 Bad Request` | Token is invalid, expired, or already used (generic message: `"invalid or expired token"`). |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

**Notes:**
- The token is single-use. Once consumed, all other pending reset tokens for the same user are also invalidated.
- Tokens are stored as SHA-256 hashes in the database (never in plaintext).

---

## PATCH /api/v1/auth/password (authenticated)

Change the authenticated user's password. Requires a valid Bearer JWT in the `Authorization` header.

**Request headers:**

| Header | Value |
| --- | --- |
| `Authorization` | `Bearer <access_token>` |

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `current_password` | string | Required. The user's current password. |
| `new_password` | string | Required. 8–72 characters. Must be different from the current password. |

**Responses:**

| Status | Description |
| --- | --- |
| `204 No Content` | Password changed successfully. All refresh tokens are revoked (the user must log in again on all devices). |
| `400 Bad Request` | Validation error or new password is the same as the current one. |
| `401 Unauthorized` | Missing/invalid JWT, or wrong current password. |
| `429 Too Many Requests` | Rate limit exceeded. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## POST /api/v1/auth/logout (authenticated)

Revoke a refresh token to log out. The access token (JWT) remains valid until it expires, as JWTs are stateless.

**Request headers:**

| Header | Value |
| --- | --- |
| `Authorization` | `Bearer <access_token>` |

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `refresh_token` | string | Required. The refresh token to revoke. |

**Query parameters:**

| Param | Type | Description |
| --- | --- | --- |
| `all` | bool | Optional. If `true`, revoke all refresh tokens for the user (logout from all devices). |

**Responses:**

| Status | Description |
| --- | --- |
| `204 No Content` | Always returned, even if the token is unknown (prevents information leakage). |
| `400 Bad Request` | Missing or invalid body. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `429 Too Many Requests` | Rate limit exceeded. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

**Notes:**
- The refresh token is hashed (SHA-256) before lookup. Only tokens belonging to the authenticated user are revoked.
- The access token is not invalidated: it remains usable until its natural expiration. Clients should discard it locally.
- With `?all=true`, all active refresh tokens for the user are revoked regardless of the token sent in the body.

---

## PATCH /api/v1/auth/email (authenticated)

Request an email address change. The current account email is not modified at this step — it changes only when the confirmation link is visited (see POST /api/v1/auth/email/confirm).

**Request headers:**

| Header | Value |
| --- | --- |
| `Authorization` | `Bearer <access_token>` |

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `new_email` | string | Required. Valid email format. Normalized to lowercase. |
| `password` | string | Required. 8–72 characters. The user's current password. |

**Responses:**

| Status | Description |
| --- | --- |
| `202 Accepted` | `{ "message": "confirmation email sent to the new address" }` |
| `400 Bad Request` | Missing or invalid field. |
| `401 Unauthorized` | Missing/invalid JWT, or wrong password. |
| `409 Conflict` | The new email is already taken. |
| `429 Too Many Requests` | Rate limit exceeded. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

**Notes:**
- A random token (32 bytes) is generated and its SHA-256 hash is stored in `email_change_token`. The raw token is sent via email to the new address.
- The token expires after 30 minutes.
- The access token (JWT) is not affected by this request.
- Rate-limited like `/forgot-password`.

---

## POST /api/v1/auth/email/confirm

Confirm an email address change using the token sent to the new address. This is the second step after `PATCH /api/v1/auth/email`.

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `token` | string | Required. The token received in the confirmation email. |

**Responses:**

| Status | Description |
| --- | --- |
| `204 No Content` | Email updated successfully. All refresh tokens are revoked (the user must log in again on all devices). |
| `400 Bad Request` | Token is invalid, expired, or already used (generic message: `"invalid or expired token"`). |
| `409 Conflict` | The new email has been taken since the change was requested. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

**Notes:**

- The token is single-use. Once consumed, all other pending email change tokens for the same user are also invalidated.
- Tokens are stored as SHA-256 hashes in the database (never in plaintext).
- The email availability is re-checked at confirmation time to guard against race conditions.
- All refresh tokens for the user are revoked (same behaviour as `PATCH /api/v1/auth/password`).
- No authentication required — the token itself proves ownership of the new email address.
- Rate-limited like `/reset-password`.

---

## DELETE /api/v1/auth/account (authenticated)

Permanently delete the authenticated user's account. Upstream services (marketplace and social) are notified before the deletion. If either is unreachable, the account is not deleted and the response is 502.

**Request headers:**

| Header | Value |
| --- | --- |
| `Authorization` | `Bearer <access_token>` |

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `password` | string | Required. 8–72 characters. Confirmation of the user's current password. |
| `delete_agents` | bool | Required if the user has published agents. `true` to soft-delete agents, `false` to leave them available (creator shown as "Compte supprimé"). |

**Responses:**

| Status | Description |
| --- | --- |
| `204 No Content` | Account deleted successfully. |
| `400 Bad Request` | Missing or invalid field. |
| `401 Unauthorized` | Missing/invalid JWT, or wrong password. |
| `429 Too Many Requests` | Rate limit exceeded. |
| `502 Bad Gateway` | Marketplace or social service unreachable. The account is not deleted; the user can retry. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

**Notes:**
- **Order**: marketplace and social are called first (via internal routes with `X-Service-Key`). The user is deleted from the database only after both succeed.
- **Cascading**: `refresh_tokens`, `password_reset_token`, and `email_change_token` rows are deleted automatically via `ON DELETE CASCADE`.
- Internal routes (`/internal/...`) are authenticated by a shared service key (`X-Service-Key` header), not the user's JWT, and must not be exposed publicly.
- Internal routes must be idempotent, so a retried call after a partial failure is safe.
- Rate-limited like `/login`.

---

## GET /.well-known/jwks.json

Returns the public RSA key used to verify JWTs issued by this service.

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | `{ "keys": [{ "kty", "use", "alg", "kid", "n", "e" }] }` |

No authentication or rate limiting.
