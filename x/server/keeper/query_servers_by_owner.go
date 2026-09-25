package keeper

import (
	"context"
	"strings"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/server/types"
)

func (q queryServer) ServersByOwner(
	ctx context.Context,
	req *types.QueryServersByOwnerRequest,
) (*types.QueryServersByOwnerResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	owner := strings.TrimSpace(req.Owner)

	if owner == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"owner is required",
		)
	}

	if _, err := q.k.addressCodec.StringToBytes(owner); err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid owner address",
		)
	}

	servers, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.ServerByOwner,
		req.Pagination,
		func(
			key collections.Pair[string, uint64],
			_ collections.NoValue,
		) (types.Server, error) {
			return q.k.Server.Get(ctx, key.K2())
		},
		query.WithCollectionPaginationPairPrefix[string, uint64](owner),
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return &types.QueryServersByOwnerResponse{
		Servers:    servers,
		Pagination: pageRes,
	}, nil
}
