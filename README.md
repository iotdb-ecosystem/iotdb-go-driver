# Go SQL Driver

A Go `database/sql` driver for the REST interface, supporting both tree and table dialects. It uses only the Go standard library.

## Install

```sh
go get github.com/iotdb-ecosystem/iotdb-go-driver
```

## Connect

Import the package for its registration side effect, then select a dialect in the data source name:

```go
import (
	"database/sql"
	_ "github.com/iotdb-ecosystem/iotdb-go-driver"
)

func open() (*sql.DB, error) {
	return sql.Open("iotdb", "user:password@http(localhost:18080)/telemetry?model=table")
}
```

The `model` option accepts `table` or `tree`. It defaults to `table` for compatibility. Tree mode uses the v2 REST query and non-query endpoints; table mode uses the table REST endpoints.

The data source name accepts `iotdb://` and `iotdbs://` URL forms, or the legacy `user:password@http(host:port)/database` form. Options include `timeout`, `row_limit`, `loc`, and `interpolateParams`.

## Validate

```sh
go test ./...
go vet ./...
```

Set `IOTDB_TEST_DSN` to enable the optional remote smoke test.

## Provenance

This project is the Apache IoTDB counterpart of [`wenj91/taos-driver`](https://github.com/wenj91/taos-driver), a TDengine connector integration. Upstream is licensed under Apache-2.0; any upstream code adapted for IoTDB remains under that license. Attribution is recorded in [NOTICE](NOTICE).
