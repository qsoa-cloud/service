# qSOA cloud service libraries

## Install

### Base library
`go get -u gopkg.qsoa.cloud/service`

### Library for gRPC services
`go get -u gopkg.qsoa.cloud/service/qgrpc`

### Library for HTTP services
`go get -u gopkg.qsoa.cloud/service/qhttp`

### Cloud MySql client
`go get -u gopkg.qsoa.cloud/service/qmysql`

### Cloud ClickHouse client
`go get -u gopkg.qsoa.cloud/service/qclickhouse`

## Usage
```go
package main

import (
	"database/sql"
	"log"

	"gopkg.qsoa.cloud/service"
	"gopkg.qsoa.cloud/service/example/grpc"
	"gopkg.qsoa.cloud/service/example/grpc/pb"
	"gopkg.qsoa.cloud/service/example/http"
	"gopkg.qsoa.cloud/service/qgrpc"
	"gopkg.qsoa.cloud/service/qhttp"
	_ "gopkg.qsoa.cloud/service/qmysql"
)

func main() {
	// Prepare gRpc client
	conn, err := qgrpc.Dial("qcloud://" + service.GetService() + "/")
	if err != nil {
		log.Fatalf("Cannot dial grpc: %v", err)
	}
	service.RegisterCloser(conn)

	grpcClient := pb.NewTestClient(conn)

	// Prepare mysql connection
	db, err := sql.Open("qmysql", "example_db")
	if err != nil {
		log.Fatalf("Cannot open mysql database: %v", err)
	}
	service.RegisterCloser(db)

	// Provide HTTP service
	qhttp.Handle("/", http.New(grpcClient, db))

	// Provide gRPC service
	pb.RegisterTestServer(qgrpc.GetServer(), grpc.Server{})

	// Run service
	service.Run()
}

```

## Graceful shutdown

Use `service.RegisterCloser` for resources shared by services, such as database
pools and gRPC connections. Register each `io.Closer` once, in place of a
deferred `Close`. After all services signal completion, `service.Run` closes
the resources in reverse registration order before returning. A close error
is logged and the remaining resources are still closed.

## MySQL proxy
With `-q_mysql_sock` (runner passes `unix:///qcloud/mysql_proxy.sock`), `qmysql` connects through runner's MySQL proxy without a password; without it, `qmysql` keeps using `-q_mysql_addr` and `GetDsn`. `qmysql` traces every SQL call.

## ClickHouse
`qclickhouse.Open(ctx, "events")` returns a clickhouse-go v2 `driver.Conn` for an attached ClickHouse database; `qclickhouse.Open(ctx, "")` opens the service's only attached database. It connects through runner's socket from `-q_clickhouse_sock` (runner passes `unix:///qcloud/clickhouse.sock`) without a password and pings the database; without the flag it returns `qclickhouse.ErrNotAttached`. A service gets the flag from its next deploy into an env that one of its attached databases is linked to. A database that is not attached gets exception 81 (`UNKNOWN_DATABASE`), and detaching applies from the next connection. The Conn traces every query, select, exec and batch. Queries run under the platform's limits: one that sets `max_memory_usage`, `max_execution_time` or `max_concurrent_queries_for_user` gets exception 452. A context deadline cancels the query but is not sent to ClickHouse as `max_execution_time`.
```go
conn, err := qclickhouse.Open(ctx, "events")
if err != nil {
	log.Fatalf("Cannot open ClickHouse database: %v", err)
}
defer conn.Close()
```

## Outbound HTTP
Importing the library makes `http.DefaultClient` trace outbound requests. For another client, `qhttp.Transport()` wraps the current `http.DefaultTransport` with a span per request:
```go
client := &http.Client{Transport: qhttp.Transport()}
```

## gRPC gateway
The `qgrpc` server and clients from `qgrpc.Dial` accept and send messages up to 16 MiB. A call that came through a gRPC gateway carries `x-qcloud-via: gateway` and, when the client presented a certificate that the gateway verified, that certificate in `x-client-cert`. `qgrpc.GatewayClientCert(ctx)` returns the certificate only for such calls; for calls from other services or without a certificate it returns false.
