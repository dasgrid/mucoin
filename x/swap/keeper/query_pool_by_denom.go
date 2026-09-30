package keeper

import (
	"context"
	"errors"
	"strings"

	"cosmossdk.io/collections"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/swap/types"
)

func (q queryServer) PoolByDenom(
	ctx context.Context,
	req *types.QueryPoolByDenomRequest,
) (*types.QueryPoolResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	denom := strings.TrimSpace(
		req.Denom,
	)

	if denom == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"denom cannot be empty",
		)
	}

	poolID, err := q.k.PoolByDenom.Get(
		ctx,
		denom,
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
