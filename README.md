## Minimal gRPC Framework

This repo provides a Cosmos-inspired modular gRPC framework (gRPC + gRPC-Gateway + GORM/Postgres) that structures code into keeper (state), service (business rules), and handler (transport) and gives a pluggable Module interface so teams can register modules cleanly into an App (gRPC server + HTTP gateway).

Use it if you want:

- typed RPCs via protobuf,
- a REST façade via grpc-gateway,
- DB-backed modules (GORM + Postgres),
- a module/plugin pattern like Cosmos SDK,
- secure production habits (TLS, interceptors, audit, health).

### Who uses this framework (personas & responsibilities)

- Backend developer (Go) — Implements modules: .proto, keeper, service, handler. Follows the three-layer pattern, writes unit tests.

- API designer / Proto engineer — Designs protobuf contracts, HTTP annotations, and versioning rules.

- Security engineer — Adds mTLS, JWT / OIDC, Vault integration, audits and verifies interceptors, and rotates certs.

- SRE / DevOps — Deploys gRPC server & gateway, sets up TLS, Prometheus + tracing, DB migrations and backups, autoscaling.

- QA / Integration tester — Writes end-to-end tests using bufconn, testcontainers or docker-compose Postgres, verifies gateway and gRPC behavior.

- Product manager / Architect — Reviews module boundaries, API contracts, and scaling constraints.

If you are any of the above, this README contains the procedures and rationale you need.

### Repo layout (convention)

```bash
├── app/                    # Framework core: App struct and Module interface
│   ├── app.go
│   └── module.go
│
├── cmd/
│   └── server/             # Main entrypoint: bootstraps app, wiring, DI
│       └── main.go
│
├── internal/
│   └── db/                 # Database setup + common models
│       ├── db.go
│       └── models.go
│
├── proto/
│   └── hello/              # Protobuf definitions
│       └── hello.proto
│
├── third_party/            # External protos (google/api, etc.)
│
├── x/
│   └── hello/              # Example custom module "hello"
│       ├── grpc/           # gRPC handlers (server implementation)
│       ├── keeper/         # Business logic state manager (read/write to DB)
│       ├── service/        # Service layer (application logic, orchestrates keeper)
│       ├── types/          # Shared types (structs, errors, constants)
│       └── module.go       # Module wiring (connects all sublayers)
│
├── .env                    # Environment variables for local dev
├── go.mod                  # Go module definition
├── go.sum                  # Dependencies lock
└── README.md               # Project overview & usage
```

### Design & Architecture (story + mapping to Cosmos)

Story: Client → Handler → Service → Keeper → Database.

- Handler (transport): thin adapter that converts protobuf/gateway context + request → domain call. Responsible for error→gRPC code mapping.

- Service (business rules): enforces validation, RBAC, quotas, orchestrates multi-step flows, does auditing, emits events. Stateless or holds business-facing dependencies.

- Keeper (persistence): direct DB access layer. Only keeper touches tables. Exposes small, focused primitives (e.g., SaveHello, GetHello) and uses db.WithContext(ctx) for cancellation.

- App / Module interface: modules register themselves (both gRPC server and gateway registration), so main remains thin.

Cosmos parallel:

- Module Keeper ≈ Cosmos Keeper (stores state).

- Service (MsgServer) ≈ Cosmos MsgServer / QueryServer (business logic).

- Handler ≈ transport adapter (gRPC handler).

- gRPC/HTTP wiring ≈ Cosmos auto-wiring for queries & REST.

### Getting started — quick run (dev)

> Assumes Go 1.20+ and Postgres available locally, and buf or protoc set up.

1) Copy .env.example → .env and set values:

```bash
HOST=localhost
PORT=5432
DBUSER=postgres
PASSWORD=yourpassword
DBNAME=minimal
```

2) (Optional) start Postgres with Docker:

```bash
docker run --name minimal-pg -e POSTGRES_PASSWORD=yourpassword -e POSTGRES_DB=minimal -p 5432:5432 -d postgres:15
```
3) Generate protos (if not generated yet)

- Use make (recommended):

```bash
make build
```
- Or use protoc (example, from project root):

```bash
protoc -Iproto -Ithird_party \
  --go_out=api --go_opt=paths=source_relative \
  --go-grpc_out=api --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=api --grpc-gateway_opt=paths=source_relative \
  proto/pam/hello.proto
```

4) Run server:

```bash
go run ./cmd/server/main.go
```
- gRPC server listens on :50051

- HTTP gateway listens on :3000 (configurable)

5) Test:

- gRPC:

```bash
grpcurl -plaintext -d '{"message":"hello"}' localhost:50051 pam.hello.v1.PAM/StoreHelloMessage
```

- HTTP:
```bash
curl -X POST http://localhost:3000/pam/v1/hello -d '{"message":"hello from curl"}' -H "Content-Type: application/json"
```


### Static way for wiring this grpc process famework (dynamic you can see in main.go which is in cosmos style)

```go
package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/Applikatla/minimal_grpc_setup_go/internal/db"
	grpcHandler "github.com/Applikatla/minimal_grpc_setup_go/x/pam/grpc"
	"github.com/Applikatla/minimal_grpc_setup_go/x/pam/keeper"
	"github.com/Applikatla/minimal_grpc_setup_go/x/pam/service"
	pb "github.com/Applikatla/minimal_grpc_setup_go/x/pam/types"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	// postgres config
	cfg := db.Config{
		Host:     os.Getenv("HOST"),
		Port:     os.Getenv("PORT"),
		User:     os.Getenv("DBUSER"),
		Password: os.Getenv("PASSWORD"),
		DBName:   os.Getenv("DBNAME"),
		SSLMode:  "disable",
	}

	// new db
	dataBaseConn, err := db.NewDB(cfg)

	if err != nil {
		log.Fatalf("DB error: %v", err)
	}

	// automigrate
	err = db.AutoMigrate(dataBaseConn) // passing database connection for automigrate
	if err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	// wiring in cosmos style
	k := keeper.NewKeeper(dataBaseConn)   // passing dbconn to dbkeeper returning a keeper instance
	svc := service.NewService(k)          // passing keeper to hello service
	h := grpcHandler.NewHelloHandler(svc) // passing to hello handler

	// gRPC
	grpcSvc := grpc.NewServer()
	pb.RegisterPAMServer(grpcSvc, h)

	// server listen
	listen, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	go func() {
		log.Println("🚀 gRPC listening on :50051")
		if err := grpcSvc.Serve(listen); err != nil {
			log.Fatalf("gRPC serve failed: %v", err)
		}
	}()

	// Start gRPC-Gateway
	gwmux := runtime.NewServeMux()
	err = pb.RegisterPAMHandlerFromEndpoint(ctx, gwmux, "localhost:50051",
		[]grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())})
	if err != nil {
		log.Fatalf("gateway error: %v", err)
	}

	// http
	httpServer := &http.Server{
		Addr:    ":3000",
		Handler: gwmux,
	}

	log.Println("🌍 HTTP Gateway on : http://localhost:3000/")
	log.Fatal(httpServer.ListenAndServe())
}
```