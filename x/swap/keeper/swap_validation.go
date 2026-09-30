package keeper

import (
	"context"
	"errors"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"

	"mucoin/x/swap/types"
)

type validatedSwapExactIn struct {
	Creator []byte
	Pool    types.Pool

	InputDenom  string
	OutputDenom string

	AmountIn  sdkmath.Int
	AmountOut sdkmath.Int

	TotalFee    sdkmath.Int
	ProtocolFee sdkmath.Int
	LPFee       sdkmath.Int

	NewReserveMuc   sdkmath.Int
	NewReserveToken sdkmath.Int
}

func (k Keeper) validateSwapExactInRequest(
	ctx context.Context,
	req *types.MsgSwapExactIn,
) (validatedSwapExactIn, error) {
	if req == nil {
		return validatedSwapExactIn{}, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"request cannot be nil",
		)
	}

	creatorString := strings.TrimSpace(req.Creator)
	if creatorString == "" {
		return validatedSwapExactIn{}, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"creator cannot be empty",
		)
	}

	creator, err := k.addressCodec.StringToBytes(
		creatorString,
	)
	if err != nil {
		return validatedSwapExactIn{}, errorsmod.Wrapf(
			types.ErrInvalidRequest,
			"invalid creator address: %s",
			err,
		)
	}

	if req.PoolId == 0 {
		return validatedSwapExactIn{}, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"pool id must be greater than zero",
		)
	}

	pool, err := k.Pool.Get(
		ctx,
		req.PoolId,
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return validatedSwapExactIn{}, errorsmod.Wrapf(
				types.ErrPoolNotFound,
				"pool %d does not exist",
				req.PoolId,
			)
		}

		return validatedSwapExactIn{}, err
	}

	inputDenom := strings.TrimSpace(
		req.InputDenom,
	)

	if inputDenom != types.BaseDenom &&
		inputDenom != pool.TokenDenom {
		return validatedSwapExactIn{}, errorsmod.Wrapf(
			types.ErrInvalidSwapDenom,
			"input denom %q is not valid for pool %d",
			inputDenom,
			pool.Id,
		)
	}

	amountIn, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.AmountIn),
	)
	if !ok || !amountIn.IsPositive() {
		return validatedSwapExactIn{}, errorsmod.Wrapf(
			types.ErrInvalidAmount,
			"invalid input amount: %q",
			req.AmountIn,
		)
	}

	minAmountOut, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.MinAmountOut),
	)
	if !ok || minAmountOut.IsNegative() {
		return validatedSwapExactIn{}, errorsmod.Wrapf(
			types.ErrInvalidAmount,
			"invalid minimum output amount: %q",
			req.MinAmountOut,
		)
	}

	reserveMuc, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(pool.ReserveMuc),
	)
	if !ok || !reserveMuc.IsPositive() {
		return validatedSwapExactIn{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			"pool has invalid MUC reserve",
		)
	}

	reserveToken, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(pool.ReserveToken),
	)
	if !ok || !reserveToken.IsPositive() {
		return validatedSwapExactIn{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			"pool has invalid token reserve",
		)
	}

	params, err := k.Params.Get(ctx)
	if err != nil {
		return validatedSwapExactIn{}, err
	}

	if err := params.Validate(); err != nil {
		return validatedSwapExactIn{}, err
	}

	var reserveIn sdkmath.Int
	var reserveOut sdkmath.Int
	var outputDenom string

	inputIsMuc := inputDenom == types.BaseDenom

	if inputIsMuc {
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
		return validatedSwapExactIn{}, errorsmod.Wrap(
			types.ErrInsufficientLiquidity,
			err.Error(),
		)
	}

	if calculation.AmountOut.LT(minAmountOut) {
		return validatedSwapExactIn{}, errorsmod.Wrapf(
			types.ErrSlippage,
			"output %s%s is below minimum %s%s",
			calculation.AmountOut.String(),
			outputDenom,
			minAmountOut.String(),
			outputDenom,
		)
	}

	spendable := k.bankKeeper.SpendableCoins(
		ctx,
		creator,
	)

	if spendable.AmountOf(inputDenom).LT(
		amountIn,
	) {
		return validatedSwapExactIn{}, errorsmod.Wrapf(
			types.ErrInsufficientFunds,
			"insufficient %s balance",
			inputDenom,
		)
	}

	// The protocol fee is held separately from pool reserves.
	//
	// Pool input reserve receives:
	// amountIn - protocolFee
	poolInputIncrease := amountIn.Sub(
		calculation.ProtocolFee,
	)

	newReserveMuc := reserveMuc
	newReserveToken := reserveToken

	if inputIsMuc {
		newReserveMuc = reserveMuc.Add(
			poolInputIncrease,
		)

		newReserveToken = reserveToken.Sub(
			calculation.AmountOut,
		)
	} else {
		newReserveToken = reserveToken.Add(
			poolInputIncrease,
		)

		newReserveMuc = reserveMuc.Sub(
			calculation.AmountOut,
		)
	}

	if !newReserveMuc.IsPositive() ||
		!newReserveToken.IsPositive() {
		return validatedSwapExactIn{}, errorsmod.Wrap(
			types.ErrInsufficientLiquidity,
			"swap would exhaust pool reserve",
		)
	}

	return validatedSwapExactIn{
		Creator: creator,
		Pool:    pool,

		InputDenom:  inputDenom,
		OutputDenom: outputDenom,

		AmountIn:  amountIn,
		AmountOut: calculation.AmountOut,

		TotalFee:    calculation.TotalFee,
		ProtocolFee: calculation.ProtocolFee,
		LPFee:       calculation.LPFee,

		NewReserveMuc:   newReserveMuc,
		NewReserveToken: newReserveToken,
	}, nil
}
