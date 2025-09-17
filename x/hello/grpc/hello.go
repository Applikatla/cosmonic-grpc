package grpc

import (
	"context"

	"github.com/Applikatla/minimal_grpc_setup_go/x/hello/service"
	pb "github.com/Applikatla/minimal_grpc_setup_go/x/hello/types"
)

type HelloHandler struct {
	pb.UnimplementedHelloServer
	svc *service.HelloServices
}

func NewHelloHandler(service *service.HelloServices) *HelloHandler {
	return &HelloHandler{svc: service}
}

func (h *HelloHandler) StoreHelloMessage(ctx context.Context, req *pb.StoreHelloMessageRequest) (*pb.StoreHelloMessageResponse, error) {
	id, err := h.svc.StoreHelloMessage(req.Message)
	if err != nil {
		return nil, err
	}

	return &pb.StoreHelloMessageResponse{
		Id: id,
	}, nil
}

func (h *HelloHandler) GetHelloMessage(ctx context.Context, req *pb.GetHelloMessageRequest) (*pb.GetHelloMessageResponse, error) {
	message, err := h.svc.GetHelloMessage(req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.GetHelloMessageResponse{
		Message: message,
	}, nil
}
