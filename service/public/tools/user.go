package tools

import (
	"github.com/spf13/viper"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func GetGrpcConn(url string) (*grpc.ClientConn, error) {
	certFile := viper.GetString("Certs.serverDir")
	creds, err := credentials.NewClientTLSFromFile(certFile+"server.pem", viper.GetString("Server.serviceAddr"))
	if err != nil {
		return nil, err
	}
	// 测试
	// url = "127.0.0.1:23700"
	conn, err := grpc.Dial(url, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, err
	}

	return conn, err
}
