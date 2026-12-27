package keeper

import (
	"context"
	"errors"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/swap/types"
)

// QuoteTokens quotes a token to token swap. The two pools are always
// different, so chaining both quotes gives the exact result.
func (q queryServer) QuoteTokens(
	ctx context.Context,
	req *types.QueryQuoteTokensRequest,
) (*types.QueryQuoteTokensResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	inputDenom := strings.TrimSpace(req.InputDenom)

	inputPoolID, outputPoolID, err := q.k.tokenRoute(
		ctx,
		inputDenom,
		strings.TrimSpace(req.OutputDenom),
	)
	switch {
	case errors.Is(err, types.ErrPoolNotFound):
		return nil, status.Error(codes.NotFound, err.Error())
	case errors.Is(err, types.ErrInvalidSwapDenom):
		return nil, status.Error(codes.InvalidArgument, err.Error())
	case err != nil:
		return nil, status.Error(codes.Internal, "internal error")
	}

	first, err := q.QuoteExactIn(ctx, &types.QueryQuoteExactInRequest{
		PoolId:     inputPoolID,
		InputDenom: inputDenom,
		AmountIn:   req.AmountIn,
	})
	if err != nil {
		return nil, err
	}

	second, err := q.QuoteExactIn(ctx, &types.QueryQuoteExactInRequest{
		PoolId:     outputPoolID,
		InputDenom: types.BaseDenom,
		AmountIn:   first.AmountOut,
	})
	if err != nil {
		return nil, err
	}

	return &types.QueryQuoteTokensResponse{
		AmountOut:    second.AmountOut,
		MucAmount:    first.AmountOut,
		InputFee:     first.TotalFee,
		MucFee:       second.TotalFee,
		InputPoolId:  inputPoolID,
		OutputPoolId: outputPoolID,
	}, nil
}
