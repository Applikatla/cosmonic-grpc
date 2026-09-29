package pam

import (
	"context"

	grpchandler "github.com/Applikatla/minimal_grpc_setup_go/x/hello/grpc"
	"github.com/Applikatla/minimal_grpc_setup_go/x/hello/keeper"
	"github.com/Applikatla/minimal_grpc_setup_go/x/hello/service"
	pb "github.com/Applikatla/minimal_grpc_setup_go/x/hello/types"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type Module struct {
	keeper  *keeper.Keeper
	service *service.HelloServices
	handler *grpchandler.HelloHandler
}

func NewModule(db *gorm.DB) *Module {
	k := keeper.NewKeeper(db)
	svc := service.NewService(k)
	h := grpchandler.NewHelloHandler(svc)
	return &Module{keeper: k, service: svc, handler: h}
}

func (m *Module) RegisterGRPCServer(s *grpc.Server) {
	pb.RegisterHelloServer(s, m.handler)
}

func (m *Module) RegisterGateway(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
	return pb.RegisterHelloHandlerFromEndpoint(ctx, mux, endpoint, opts)
}
