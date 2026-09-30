package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/swap/types"
)

func (q queryServer) Pool(
	ctx context.Context,
	req *types.QueryPoolRequest,
) (*types.QueryPoolResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	if req.Id == 0 {
		return nil, status.Error(
			codes.InvalidArgument,
			"pool id must be greater than zero",
		)
	}

	pool, err := q.k.Pool.Get(
		ctx,
		req.Id,
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, sdkerrors.ErrKeyNotFound
		}

		return nil, status.Error(
			codes.Internal,
			"internal error",
		)
	}

	return &types.QueryPoolResponse{
		Pool: pool,
	}, nil
}

func (q queryServer) Pools(
	ctx context.Context,
	req *types.QueryPoolsRequest,
) (*types.QueryPoolsResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	pools, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.Pool,
		req.Pagination,
		func(
			_ uint64,
			pool types.Pool,
		) (types.Pool, error) {
			return pool, nil
		},
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return &types.QueryPoolsResponse{
		Pools:      pools,
		Pagination: pageRes,
	}, nil
}
