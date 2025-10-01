package main

import (
	"context"
	"log"
	"net"
	"os"

	"github.com/Applikatla/minimal_grpc_setup_go/app"
	"github.com/Applikatla/minimal_grpc_setup_go/internal/db"
	hello "github.com/Applikatla/minimal_grpc_setup_go/x/hello"
	"github.com/gin-gonic/gin"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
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

	// create app
	myApp := app.NewApp()

	// Reg hello module
	myApp.RegisterModule(hello.NewModule(dataBaseConn))

	// grpc

	grpcSvc := grpc.NewServer()

	for _, m := range myApp.Module {
		m.RegisterGRPCServer(grpcSvc)
	}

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

	// start gRPC gateway
	gwmux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	for _, m := range myApp.Module {
		_ = m.RegisterGateway(ctx, gwmux, "localhost:50051", opts)
	}
	// // http
	// httpServer := &http.Server{
	// 	Addr:    ":3000",
	// 	Handler: gwmux,
	// }

	// log.Println("🌍 HTTP Gateway on : http://localhost:3000/")
	// log.Fatal(httpServer.ListenAndServe())

	// Gin server
	r := gin.Default()
	// Mount gRPC-Gateway under /api
	r.Any("/api/*any", gin.WrapH(gwmux))
	// Serve generated swagger JSON files
	r.Static("/docs/swagger", "./docs/swagger")
	// Swagger UI embedded (no need to download files)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerFiles.Handler,
		ginSwagger.URL("http://localhost:3000/docs/swagger/hello.swagger.json"), // 👈 point to your generated JSON
	))

	log.Println("🌍 HTTP Gateway + Swagger on :3000")
	if err := r.Run(":3000"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
