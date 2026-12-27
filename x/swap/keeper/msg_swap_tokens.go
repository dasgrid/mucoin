package keeper

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/swap/types"
)

// tokenRoute returns the pools that connect two server tokens through MUC.
func (k Keeper) tokenRoute(
	ctx context.Context,
	inputDenom string,
	outputDenom string,
) (inputPoolID uint64, outputPoolID uint64, err error) {
	if inputDenom == outputDenom {
		return 0, 0, errorsmod.Wrap(
			types.ErrInvalidSwapDenom,
			"input and output tokens must be different",
		)
	}

	poolByDenom := func(denom string) (uint64, error) {
		if denom == "" || denom == types.BaseDenom {
			return 0, errorsmod.Wrapf(
				types.ErrInvalidSwapDenom,
				"%q is not a server token",
				denom,
			)
		}

		id, err := k.PoolByDenom.Get(ctx, denom)
		if errors.Is(err, collections.ErrNotFound) {
			return 0, errorsmod.Wrapf(
				types.ErrPoolNotFound,
				"no pool for %s",
				denom,
			)
		}

		return id, err
	}

	if inputPoolID, err = poolByDenom(inputDenom); err != nil {
		return 0, 0, err
	}

	if outputPoolID, err = poolByDenom(outputDenom); err != nil {
		return 0, 0, err
	}

	return inputPoolID, outputPoolID, nil
}

// SwapTokens exchanges one server token for another through MUC. It runs two
// regular swaps, so each pool charges its fee and emits its swap_exact_in
// event. Any error reverts the whole message.
func (k msgServer) SwapTokens(
	ctx context.Context,
	req *types.MsgSwapTokens,
) (*types.MsgSwapTokensResponse, error) {
	if req == nil {
		return nil, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"request cannot be nil",
		)
	}

	inputDenom := strings.TrimSpace(req.InputDenom)
	outputDenom := strings.TrimSpace(req.OutputDenom)

	// Two pools are involved, so a real minimum output is mandatory.
	minAmountOut, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.MinAmountOut),
	)
	if !ok || !minAmountOut.IsPositive() {
		return nil, errorsmod.Wrap(
			types.ErrInvalidAmount,
			"minimum output amount must be positive",
		)
	}

	inputPoolID, outputPoolID, err := k.tokenRoute(ctx, inputDenom, outputDenom)
	if err != nil {
		return nil, err
	}

	// Keep the two swaps atomic even for callers that ignore the error.
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	cacheCtx, commit := sdkCtx.CacheContext()

	first, err := k.SwapExactIn(cacheCtx, &types.MsgSwapExactIn{
		Creator:      req.Creator,
		PoolId:       inputPoolID,
		InputDenom:   inputDenom,
		AmountIn:     req.AmountIn,
		MinAmountOut: "0",
	})
	if err != nil {
		return nil, err
	}

	second, err := k.SwapExactIn(cacheCtx, &types.MsgSwapExactIn{
		Creator:      req.Creator,
		PoolId:       outputPoolID,
		InputDenom:   types.BaseDenom,
		AmountIn:     first.AmountOut,
		MinAmountOut: minAmountOut.String(),
	})
	if err != nil {
		return nil, err
	}

	commit()

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"swap_tokens",
		sdk.NewAttribute("trader", strings.TrimSpace(req.Creator)),
		sdk.NewAttribute("input_pool_id", fmt.Sprintf("%d", inputPoolID)),
		sdk.NewAttribute("output_pool_id", fmt.Sprintf("%d", outputPoolID)),
		sdk.NewAttribute("input_denom", inputDenom),
		sdk.NewAttribute("amount_in", strings.TrimSpace(req.AmountIn)),
		sdk.NewAttribute("muc_amount", first.AmountOut),
		sdk.NewAttribute("output_denom", outputDenom),
		sdk.NewAttribute("amount_out", second.AmountOut),
	))

	return &types.MsgSwapTokensResponse{
		AmountOut: second.AmountOut,
		MucAmount: first.AmountOut,
		InputFee:  first.TotalFee,
		MucFee:    second.TotalFee,
	}, nil
}
