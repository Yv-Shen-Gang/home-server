package service

import (
	"context"
	pb "server/proto/home"
)

type Server struct {
	pb.UnimplementedHomeServer
}

func (s *Server) Home(_ context.Context, in *pb.HomeReq) (*pb.HomeResp, error) {

	return &pb.HomeResp{}, nil
}
