# APISIX Config Store

APISIX Config Store is a Go project hosted by API7. Its goal is to let
[Apache APISIX](https://apisix.apache.org/) gateways share configuration through
a relational database while keeping the existing APISIX etcd client unchanged.

**Project status** — This repository currently builds a command that prints help
and version information. It does not serve requests, connect to a database, or
store configuration yet.

## Build and test

Use Go 1.27 or later and Make. The current build uses only the Go standard
library. No database or running gateway is required.

```sh
make build
./bin/apisix-config-store --help
./bin/apisix-config-store --version
make test
```

Run `make check` to check formatting and module metadata, run `go vet` and the
tests with the race detector, and build the binary. The race detector requires
a supported platform with cgo enabled and a C compiler.

## First milestone

The first milestone is to run two APISIX instances against PostgreSQL through
the subset of the etcd v3 HTTP/JSON API that APISIX uses. We plan to evaluate
[Kine](https://github.com/k3s-io/kine) for storage and compare route behavior
with the same tests against native etcd.

See the [design discussion](https://github.com/apache/apisix/issues/14406)
and [Prasun's separate prototype](https://github.com/prasunsrivastav123-lang/apisix-config-store)
for background. The [contribution guide](CONTRIBUTING.md) describes how to
test the transition from a configuration snapshot to a watch.

## License

[Apache License 2.0](LICENSE)
