package service

import (
	"context"
	"errors"
	"server/model"
	pb "server/proto/home"
)

func (s *Server) Register(_ context.Context, in *pb.RegisterReq) (*pb.RegisterResp, error) {
	var user model.User
	if err := user.GetUserInfoByUsername(in.Username); err != nil {
		return nil, err
	}
	if user.ID != 0 {
		return nil, errors.New("用户已被注册")
	}
	user = model.User{
		Username: in.Username,
		Password: in.Password,
	}
	if err := user.Register(); err != nil {
		return nil, errors.New("注册失败")
	}
	return &pb.RegisterResp{}, nil
}
