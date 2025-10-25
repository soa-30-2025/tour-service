package client

import (
	"tour-service/proto/stakeholder"

	"google.golang.org/grpc"
)

type PositionClient struct {
	client stakeholder.StakeholderClient
	conn   *grpc.ClientConn
}

func NewPositionClient(address string) (stakeholder.StakeholderClient, *grpc.ClientConn, error) {
	conn, err := grpc.Dial(address, grpc.WithInsecure())
	if err != nil {
		return nil, nil, err
	}
	client := stakeholder.NewStakeholderClient(conn)
	return client, conn, nil
}