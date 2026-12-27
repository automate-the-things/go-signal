# Phone verification: API

> **Status: NORMATIVE** · Scope: proving control of a phone number · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

[Shared rules](../authentication/api.md) cover credentials, error bodies, rate limits and body size. A route whose request says **Basic** also returns `401`, and a rate-limited route also returns `429`; the tables do not repeat them.

A verified session is the proof that [registration and change of number](../account-registration/api.md) ask for.

## Transports

| Capability | gRPC (`org.signal.registration.rpc.RegistrationService`) | Embedded Go (`pkg/registration/core`, `Service`) |
|---|---|---|
| Create a session | `CreateSession` | `CreateSession` |
| Read a session | `GetSessionMetadata` | `GetSession` |
| Answer a captcha | not provided | `Shim.SubmitCaptcha` (`pkg/registration/sessionshim`) |
| Send a code | `SendVerificationCode` | `SendCode` |
| Submit a code | `CheckVerificationCode` | `SubmitCode` |

QUIC, MCP and Unix socket: not provided. The gRPC service is served by the `registration-service` binary, not by signald.

## REST

| Route | Request | Success | Errors |
|---|---|---|---|
| `POST /v1/verification/session` | `{number}` | 200 session | 400 bad JSON or no number; 429 too many open sessions; 500; 503 |
| `GET /v1/verification/session/{id}` | | 200 session | 404, 500, 503 |
| `PATCH /v1/verification/session/{id}` | `{captcha}`; an empty value only reads the session | 200 session | 400, 404, 410 session expired, 422 captcha rejected, 500, 503 |
| `POST /v1/verification/session/{id}/code` | No body | 200 session | 404; 409 with the session (already verified, or a captcha is required); 410 session expired; 429 with `Retry-After` (wait before the next code); 500, also when delivery fails; 503 |
| `PUT /v1/verification/session/{id}/code` | `{code}` | 200 session | 400; 403 wrong code; 404; 410 session or code expired; 429 no attempts left; 500; 503 |

`503` means that verification is not enabled, or that a captcha was sent and no captcha provider is configured. A call to the provider that fails returns 500.

An expired session depends on where the engine runs ([configuration](engineering.md#configuration)). In signald, `GET` returns 500 for it and the other routes return 410. With `verification.remoteAddr` set, every route returns 404 for it.

The session object:

```json
{
  "id": "<session ID>",
  "allowedToRequestCode": true,
  "verified": false,
  "requestedInformation": ["captcha"]
}
```

`requestedInformation` is empty when the client owes nothing.

### Order of calls

1. Create a session with the number.
2. Request a code. When the answer is `409` with `captcha` in `requestedInformation`, `PATCH` the session with a token and ask again.
3. Submit the code. `verified` becomes `true`.
4. Register, or change the number, with the session ID.

Lifetimes, attempts and waits are in [engineering.md](engineering.md).

## gRPC

Expected failures come back in the response's `error` field with status `OK`. `INTERNAL` is returned only when creating or reading a session fails unexpectedly. A session ID is 16 raw bytes, or its 36-character text form.

| Call | `error_type` values |
|---|---|
| `CreateSession` | `ILLEGAL_PHONE_NUMBER`; `RATE_LIMITED` with `may_retry` when too many sessions are open |
| `GetSessionMetadata` | `NOT_FOUND`: unknown, expired or malformed ID |
| `SendVerificationCode` | `SESSION_NOT_FOUND`: unknown or expired; `SESSION_ALREADY_VERIFIED`; `RATE_LIMITED` with `retry_after_seconds`; `SENDER_REJECTED`: delivery failed; `UNSPECIFIED` |
| `CheckVerificationCode` | `SESSION_NOT_FOUND`; `ATTEMPT_EXPIRED`: the code expired; `RATE_LIMITED`: wrong code with `may_retry`, or no attempts left without it; `UNSPECIFIED` |

The generated constants carry a prefix per call, such as `SEND_VERIFICATION_CODE_ERROR_TYPE_`. Session metadata holds the number, the verified flag, which kinds of code may be requested, the waits in seconds and the seconds to expiry.
