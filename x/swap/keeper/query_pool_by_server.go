package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/swap/types"
)

func (q queryServer) PoolByServer(
	ctx context.Context,
	req *types.QueryPoolByServerRequest,
) (*types.QueryPoolResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	if req.ServerId == 0 {
		return nil, status.Error(
			codes.InvalidArgument,
			"server id must be greater than zero",
		)
	}

	poolID, err := q.k.PoolByServer.Get(
		ctx,
		req.ServerId,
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

	pool, err := q.k.Pool.Get(
		ctx,
		poolID,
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
