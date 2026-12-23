# Contributing to APISIX Config Store

Use [GitHub issues](https://github.com/api7/apisix-config-store/issues) to
discuss changes and coordinate work. Send focused pull requests with tests for
the behavior you change. Run `make check` before submitting.

Keep the executable entry point in `cmd/apisix-config-store`. Place service
implementation packages under `internal/` as you add them. Keep database-specific
behavior behind the storage interface so that compatibility tests can exercise
each backend through the same API.

## First end-to-end test

The following scenario is planned. The repository does not yet include an
end-to-end test runner.

Run the same scenario against native etcd and the PostgreSQL-backed service.
Use two APISIX instances with unmodified clients and a test proxy on the second
instance's connection to the store.

1. Create a route for `/old` through the first instance's Admin API. Verify that
   `/old` returns 200 and `/new` returns 404 on that instance.
2. Start the second instance. Allow its initial route snapshot to reach the
   client. Record the snapshot revision and verify that the snapshot includes
   the old route. Hold the first corresponding Watch request at the proxy
   before forwarding it to the store.
3. Once the proxy reports the blocked Watch, use the first instance to delete
   the old route and create a route for `/new`. Wait for both writes to succeed
   before releasing the Watch.
4. Send real requests to both gateways. Within a bounded deadline, each must
   return 404 for `/old` and 200 for `/new`.

Fail the test if the proxy never observes the expected sequence or if a second
snapshot supplies the changes before the Watch delivers them. Record the
snapshot and event revisions on failure. A fixed startup delay cannot establish
that the writes occurred in this window.
