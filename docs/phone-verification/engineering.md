# Phone verification: engineering

> **Status: NORMATIVE** · Scope: phone-number verification · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Verification sessions gate account registration. The session engine generates cryptographically random codes, delivers them through a pluggable transport and validates submissions with a constant-time comparison.

The REST and gRPC calls are in [api.md](api.md).

**Packages**: `pkg/verification/` (types, stores, transports, errors) and `pkg/registration/core/` (the `Service` engine). With `verification.remoteAddr` set, signald talks to the `registration-service` binary instead of running the engine in process (see [../architecture/decisions/0004-verification-transport-abstraction.md](../architecture/decisions/0004-verification-transport-abstraction.md)).

## VerificationTransport Interface

```go
type VerificationTransport interface {
    SendCode(ctx context.Context, destination string, code string, opts ...SendOption) error
    Name() string
}
```

Implementations in the tree:

| Transport | Package | Selectable through the factory |
|---|---|---|
| Stub | `pkg/verification` (`StubTransport`) | Yes: `verification.transport: stub`, also the default when empty |
| Twilio Verify | `pkg/verification/twilio` | Yes: `verification.transport: twilio` |
| SMTP (build tag `smtp`) | `pkg/verification/smtp` | No. See [SMTP gateway transport](#smtp-gateway-transport). |
| AWS SES | `pkg/verification/ses` | No |

`pkg/verification/factory.Build` is the single place that maps `verification.transport` to a transport; any other value, including `smtp`, returns an invalid-argument error. The stub logs the code and a redacted destination instead of delivering it, and the production config gate rejects it. `RouterTransport` (`pkg/verification/router.go`) dispatches to an SMS or an email transport by destination channel; it is a building block and is not wired into the factory.

`SendOption` is a functional option. One option exists: `WithCarrier(carrier string)`, which names the mobile carrier for SMS gateway routing.

## Service (`pkg/registration/core`)

```go
svc := core.NewService(store, transport, core.Config{ /* zero values get defaults */ })
defer svc.Shutdown()
```

`NewService` starts a background goroutine that calls `store.DeleteExpired` every `CleanupInterval`; `Shutdown` stops it and is safe to call more than once.

| `Config` field | Default |
|---|---|
| `CodeLength` | 6 digits |
| `CodeTTL` | 5 minutes |
| `MaxAttempts` | 3 |
| `MaxSessions` | 10,000 |
| `SessionTTL` | 10 minutes |
| `CleanupInterval` | 60 seconds |
| `RequestCodeCooldowns` | 0, 1 min, 5 min, 30 min, 60 min; the wait after the first send is 1 min |
| `FixedCode` | empty (random codes); for integration tests with the stub transport only |

### Flow

**1. CreateSession(ctx, number)** returns `*SessionLimitExceededError` when the store already holds `MaxSessions` sessions. Otherwise it creates a session with a random UUID and `AllowedToRequestCode: true`. `ExpiresAt` is `now + SessionTTL`.

**2. SendCode(ctx, sessionID)** checks, in order:

1. Session expiry: `*SessionExpiredError`.
2. Already verified: `*SessionAlreadyVerifiedError`. This precedes the cooldown check, so a client that just verified is not told to wait.
3. Cooldown: `*RequestCodeRateLimitedError` (carrying `RetryAfter`) while `NextCodeRequestAt` is in the future.

It then generates the code, stores it on the session, resets `ExpiresAt` to `now + CodeTTL`, sets `AllowedToRequestCode` to false, increments `CodeRequests` and sets `NextCodeRequestAt` from the cooldown schedule (indexed by `CodeRequests`, clamped to the last entry; an empty schedule disables the cooldown). The session is persisted before the transport is called. A transport failure is returned as `*TransportError`.

**3. SubmitCode(ctx, sessionID, code)** checks, in order:

1. Session expiry: `*SessionExpiredError`.
2. Empty stored code: `*CodeExpiredError`.
3. `Attempts >= MaxAttempts`: `*MaxAttemptsExceededError`.
4. `Attempts` is incremented, then the code is compared with `crypto/subtle.ConstantTimeCompare`; a mismatch persists the new count and returns `*InvalidCodeError`.

On success the session is marked `Verified: true` and the code is cleared.

**GetSession(ctx, sessionID)** returns the session, or `*SessionExpiredError` when it has expired.

## Session Lifecycle

```
Created                       Code Sent                     Submitted
  AllowedToRequestCode=true     AllowedToRequestCode=false    Verified=true
  Verified=false                ExpiresAt = now + CodeTTL     Code=""
  Code=""                       Code=<random>
```

## VerificationSession

```go
type VerificationSession struct {
    ID                   string    `json:"id"`
    Number               string    `json:"number"`
    Code                 string    `json:"-"` // never serialized to clients
    Verified             bool      `json:"verified"`
    Attempts             int       `json:"attempts"`
    AllowedToRequestCode bool      `json:"allowedToRequestCode"`
    CreatedAt            time.Time `json:"createdAt"`
    ExpiresAt            time.Time `json:"expiresAt"`
    NextCodeRequestAt    time.Time `json:"nextCodeRequestAt,omitempty"`
    CodeRequests         int       `json:"codeRequests,omitempty"`
    CaptchaRequired      bool      `json:"captchaRequired,omitempty"`
}
```

`Code` uses `json:"-"` so it never appears in API responses; the code leaves the server only through the transport. `NextCodeRequestAt` and `CodeRequests` drive the per-session cooldown. `CaptchaRequired` marks a session that needs a successful captcha before the next `SendCode`.

## VerificationSessionStore Interface

```go
type VerificationSessionStore interface {
    Create(ctx context.Context, session *VerificationSession) error
    Get(ctx context.Context, sessionID string) (*VerificationSession, error)
    Update(ctx context.Context, session *VerificationSession) error
    Delete(ctx context.Context, sessionID string) error
    Count(ctx context.Context) (int, error)
    DeleteExpired(ctx context.Context) error
}
```

`Count` enforces `MaxSessions`; `DeleteExpired` removes sessions whose `ExpiresAt` is in the past and is what the cleanup goroutine calls. The qrdb and Postgres implementations are listed in [../pluggable-storage/architecture.md](../pluggable-storage/architecture.md).

### MemoryVerificationSessionStore

In-memory implementation using `sync.RWMutex`. Returns copies from `Get` so callers cannot mutate internal state. Missing sessions return `*SessionNotFoundError`.

### KVVerificationSessionStore

KV-backed implementation over `store.KVClient`. Keys follow the pattern:

```
signal/verification/{sessionID}
```

Because `VerificationSession.Code` is tagged `json:"-"`, the KV store encodes through an internal `kvSession` struct that embeds `VerificationSession` and adds a `Code` field with a JSON tag, so the code survives a round trip. `marshalSession` and `unmarshalSession` perform the wrapping.

## Security

- **Code generation**: each digit is sampled independently from `crypto/rand` (`rand.Int(rand.Reader, big.NewInt(10))`).
- **Code comparison**: `crypto/subtle.ConstantTimeCompare`.
- **Attempt limiting**: submissions are rejected once `Attempts` reaches `MaxAttempts`.
- **Cooldown**: `SendCode` is rate limited per session by `RequestCodeCooldowns`.
- **Session expiry**: `ExpiresAt` is checked in `SendCode`, `SubmitCode` and `GetSession`.
- **Code exclusion**: `json:"-"` keeps the code out of JSON responses.

## Typed Errors

| Error Type | Trigger |
|---|---|
| `*SessionNotFoundError` | Session ID does not exist in the store |
| `*SessionExpiredError` | The session's `ExpiresAt` is in the past |
| `*CodeExpiredError` | Session exists but `Code` is empty |
| `*MaxAttemptsExceededError` | `Attempts >= MaxAttempts` |
| `*InvalidCodeError` | Submitted code does not match the stored code |
| `*TransportError` | Transport failed to deliver the code; wraps the cause via `Unwrap()` |
| `*CarrierNotFoundError` | The carrier key is not in the gateway map (SMTP transport) |
| `*SessionLimitExceededError` | `CreateSession` with the store at `MaxSessions` |
| `*SessionAlreadyVerifiedError` | `SendCode` on a verified session |
| `*RequestCodeRateLimitedError` | `SendCode` before `NextCodeRequestAt` |

## Captcha Layer (`pkg/registration/sessionshim`)

`sessionshim.Shim` sits in front of the engine and serves the REST handlers. With a captcha checker configured, a session needs a captcha before its next code once it has made `CaptchaEscalationAfter` code requests (default 1; a negative value turns escalation off). A token is checked with `captcha.ActionChallenge` against `captcha.DefaultScoreThreshold`. The config key `captcha.scoreThreshold` is parsed and not used. The count of code requests is held in process memory. The captcha flag is held in the `CaptchaStore`; signald uses the in-memory one, so it does not survive a restart.

It returns `CaptchaRequiredError`, `CaptchaCheckUnavailableError` and `CaptchaRejectedError`.

## Configuration

Keys under `verification` (`pkg/config/config_verification.go`):

| Key | Default | Use |
|---|---|---|
| `transport` | `stub` | `stub` or `twilio` |
| `codeLength` | 6 | Digits in a code. `registration-service` only |
| `codeTTLSeconds` | 300 | Life of a code. `registration-service` only |
| `maxAttempts` | 3 | Submissions allowed per session. `registration-service` only |
| `fixedCode` | empty | Fixed code for integration tests |
| `twilio.accountSid`, `twilio.authToken`, `twilio.verifyServiceSid` | none | Required by the Twilio transport |
| `twilio.channel` | `sms` | `sms`, `call` or `whatsapp` |
| `smtp.*` | none | Parsed, not used by the factory; see [SMTP Configuration](#smtp-configuration) |
| `remoteAddr` | empty | Address of a `registration-service`; empty runs the engine in signald |
| `remoteInsecure` | false | Dial `remoteAddr` without TLS |
| `grpcListen` | `0.0.0.0:8090` | Listen address of `registration-service` |

When the engine runs in signald, it uses the `Config` defaults of [the service](#service-pkgregistrationcore) for the three keys marked `registration-service` only.

The production config gate rejects an empty or `stub` transport, a non-empty `fixedCode` and `remoteInsecure: true` (`pkg/config/config.go`).

### Where sessions live

The engine in signald always uses the in-memory session store. `registration-service` picks its store by `storage.backend`. The default keeps sessions in process memory, and so does `qrdb`.

**The code is not saved on `postgres` or `qrdb`.** Both stores save the session as JSON, and `VerificationSession.Code` is tagged `json:"-"`. When the code is submitted, the stored session has none and `registration-service` answers that the code has expired. No verification can be completed on these two backends. The memory store keeps the code.

Codes sent by Twilio Verify do not complete a verification yet on any backend. The development stub does, with the memory store.

### Twilio errors

The Twilio client has a 10-second HTTP timeout. A failed call returns `*verification.TransportError` wrapping `*APIError` with the HTTP status, Twilio code and message.

## Logging

The stub transport logs each code at info level with a redacted destination; it is for development only. The session engine and the Twilio and SES transports write no log lines; their errors go to the caller.

## Tests

- `pkg/verification/*_test.go` covers the memory and KV session stores, the router, the stub and the errors. `store.NewFailingKVClient` injects storage errors.
- `pkg/verification/twilio/` and `ses/` are tested against local HTTP servers, and `factory/` for the choice of transport. The tests in `smtp/` need the `smtp` tag (`make test-smtp`).
- `pkg/registration/core/service_test.go` covers the engine with a recording transport and `Config.FixedCode`: expiry, attempts, cooldown and conflicts. `pkg/registration/sessionshim/shim_test.go` covers captcha escalation with a stub client.
- `pkg/api/rest/handlers_verification_test.go` and `handlers_registration_test.go` cover the routes.
- `test/integration/storage/verification_contract_test.go` runs one contract suite against memory, qrdb and Postgres. Postgres is skipped unless `TEST_POSTGRES_URL` is set.
- `test/integration/api/verification_test.go` and `registration_service_e2e_test.go` need the `integration` tag. The second runs the registration service over an in-memory gRPC connection. `TestTwilioE2E_MockVerifyFlow` in `push_e2e_test.go` uses the Twilio mock in `test/integration/mocks/`.

No test calls the real Twilio or SES service. The SMTP tests stop at the connection, so a successful send is not covered.

## SMTP Gateway Transport

The SMTP transport delivers verification codes by sending emails through carrier SMS gateways. Most US carriers operate email-to-SMS gateways that accept messages at addresses like `15551234567@vtext.com` and deliver them as text messages to the phone.

**Package**: `pkg/verification/smtp/`

**Build tag**: `smtp`

```bash
go build -tags smtp ./...
```

The transport is not wired into `pkg/verification/factory`: `verification.transport: smtp` is accepted by the config type but `factory.Build` rejects it as unsupported. Construct it directly with `smtp.NewTransport(smtp.TransportConfig{...})` and pass it to `core.NewService`.

### How It Works

```
go-signal -> SMTP server -> carrier email gateway -> phone (SMS)
```

The transport connects to an SMTP server (`Host:Port`) using `smtp.PlainAuth`, composes a minimal email with the verification code in the body, and sends it to an address derived from the phone number and carrier gateway domain.

### Supported Carriers

| Carrier | Key | Gateway Domain |
|---|---|---|
| Verizon | `verizon` | `vtext.com` |
| AT&T | `att` | `txt.att.net` |
| T-Mobile | `tmobile` | `tmomail.net` |
| Sprint | `sprint` | `messaging.sprintpcs.com` |
| US Cellular | `uscellular` | `email.uscc.net` |
| Cricket | `cricket` | `sms.cricketwireless.net` |

The carrier map is defined in `pkg/verification/smtp/carriers.go` as `CarrierGateways`. Use `GatewayForCarrier(carrier)` to look up a domain programmatically.

### Address Formatting

E.164 phone numbers are converted to email addresses by stripping the leading `+` and appending `@{gateway}`:

```
+15551234567 -> 15551234567@vtext.com
```

The `FormatSMSAddress(number, gatewayDomain)` function handles this conversion.

### SMTP Configuration

```go
type TransportConfig struct {
    Host            string            // SMTP server hostname
    Port            int               // SMTP server port
    Username        string            // SMTP authentication username
    Password        *secrets.SecureString // SMTP authentication password
    FromAddress     string            // sender email address
    UseTLS          bool              // not implemented
    CarrierGateways map[string]string // override default carrier gateways
    DefaultCarrier  string            // fallback carrier when none specified
}
```

The matching YAML block is `verification.smtp` (`pkg/config/config_verification.go`, `SMTPConfig`), with keys `host`, `port`, `username`, `password` (read literally, see [../secrets-management/engineering.md](../secrets-management/engineering.md)), `fromAddress`, `useTLS`, `defaultCarrier` and `carrierGateways`. The config type is parsed, but nothing in the factory consumes it.

### Carrier Resolution

When `SendCode` is called, the transport resolves the carrier in this order:

1. **WithCarrier option**: If `WithCarrier("att")` is passed as a `SendOption`, that carrier is used.
2. **DefaultCarrier**: Falls back to `TransportConfig.DefaultCarrier`.
3. **Error**: If both are empty, returns `*CarrierNotFoundError`.

Once the carrier key is resolved, the transport looks up the gateway domain:

1. Check `TransportConfig.CarrierGateways` (custom overrides) first.
2. Fall back to the built-in `CarrierGateways` map.
3. Return `*CarrierNotFoundError` if neither contains the key.

This two-level lookup lets you add custom carriers or override gateway domains for existing ones without modifying the built-in map.

### Email Format

The transport constructs a minimal RFC 2822 message:

```
From: verify@example.com
To: 15551234567@vtext.com
Subject: Signal Verification

Your Signal verification code is: 483291
```

The message is sent using `smtp.SendMail` with `smtp.PlainAuth` credentials.

### SMTP Error Handling

If `smtp.SendMail` fails, the error is wrapped in a `*verification.TransportError`:

```go
&verification.TransportError{
    Transport:   "smtp",
    Destination: "+15551234567",
    Cause:       err,  // underlying SMTP error
}
```

The `TransportError` implements `Unwrap()` so callers can inspect the root cause with `errors.As`.

### Limitations

- **US carriers only.** The built-in gateway map covers major US carriers. International carriers require custom `CarrierGateways` entries, and many international carriers do not support email-to-SMS at all.
- **Delivery not guaranteed.** Gateway availability varies. Some carriers throttle or block messages from unknown senders.
- **Rate limiting.** Carriers may silently drop messages if too many are sent in a short window. The transport does not implement client-side rate limiting.
- **PlainAuth.** The transport authenticates with `smtp.PlainAuth` through `smtp.SendMail`. The standard library upgrades the connection with STARTTLS when the server offers it and refuses to send PlainAuth credentials over an unencrypted connection to a non-local host. The `UseTLS` field is not implemented.
- **No delivery confirmation.** SMTP gateways do not provide delivery receipts. A successful `SendMail` call means the SMTP server accepted the message, not that the phone received it.
