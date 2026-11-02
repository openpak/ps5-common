# Deploy: ps5-common

## How services consume it

Like `x360-common`: each service has `replace github.com/openpak/ps5-common => ../ps5-common`
and commits `vendor/` (`go mod vendor`), so the image build needs nothing but the service's own
repository. After changing this module run `go mod vendor` in each service and commit the result
there.

## Tests

`TMPDIR=<scratch> GOWORK=off go test ./...`
