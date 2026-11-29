# Changelog

## v0.3.0 (2026-11-29)

- `accountcore`: added `SocialCore` (all 11 `Social` RPCs), `SessionsCore` (`RegisterSession`/`Heartbeat`/`ExpireSession`/`GetPresence`), `ResolveCoreAccount`, `ProjectPSNAccount`, and `ids.IsUUID` for core-backed PS5 adapters (`openpak/prds#54`).

## v0.2.0 (2026-11-04)

- New `erase` package (card #120): `Handler` serves `DELETE /internal/accounts/{account_id}/data` (bearer `ACCOUNT_ERASE_KEY`, 503 when unset,
  UUID check, constant-time compare, one `account erased` log line), `IDs` resolves the core account id plus the `ps5` link subject,
  `Serve` runs it on `ERASE_ADDR` (default `:9099`). Consumers re-vendor.

## v0.1.0 (2026-11-03)

- 2026-11-03: `pgdb` (Postgres pool + idempotent migrate, pgx v5.11.0) and `config.DevMemory` (`PS5_DEV_MEMORY=1`, the only way to run a
  service on in-memory player state). `tools/smoke.sh` sets the flag. Tag v0.1.0.

- Initial packages: `config`, `httpx`, `oauth`, `accountcore`, `ids`.
