# Deploy: ps5-common

## How services consume it

Like `x360-common`: each service has `replace github.com/openpak/ps5-common => ../ps5-common`
and commits `vendor/` (`go mod vendor`), so the image build needs nothing but the service's own
repository. After changing this module run `go mod vendor` in each service and commit the result
there.

## Persistence

`pgdb` opens the small Postgres pool (3 connections) and runs idempotent DDL under an advisory lock. Services that keep
player state refuse to start without `PS5_DATABASE_URL` (or their core) unless `PS5_DEV_MEMORY=1`; `config.DevMemory`
reads that flag. Postgres tests run when `PS5_TEST_DATABASE_URL` is set.

## Tests

`TMPDIR=<scratch> GOWORK=off go test ./...`
