# Go SQL 驱动

此 Go `database/sql` 驱动连接 REST 接口，同时支持树模型和表模型，仅依赖 Go 标准库。

## 安装

```sh
go get github.com/iotdb-ecosystem/iotdb-go-driver
```

## 连接

通过导入包完成驱动注册，并在数据源名称中选择模型：

```go
import (
	"database/sql"
	_ "github.com/iotdb-ecosystem/iotdb-go-driver"
)

func open() (*sql.DB, error) {
	return sql.Open("iotdb", "user:password@http(localhost:18080)/telemetry?model=table")
}
```

`model` 可设为 `table` 或 `tree`，默认使用 `table` 以保持兼容。树模型使用 v2 REST 查询和非查询接口；表模型使用表 REST 接口。

数据源名称支持 `iotdb://`、`iotdbs://` URL 格式，以及 `user:password@http(host:port)/database` 格式。可选参数包括 `timeout`、`row_limit`、`loc` 和 `interpolateParams`。

## 验证

```sh
go test ./...
go vet ./...
```

设置 `IOTDB_TEST_DSN` 后可运行可选的远程冒烟测试。

## 上游来源

本项目是 [`wenj91/taos-driver`](https://github.com/wenj91/taos-driver) 的 Apache IoTDB 对应实现，该上游是面向 TDengine 的数据管道集成。上游采用 Apache-2.0 协议，本项目改编自上游的部分沿用该协议，署名见 [NOTICE](NOTICE)。
