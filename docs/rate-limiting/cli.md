# Rate limiting: command line

> **Status: NORMATIVE** · Scope: the challenge verb of `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Global flags, output rules and exit codes are in [the command line reference](../desktop-client/cli.md). Every verb exits with 0 on success and 1 on any error. Examples leave out `--server https://signal.example.com:8081`, which every verb needs.

### submitRateLimitChallenge

Answers a rate limit challenge with a captcha solution and prints `Challenge submitted.` It contacts the server and has no JSON output. A correct answer does not lift the challenge; it ends with the one-minute window. The command fails if the server has no captcha provider or if the provider rejects the solution.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--challenge` | string | empty | Challenge token from the server. Required. |
| `--captcha` | string | empty | Captcha solution, in the form `provider.sitekey.challenge.token`; see [the API](api.md#rest-routes). The server rejects an empty value. |

```bash
signal submitRateLimitChallenge --challenge CHALLENGE_TOKEN --captcha CAPTCHA_SOLUTION
```
