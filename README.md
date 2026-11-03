# PS5 Common Library

OpenPak's PlayStation 5 Common Library.

| | |
| --- | --- |
| Network | PlayStation 5 |
| Language | Go module `github.com/openpak/ps5-common` |
| Used by | the `ps5-*` services under `platforms/ps5/infra/` |
| Licence | AGPL-3.0-only |

## Packages

| Package | What |
| --- | --- |
| `config` | environment configuration of every ps5 service (`PS5_*`) |
| `httpx` | JSON read/write helpers, request logger, PSN-shaped error body, `Mux()` with `/healthz` |
| `oauth` | HMAC-signed bearer token (account id, online id, scopes, expiry): Sign/Verify and the `Require` middleware |
| `pgdb` | `Open` (small pgx pool, refuses an empty URL) and `Migrate` (idempotent DDL under an advisory lock) |
| `accountcore` | client of the OpenPak account core (gRPC, stdlib only), the `Core` interface, an in-memory implementation and the `NotConfigured` stub |
| `ids` | account ids (64-bit decimal strings), online id rules (3 to 16 characters), npId helpers |

`accountcore.Client` is a copy of the x360-common client (hand-rolled gRPC over `net/http`, no generated code), so it is
real, not a stub. `accountcore.Memory` serves tests and local development; `accountcore.NotConfigured` answers
`ErrNotConfigured` when no core address is set.

## Use

```go
import "github.com/openpak/ps5-common/config"
```

Each service uses `replace github.com/openpak/ps5-common => ../ps5-common` and commits `vendor/`; details in [deploy](docs/deploy.md).

## Docs

- [Protocol](docs/protocol.md)
- [Deploy](docs/deploy.md)

## Licence

AGPL-3.0-only. See [LICENSE](LICENSE).

## Smoke

`tools/smoke.sh` builds ps5-auth, ps5-profile, ps5-friends, ps5-trophy and ps5-messaging from the sibling checkouts, starts them with in-memory cores and drives one account through sign-in, profile, friends, presence, trophies and messaging. Every step must print `[200]` or `[204]`.
