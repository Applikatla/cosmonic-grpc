package service

import "github.com/Applikatla/minimal_grpc_setup_go/x/hello/keeper"

type HelloServices struct {
	Keeper *keeper.Keeper
}

func NewService(k *keeper.Keeper) *HelloServices {
	return &HelloServices{Keeper: k}
}

func (s *HelloServices) StoreHelloMessage(msg string) (int64, error) {
	return s.Keeper.SaveHello(msg)
}

func (s *HelloServices) GetHelloMessage(id int64) (string, error) {
	hello, err := s.Keeper.GetHello(id)
	if err != nil {
		return "", err
	}

	// returning hello.message
	return hello.Message, nil
}
