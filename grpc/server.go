package grpc

import (
	"context"

	"github.com/Hogants/tg-bot-proto/gen/go/content"
	"google.golang.org/grpc"
	//"google.golang.org/grpc/codes"
	//"google.golang.org/grpc/status"
)

type serverAPI struct {
	provider.UnimplementedProviderServer
}

func Register(gRPCServer *grpc.Server) {
	provider.RegisterProviderServer(gRPCServer, &serverAPI{})
}

func (s *serverAPI) Features(
	ctx context.Context,
	request *provider.FeaturesRequest,
) (*provider.FeaturesResponse, error) {
	// TODO
	return &provider.FeaturesResponse{Features: []*provider.FeatureItem{{Name: "name", Text: "text"}}}, nil
}
