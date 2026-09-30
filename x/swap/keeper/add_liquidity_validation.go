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

type validatedAddLiquidity struct {
	Creator     []byte
	Pool        types.Pool
	Shares      sdkmath.Int
	MucAmount   sdkmath.Int
	TokenAmount sdkmath.Int
}

func (k Keeper) validateAddLiquidityRequest(
	ctx context.Context,
	req *types.MsgAddLiquidity,
) (validatedAddLiquidity, error) {
	if req == nil {
		return validatedAddLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"request cannot be nil",
		)
	}

	creatorString := strings.TrimSpace(req.Creator)
	if creatorString == "" {
		return validatedAddLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"creator cannot be empty",
		)
	}

	creator, err := k.addressCodec.StringToBytes(
		creatorString,
	)
	if err != nil {
		return validatedAddLiquidity{}, errorsmod.Wrapf(
			types.ErrInvalidRequest,
			"invalid creator address: %s",
			err,
		)
	}

	if req.PoolId == 0 {
		return validatedAddLiquidity{}, errorsmod.Wrap(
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
			return validatedAddLiquidity{}, errorsmod.Wrapf(
				types.ErrPoolNotFound,
				"pool %d does not exist",
				req.PoolId,
			)
		}

		return validatedAddLiquidity{}, err
	}

	maxMuc, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.MaxMucAmount),
	)
	if !ok || !maxMuc.IsPositive() {
		return validatedAddLiquidity{}, errorsmod.Wrapf(
			types.ErrInvalidAmount,
			"invalid max MUC amount: %q",
			req.MaxMucAmount,
		)
	}

	maxToken, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.MaxTokenAmount),
	)
	if !ok || !maxToken.IsPositive() {
		return validatedAddLiquidity{}, errorsmod.Wrapf(
			types.ErrInvalidAmount,
			"invalid max token amount: %q",
			req.MaxTokenAmount,
		)
	}

	minShares, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.MinShares),
	)
	if !ok || !minShares.IsPositive() {
		return validatedAddLiquidity{}, errorsmod.Wrapf(
			types.ErrInvalidAmount,
			"invalid minimum shares: %q",
			req.MinShares,
		)
	}

	reserveMuc, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(pool.ReserveMuc),
	)
	if !ok {
		return validatedAddLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			"pool has invalid MUC reserve",
		)
	}

	reserveToken, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(pool.ReserveToken),
	)
	if !ok {
		return validatedAddLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			"pool has invalid token reserve",
		)
	}

	totalShares, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(pool.TotalShares),
	)
	if !ok {
		return validatedAddLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			"pool has invalid total shares",
		)
	}

	shares, actualMuc, actualToken, err :=
		calculateAddLiquidity(
			maxMuc,
			maxToken,
			reserveMuc,
			reserveToken,
			totalShares,
		)
	if err != nil {
		return validatedAddLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			err.Error(),
		)
	}

	if shares.LT(minShares) {
		return validatedAddLiquidity{}, errorsmod.Wrapf(
			types.ErrSlippage,
			"calculated shares %s are below minimum %s",
			shares.String(),
			minShares.String(),
		)
	}

	spendable := k.bankKeeper.SpendableCoins(
		ctx,
		creator,
	)

	if spendable.AmountOf(types.BaseDenom).LT(
		actualMuc,
	) {
		return validatedAddLiquidity{}, errorsmod.Wrapf(
			types.ErrInsufficientFunds,
			"insufficient %s balance",
			types.BaseDenom,
		)
	}

	if spendable.AmountOf(pool.TokenDenom).LT(
		actualToken,
	) {
		return validatedAddLiquidity{}, errorsmod.Wrapf(
			types.ErrInsufficientFunds,
			"insufficient %s balance",
			pool.TokenDenom,
		)
	}

	return validatedAddLiquidity{
		Creator:     creator,
		Pool:        pool,
		Shares:      shares,
		MucAmount:   actualMuc,
		TokenAmount: actualToken,
	}, nil
}
