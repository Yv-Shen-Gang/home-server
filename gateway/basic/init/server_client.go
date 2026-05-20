package init

import (
	"flag"
	"gateway/basic/config"
	pb "gateway/proto/home"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func ClientInit() {
	flag.Parse()
	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("服务连接失败: %v", err)
	}
	config.ServerClient = pb.NewHomeClient(conn)
}
