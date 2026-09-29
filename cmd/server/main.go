package main

import (
	"context"
	"log"
	"net"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc/reflection"

	"os"

	"github.com/Applikatla/minimal_grpc_setup_go/app"
	"github.com/Applikatla/minimal_grpc_setup_go/internal/db"

	pam "github.com/Applikatla/minimal_grpc_setup_go/x/hello"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
	log.Println("🔑 Loading JWT keys...")

	log.Println("✅ JWT keys loaded successfully")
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

	// // automigrate
	err = db.AutoMigrate(dataBaseConn) // passing database connection for automigrate
	if err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	// create app
	myApp := app.NewApp()

	// hello module
	myApp.RegisterModule(pam.NewModule(dataBaseConn))

	// grpc
	grpcSvc := grpc.NewServer(
	// grpc.UnaryInterceptor(middleware.AuthInterceptor),
	)

	for _, m := range myApp.Module {
		m.RegisterGRPCServer(grpcSvc)
	}

	reflection.Register(grpcSvc)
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
	r := gin.Default()
	r.Use(gin.Recovery())
	r.Any("/*any", gin.WrapH(gwmux))

	log.Println("🌍 Gin Gateway on : http://localhost:3000/")
	if err := r.Run(":3000"); err != nil {
		log.Fatalf("gin serve failed: %v", err)

	}
	// // middleware
	// r.Use(gin.Recovery())

	// r.Any("/*any", gin.WrapH(gwmux))

	// // start gin server
	// if err := r.Run(":3000"); err != nil {
	// 	log.Fatalf("failed to start server: %v", err)
	// }

	// // Gin server
	// r := gin.Default()
	// //r.POST("/check", middleware.PolicyMiddleware("http://localhost:8000"))

	// // middleware
	// r.Use(gin.Recovery())

	// //r.Any("/*any", gin.WrapH(gwmux))
	// r.Any("/*any", func(c *gin.Context) {
	// 	path := c.Param("any")
	// 	if path == "check" && c.Request.Method == "POST" {
	// middleware.PolicyMiddleware("http://localhost:8000")(c)
	// 		return
	// 	}
	// 	gin.WrapH(gwmux)(c)

	// })
	// // start gin server
	// log.Println("🌍 HTTP Gateway on : http://localhost:3000/")
	// if err := r.Run(":3000"); err != nil {
	// 	log.Fatalf("failed to start server: %v", err)
	// }
	// // Serve generated swagger JSON files
	// r.Static("/docs/swagger", "./docs/swagger")
	// // Swagger UI embedded (no need to download files)
	// r.GET("/swagger/*any", ginSwagger.WrapHandler(
	// 	swaggerFiles.Handler,
	// 	ginSwagger.URL("http://localhost:3000/docs/swagger/hello.swagger.json"), // 👈 point to your generated JSON
	// ))

	// // Mount gRPC-Gateway under /api
	// r.Any("/*any", gin.WrapH(gwmux))

	// log.Println("🌍 HTTP Gateway + Swagger on :3000")
	// if err := r.Run(":3000"); err != nil {
	// 	log.Fatalf("server error: %v", err)
	// }
}
