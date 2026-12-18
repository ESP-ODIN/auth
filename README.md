# auth

### Prerequisites
- **Go** (version 1.22 or later required for standard `net/http` method-based routing):
  - **Linux (Ubuntu/Debian):**
    ```bash
    sudo apt update && sudo apt install -y golang-go
    ```
  - **Windows (PowerShell / Winget):**
    ```powershell
    winget install GoLang.Go
    ```
  - **macOS (Homebrew):**
    ```bash
    brew install go
    ```
- **VS Code** with the official **Go** extension (by *Go Team at Google*)
- **Make** (optional, for running Makefile targets):
  - **Windows (PowerShell / Winget):**
    ```powershell
    winget install GnuWin32.Make
    ```
    *(Alternatively via Chocolatey: `choco install make`)*
  - **macOS:** Check with `make --version`. If missing, run:
    ```bash
    xcode-select --install
    ```
  - **Linux (Ubuntu/Debian):**
    ```bash
    sudo apt install -y make
    ```

---

### Environment Setup

1. At the root of the project, duplicate the exemple file to create your local `.env` file:
   ```bash
   cp .env.exemple .env
   ```

## Docker

A development `Dockerfile` runs the API with hot-reload (via [air](https://github.com/air-verse/air)),
meant to be plugged as-is into the project's docker-compose. Fill in `DATABASE_URL` in `.env` first
(see `.env.exemple`).

Build the image:

```sh
make docker-build
```

Run it locally with hot-reload (mounts the source code and exposes the app on the host port set by
`PORT` in `.env`, `8091` by default):

```sh
make docker-dev
```

Then check it with `curl http://127.0.0.1:8091/.well-known/jwks.json`. Editing any `.go` file rebuilds and restarts
the server automatically inside the container. The container itself always listens on `0.0.0.0:8080`
(overridden from `.env`'s `HTTP_ADDR` by the `docker-dev` target); only the host-side port, read from
`PORT` in `.env`, changes.

## JWT RS256 configuration

Auth signs access tokens using a single RSA private key loaded once at startup,
before connecting to PostgreSQL. The existing `id` (Auth USER.id) and `email`
claims are preserved. The access token lifetime is set by `ACCESS_TOKEN_TTL`
(it used to be a fixed 24 hours). Tokens also include `iss`, `aud`,
`iat`, `exp` and a configurable `kid` header. There is no `sub` substitution.
The register response remains `{ "message": "...", "data": { "user": {...}, "token": "..." } }`.

Required environment variables, in addition to `DATABASE_URL`:

| Variable | Meaning | Local example |
| --- | --- | --- |
| `JWT_PRIVATE_KEY_PATH` | Unencrypted PKCS#1 or PKCS#8 RSA PEM, at least 2048 bits | `secrets/jwt-private.pem` |
| `JWT_KEY_ID` | Unique identifier of the signing key | `odin-dev-1` |
| `JWT_ISSUER` | Exact issuer consumers must trust | `http://localhost:8080` |
| `JWT_AUDIENCE` | One logical API audience consumers must require | `odin-api` |
| `ACCESS_TOKEN_TTL` | Lifetime of the access token (JWT), as a Go duration | `15m` |
| `REFRESH_TOKEN_TTL` | Lifetime of a refresh token, as a Go duration | `24h` |

Both durations use the Go format (`30s`, `15m`, `24h`, `168h`; there is no day
unit) and must be strictly positive. The API refuses to start if one of them is
missing or invalid.

`odin-api` represents the ODIN APIs collectively for this configuration. It does
not grant business permissions. Consumers must validate the signature with an
explicit RS256 allowlist, issuer, audience and expiration before using `id`.
`JWT_SECRET_KEY` is no longer used; old HS256 tokens will not validate against
the new JWKS. Users will need a newly issued token during this migration.

Generate a development key pair with OpenSSL (run only when provisioning a new
key; do not overwrite an active key):

```powershell
New-Item -ItemType Directory -Force secrets
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:3072 -out secrets/jwt-private.pem
openssl pkey -in secrets/jwt-private.pem -pubout -out secrets/jwt-public.pem
Copy-Item .env.example .env
```

Fill `.env` using the examples above and your database settings. The public PEM
is optional: Auth derives JWKS from the private key, never reads a separate
public key file, and never sends private RSA parameters through the endpoint.
`secrets/`, `*.pem` and `*.key` are excluded from Git and Docker build context.
Keep private keys at these excluded paths and restrict their filesystem access.
For deployment, mount the key read-only, e.g. at `/run/secrets/jwt-private.pem`,
and configure that path. Never bake it into the image or mount it in consumers.
The existing `make docker-dev` mounts the workspace into `/app`, so the relative
development path also works there. Use HTTPS for deployed APIs.

Public endpoint: `GET /.well-known/jwks.json`. Its response has one `keys` entry
with exactly `kty`, `use`, `alg`, `kid`, `n`, and `e`. The RSA modulus and exponent
use unsigned base64url encoding without padding. The current implementation
publishes the active key only; overlapping key rotation is future work. Replacing
the active key immediately removes the old verification key from this endpoint.

## API Routes

See [ROUTES.md](ROUTES.md) for the full list of endpoints, request/response formats and status codes.

The routes are also available in Swagger UI at `/swagger/index.html` when the server is running.

## SMTP configuration

The forgot-password flow sends a reset link by email via SMTP. Add the following to your `.env`:

| Variable | Meaning | Local example |
| --- | --- | --- |
| `FRONTEND_URL` | Base URL of the frontend app (used to build the reset link) | `http://localhost:3000` |
| `SMTP_HOST` | SMTP server hostname | `sandbox.smtp.mailtrap.io` |
| `SMTP_PORT` | SMTP server port | `587` |
| `SMTP_USER` | SMTP username (optional for local/unauthenticated servers) | *(from your provider)* |
| `SMTP_PASSWORD` | SMTP password (optional for local/unauthenticated servers) | *(from your provider)* |
| `SMTP_FROM` | Sender address for outgoing emails | `noreply@odin.local` |

### Outils recommandés

- **Développement local** : [Mailtrap](https://mailtrap.io) (gratuit) — intercepte les emails dans une boîte de réception web sans jamais les envoyer réellement. Idéal pour tester le flow forgot-password sans risque d'envoyer des mails à de vrais utilisateurs. Il suffit de créer un compte, copier les identifiants SMTP dans le `.env`, et vérifier la boîte Mailtrap après un appel à `POST /api/v1/auth/forgot-password`.
- **Production** : [Resend](https://resend.com) ou [AWS SES](https://aws.amazon.com/ses/) sont de bonnes options selon l'infrastructure choisie. Le choix se fera plus tard — l'envoi est derrière une interface, donc le changement de fournisseur ne touche pas la logique métier.

## Register endpoint

`POST /api/v1/auth/register` creates a user and returns a signed JWT.
The full contract is also available in Swagger (`make swagger`, files in `docs/`).

Request body (all fields are required):

```json
{
  "email": "jane.doe@example.com",
  "password": "Str0ngPassw0rd!",
  "username": "janedoe",
  "first_name": "Jane",
  "last_name": "Doe",
  "date_of_birth": "1990-01-31"
}
```

| Field | Rules |
| --- | --- |
| `email` | Valid email address. Unique, case-insensitive. |
| `password` | 8 to 72 characters; must not exceed 72 bytes (bcrypt limit). Stored as a bcrypt hash. |
| `username` | 3 to 50 characters. Unique, case-insensitive (`Jane` and `jane` are the same username). |
| `first_name` | First name, 3 to 100 characters. |
| `last_name` | Last name, 2 to 100 characters. |
| `date_of_birth` | Format `YYYY-MM-DD`. The user must be at least 18 years old on the registration date. |

Email and username are stored as typed; uniqueness checks compare `LOWER(...)` values.

Responses:

| Status | When |
| --- | --- |
| `201 Created` | User registered. Body: `{ "message": "...", "data": { "user": {...}, "token": "..." } }` |
| `400 Bad Request` | Invalid fields (names listed in message), wrong date format, user under 18, or password exceeds 72 bytes. |
| `409 Conflict` | Email or username already used. |
| `500 Internal Server Error` | Unexpected error (database, hashing, signing). The detailed error is logged server-side only. |

Example `201` response body. Keys use snake_case, like the request. The password,
even hashed, is never returned:

```json
{
  "message": "user registered successfully",
  "data": {
    "user": {
      "id": "3f6c1c1e-8a52-4a8e-9a6b-2f1f0f6a9b10",
      "email": "jane.doe@example.com",
      "username": "janedoe",
      "first_name": "Jane",
      "last_name": "Doe",
      "date_of_birth": "1990-01-31",
      "role_id": 1,
      "is_active": true,
      "created_at": "2026-11-06T16:10:00Z",
      "updated_at": "2026-11-06T16:10:00Z"
    },
    "token": "<JWT>"
  }
}
```

Database requirements: the `public.user` table needs the `username`, `first_name`,
`last_name` and `date_of_birth` columns, with unique indexes on `LOWER(username)`
and `LOWER(email)`.

## Login and refresh tokens

`POST /api/v1/auth/login` accepts `{ "email", "password" }` and returns `200` with
a short-lived access token (JWT) and a refresh token:

```json
{
  "message": "user logged in successfully",
  "data": {
    "user": { "id": "3f6c1c1e-8a52-4a8e-9a6b-2f1f0f6a9b10", "email": "jane.doe@example.com" },
    "access_token": "<JWT>",
    "refresh_token": "<opaque token>"
  }
}
```

Breaking change: the login response key `token` is now `access_token`. The
register response is unchanged (`token`, no refresh token).

The refresh token is not a JWT. It is 32 random bytes (`crypto/rand`) encoded in
base64url, valid for `REFRESH_TOKEN_TTL`. Only its SHA-256 hash is stored, in the
`refresh_tokens` table; the token itself is returned once and never persisted.

`POST /api/v1/auth/refresh` (public, rate limited) exchanges a refresh token for
a new pair:

```json
{ "refresh_token": "<opaque token>" }
```

| Status | When |
| --- | --- |
| `200 OK` | Body: `{ "message": "...", "data": { "access_token": "<JWT>", "refresh_token": "<new opaque token>" } }` |
| `400 Bad Request` | Missing or empty `refresh_token`, or invalid JSON. |
| `401 Unauthorized` | `invalid refresh token`: unknown, expired or revoked token, or a deleted or inactive user. The reason is never disclosed. |
| `500 Internal Server Error` | Unexpected error. The detailed error is logged server-side only. |

Rotation: every successful call revokes the refresh token that was sent and
returns a new one, valid for a full `REFRESH_TOKEN_TTL` from that moment. The
old token no longer works.

Theft detection: presenting an already revoked refresh token revokes every
active refresh token of that user, on all devices, and returns `401`. The user
must log in again. Two simultaneous calls with the same token count as a reuse.

### Database migration

The `refresh_tokens` table is created by `migrate/sql/001_create_refresh_tokens.sql`.
There is no migration runner yet, so apply it manually before starting the API:

```sh
psql "$DATABASE_URL" -f migrate/sql/001_create_refresh_tokens.sql
```

## Tests

```powershell
gofmt -w cmd config db internal migrate
go mod tidy
go test ./...
go vet ./...
```

Tests generate ephemeral keys and use a mock repository; no PostgreSQL or real
private key is required. They cover RS256, claims, the configured access token
lifetime, `kid`, wrong-key rejection, algorithm restrictions, key loading and
verification using the public key reconstructed from the HTTP JWKS response.
They also cover refresh token generation and hashing, the refresh token issued
at login, rotation, reuse detection and the generic `401` of the refresh endpoint.

## CI/CD

Chaque pull request est vérifiée automatiquement par GitHub Actions
(`.github/workflows/ci.yml`) :

- **lint** : `golangci-lint` (config commune à tous les repos Go dans `.golangci.yml`) ;
- **test** : `go build`, `go vet` et tous les tests unitaires (`go test -race`) ;
- **docker** : construction de l'image Docker, qui relance elle-même les tests.

Le merge dans `main` n'est possible que si ces checks sont verts. Les tests tournent
aussi à chaque `docker build` / `docker compose up --build` : une image ne se construit
pas si un test échoue (`--build-arg SKIP_TESTS=true` pour passer outre en debug).

En local : `make lint`, `make test`, et `make hooks` (une fois) pour que chaque
`git push` lance les mêmes contrôles. Tout est détaillé dans
[docs/PIPELINE.md](docs/PIPELINE.md).

## Manual registration and JWKS check

Three authentication endpoints are available: `POST /api/v1/auth/register`,
`POST /api/v1/auth/login` and `POST /api/v1/auth/refresh`. Login accepts
`{ "email", "password" }` and returns `200` with
`{ "message", "data": { "user", "access_token", "refresh_token" } }`. The user payload is the
public profile and does not include the password. Unknown email, wrong
password and deactivated account (`is_active = false`) all return `401` with
`invalid credentials`. A login password outside
8 to 72 characters, or exceeding 72 bytes, returns `400`. A running PostgreSQL database with the existing
schema, the `refresh_tokens` table and role ID 1 is required for registration and login. The check below
uses the register endpoint, which also issues a JWT.

Start `go run ./cmd/api`, then in another PowerShell terminal:

```powershell
$base = 'http://127.0.0.1:8080' # use port 8091 with make docker-dev
$email = 'rsa-' + [guid]::NewGuid().ToString('N') + '@example.com'
$username = 'rsa' + [guid]::NewGuid().ToString('N').Substring(0, 12)
$body = @{
    email         = $email
    password      = 'Local-test-password-123!'
    username      = $username
    first_name    = 'Jane'
    last_name     = 'Doe'
    date_of_birth = '1990-01-31'
} | ConvertTo-Json
$result = Invoke-RestMethod -Method Post -Uri "$base/api/v1/auth/register" -ContentType 'application/json' -Body $body
$jwks = Invoke-RestMethod -Uri "$base/.well-known/jwks.json"
$jwks | ConvertTo-Json -Depth 5

function Read-JWTPart([string]$part) {
    $encoded = $part.Replace('-', '+').Replace('_', '/')
    $encoded = $encoded.PadRight($encoded.Length + ((4 - $encoded.Length % 4) % 4), '=')
    [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($encoded)) | ConvertFrom-Json
}
$parts = $result.data.token.Split('.')
$header = Read-JWTPart $parts[0]
$claims = Read-JWTPart $parts[1]
$header | ConvertTo-Json
$claims | ConvertTo-Json
if ($header.alg -ne 'RS256' -or $header.kid -ne $jwks.keys[0].kid) { throw 'Algorithm/kid mismatch' }
if ($claims.id -ne $result.data.user.id -or $claims.email -ne $email) { throw 'Identity mismatch' }
```

This last snippet inspects the JWT; decoding alone does not verify its signature.
To exercise actual signature validation using a JWKS response without a database:

```powershell
go test ./cmd/api -run TestJWKSVerifiesIssuedToken -v
go test ./internal/utils -run TestGenerateJWT -v
```
