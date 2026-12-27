# Secrets Management

> **Status: NORMATIVE** · Scope: how config secrets are held, and the `pkg/config/secrets` package · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Source: `pkg/config/secrets/`

## Secrets in the config

Config secrets held in protected memory are typed `*secrets.SecureString` (for example `storage.postgres.password`, `cache.redis.password`, `turn.cloudflare.apiToken`, `zkConfig.serverSecret`). `SecureString.UnmarshalYAML` (`pkg/config/secrets/secure.go`) seals the YAML text into protected memory as it is decoded, and `Config.Destroy` (`pkg/config/config.go`) wipes every such field at shutdown. The [secure memory lifecycle](../secure-memory-lifecycle/engineering.md) then wipes all protected memory. `TestDestroy_WipesEveryProtectedFieldInTheConfigTree` fails when a new secret field is missing from `Destroy`.

No binary resolves `kms://...`, `${VAR}` or `auto`: nothing under `cmd/` or in `config.Load` constructs a `ResolverRegistry` or calls `ConfigProcessor.Process`. Write secrets into the file the binary reads, for example a mounted secret file. No environment variable or flag sets a secret.

The resolution framework below is a library with tests. Embedding applications can wire it in before they use the config.

## SecureString

| Function | Behaviour |
|---|---|
| `NewSecureString(v)` | seals a credential; an empty value is `*EmptySecretError` |
| `NewOptionalSecureString(v)` | the same, but an empty value gives an unset `SecureString` |
| `MustNewSecureString(v)` | panics on failure; for tests only |
| `Reveal()` | the plaintext, or an error when the secret is unset or destroyed |
| `Plaintext()`, `Bytes()` | the plaintext, or an empty value when the secret is unset or destroyed |
| `WithBytes(fn)`, `TryWithBytes(fn)` | run `fn` on the plaintext in protected memory and wipe it afterwards. `WithBytes` returns false when the secret cannot be read; `TryWithBytes` returns `*AbsentSecretError` or `*UnavailableSecretError` |
| `IsAbsent()` | true only when no value was ever set |
| `IsDestroyed()` | true when no value can be read: never set, or wiped |
| `Destroy()` | wipes the value |

`String` and `MarshalJSON` return `[REDACTED]`. Prefer `Reveal`, so that a wiped secret is an error and not an empty value.

A new secret field in the config must have the type `*secrets.SecureString` and be wiped in `Config.Destroy`.

## Resolution framework

### SecretResolver

```go
type SecretResolver interface {
    // Scheme returns the URI scheme this resolver handles.
    Scheme() string

    // Resolve resolves the given URI to its plaintext value in a SecureString.
    // The caller owns the result and must call Destroy.
    Resolve(ctx context.Context, uri string) (*SecureString, error)
}
```

### ResolverRegistry

A map keyed by URI scheme (`pkg/config/secrets/resolver.go`).

| Method | Description |
|---|---|
| `NewResolverRegistry()` | Creates an empty registry |
| `Register(resolver)` | Adds a resolver under `resolver.Scheme()`; replaces an existing one |
| `Resolve(ctx, value)` | Empty value: an empty optional `SecureString`. Value with `scheme://` and a registered resolver: that resolver's result, wrapped in `*ResolutionError` on failure. Unregistered scheme: `*ResolverNotFoundError`. Value without `://`: wrapped unchanged in a `SecureString` |
| `HasResolver(scheme)` | Reports whether a resolver is registered for the scheme |

A `kms://<path>` value therefore resolves only if the application registers a resolver whose `Scheme()` is `kms`. The package ships no KMS resolver.

### ConfigProcessor

`NewConfigProcessor(registry).Process(ctx, &cfg)` walks a struct by reflection (`processor.go`):

1. Every settable exported `string` and `*SecureString` field that is non-empty is passed to `registry.Resolve`.
2. If the result differs, the field is replaced in place (a `*SecureString` field gets the new `SecureString`, and the old one is destroyed).
3. Nested structs and non-nil pointers are walked; nil pointers are skipped.
4. A failure is returned as `*ProcessingError` naming the field path.

`cfg` must be a pointer to a struct; anything else returns a `*ProcessingError`.

Only `scheme://` values reach a resolver. The processor does not detect `${VAR}` or sentinel values.

### CachingResolver

`NewCachingResolver(r, ttl)` (`caching.go`) wraps a resolver with a TTL cache so that `kms://` secrets pick up rotations; `Invalidate(uri)` drops one entry.

## Built-in resolvers

### EnvResolver

`NewEnvResolver()` resolves a value of the form `${VAR}` (surrounding whitespace is trimmed) from the process environment with `os.LookupEnv`. An unset variable returns `*EnvVarNotSetError`; an exported empty variable is accepted. `IsEnvVar(value)` reports whether a value has that form. `Scheme()` returns `"env"`, but registering it under that scheme does not make `${VAR}` values reach it, because the registry only dispatches `scheme://` values. Call `Resolve` directly.

### AutoGenResolver

`NewAutoGenResolver(byteLength)` replaces the sentinels `"auto"`, `"changeme"` and `"placeholder"` (`IsSentinel`) with a `crypto/rand` hex string of `2 × byteLength` characters (a `byteLength` of zero or less becomes 32, so 64 characters). The value is cached per sentinel for the life of the resolver, so repeated calls return the same secret and different sentinels differ. Nothing is persisted. `Scheme()` returns `"autogen"`; as with `EnvResolver`, call `Resolve` directly. Do not use sentinels in production.

## Error types

Typed errors in `pkg/config/secrets/errors.go`:

| Error Type | When | Fields |
|---|---|---|
| `ResolverNotFoundError` | A URI scheme has no registered resolver | `Scheme` |
| `ResolutionError` | A resolver returned an error | `URI`, `Cause` |
| `ProcessingError` | Failure while walking the struct | `Field`, `Cause` |
| `InvalidURIError` | A URI is malformed | `URI`, `Message` |
| `EnvVarNotSetError` | A referenced environment variable is not set | `VarName` |
| `EmptySecretError` | `NewSecureString` was given an empty value | none |
| `UnavailableSecretError` | A secret could not be read back from protected memory: unset, destroyed, or the enclave would not open | `Cause` |
| `SealError` | The protected-memory allocation could not be obtained | `Cause` |
| `AbsentSecretError` | A secret was never configured (distinct from one that is no longer readable) | none |

`ResolutionError`, `ProcessingError`, `UnavailableSecretError` and `SealError` implement `Unwrap()`.

## Logging

`processor.go` and `secure.go` write no log lines. Failures are returned as the typed errors above.

## Tests

- `pkg/config/secrets/*_test.go` covers `SecureString`, the registry, the processor, the three resolvers in the package and the error types. Tests replace the package variable `sealSecret` to make sealing fail, and use stub resolvers for resolution failures.
- `pkg/config/destroy_completeness_test.go` walks the config by reflection and checks that `Config.Destroy` wipes every `*SecureString`. `load_cleanup_test.go` and `config_shared_secrets_test.go` cover the wipe after a failed load.
- `cmd/signald/start_secret_lifecycle_test.go` covers an aborted start. `root_securemem_test.go`, in `cmd/signald` and `cmd/registration-service`, covers the secure-memory check before the config loads.

No build tag is needed. No resolver for an external secret store is tested, because the package ships none.

## Production

`mode: production` rejects known development secrets. See the [production gate](../deployment/production-readiness.md#production-gate).
