package keeper

import (
	"context"
	"errors"
	"strings"

	"cosmossdk.io/collections"
	sdkmath "cosmossdk.io/math"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/swap/types"
)

func (q queryServer) SpotPrice(
	ctx context.Context,
	req *types.QuerySpotPriceRequest,
) (*types.QuerySpotPriceResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	if req.PoolId == 0 {
		return nil, status.Error(
			codes.InvalidArgument,
			"pool id must be greater than zero",
		)
	}

	baseDenom := strings.TrimSpace(req.BaseDenom)
	if baseDenom == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"base denom is required",
		)
	}

	pool, err := q.k.Pool.Get(
		ctx,
		req.PoolId,
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, sdkerrors.ErrKeyNotFound
		}

		return nil, status.Error(
			codes.Internal,
			"failed to load pool",
		)
	}

	if baseDenom != types.BaseDenom &&
		baseDenom != pool.TokenDenom {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid base denom for pool",
		)
	}

	reserveMuc, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(pool.ReserveMuc),
	)
	if !ok || !reserveMuc.IsPositive() {
		return nil, status.Error(
			codes.Internal,
			"pool has invalid MUC reserve",
		)
	}

	reserveToken, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(pool.ReserveToken),
	)
	if !ok || !reserveToken.IsPositive() {
		return nil, status.Error(
			codes.Internal,
			"pool has invalid token reserve",
		)
	}

	response := &types.QuerySpotPriceResponse{
		PoolId: req.PoolId,
	}

	if baseDenom == types.BaseDenom {
		response.BaseDenom = types.BaseDenom
		response.QuoteDenom = pool.TokenDenom
		response.BaseAmount = reserveMuc.String()
		response.QuoteAmount = reserveToken.String()
	} else {
		response.BaseDenom = pool.TokenDenom
		response.QuoteDenom = types.BaseDenom
		response.BaseAmount = reserveToken.String()
		response.QuoteAmount = reserveMuc.String()
	}

	return response, nil
}
