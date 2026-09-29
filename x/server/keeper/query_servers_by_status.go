package keeper

import (
	"context"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/server/types"
)

func (q queryServer) ServersByStatus(
	ctx context.Context,
	req *types.QueryServersByStatusRequest,
) (*types.QueryServersByStatusResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	if req.Status == types.ServerStatus_SERVER_STATUS_UNSPECIFIED {
		return nil, status.Error(
			codes.InvalidArgument,
			"server status is required",
		)
	}

	servers, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.ServerByStatus,
		req.Pagination,
		func(
			key collections.Pair[string, uint64],
			_ collections.NoValue,
		) (types.Server, error) {
			return q.k.Server.Get(ctx, key.K2())
		},
		query.WithCollectionPaginationPairPrefix[string, uint64](
			req.Status.String(),
		),
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return &types.QueryServersByStatusResponse{
		Servers:    servers,
		Pagination: pageRes,
	}, nil
}
