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

func (q queryServer) QuoteExactIn(
	ctx context.Context,
	req *types.QueryQuoteExactInRequest,
) (*types.QueryQuoteExactInResponse, error) {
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
			"internal error",
		)
	}

	inputDenom := strings.TrimSpace(
		req.InputDenom,
	)

	if inputDenom != types.BaseDenom &&
		inputDenom != pool.TokenDenom {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid input denom for pool",
		)
	}

	amountIn, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(
			req.AmountIn,
		),
	)
	if !ok || !amountIn.IsPositive() {
		return nil, status.Error(
			codes.InvalidArgument,
			"amount_in must be a positive integer",
		)
	}

	reserveMuc, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(
			pool.ReserveMuc,
		),
	)
	if !ok || !reserveMuc.IsPositive() {
		return nil, status.Error(
			codes.Internal,
			"pool has invalid MUC reserve",
		)
	}

	reserveToken, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(
			pool.ReserveToken,
		),
	)
	if !ok || !reserveToken.IsPositive() {
		return nil, status.Error(
			codes.Internal,
			"pool has invalid token reserve",
		)
	}

	params, err := q.k.Params.Get(ctx)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			"internal error",
		)
	}

	if err := params.Validate(); err != nil {
		return nil, status.Error(
			codes.Internal,
			"invalid swap parameters",
		)
	}

	var reserveIn sdkmath.Int
	var reserveOut sdkmath.Int
	var outputDenom string

	if inputDenom == types.BaseDenom {
		reserveIn = reserveMuc
		reserveOut = reserveToken
		outputDenom = pool.TokenDenom
	} else {
		reserveIn = reserveToken
		reserveOut = reserveMuc
		outputDenom = types.BaseDenom
	}

	calculation, err := calculateSwapExactIn(
		amountIn,
		reserveIn,
		reserveOut,
		params.SwapFeeBps,
		params.ProtocolFeeBps,
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			err.Error(),
		)
	}

	return &types.QueryQuoteExactInResponse{
		OutputDenom: outputDenom,
		AmountOut:   calculation.AmountOut.String(),

		TotalFee:    calculation.TotalFee.String(),
		ProtocolFee: calculation.ProtocolFee.String(),
		LpFee:       calculation.LPFee.String(),

		EffectiveInput: calculation.EffectiveInput.String(),
	}, nil
}
