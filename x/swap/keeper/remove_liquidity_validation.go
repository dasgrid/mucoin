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

type validatedRemoveLiquidity struct {
	Creator     []byte
	Pool        types.Pool
	Shares      sdkmath.Int
	MucAmount   sdkmath.Int
	TokenAmount sdkmath.Int
}

func (k Keeper) validateRemoveLiquidityRequest(
	ctx context.Context,
	req *types.MsgRemoveLiquidity,
) (validatedRemoveLiquidity, error) {
	if req == nil {
		return validatedRemoveLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"request cannot be nil",
		)
	}

	creatorString := strings.TrimSpace(req.Creator)
	if creatorString == "" {
		return validatedRemoveLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"creator cannot be empty",
		)
	}

	creator, err := k.addressCodec.StringToBytes(
		creatorString,
	)
	if err != nil {
		return validatedRemoveLiquidity{}, errorsmod.Wrapf(
			types.ErrInvalidRequest,
			"invalid creator address: %s",
			err,
		)
	}

	if req.PoolId == 0 {
		return validatedRemoveLiquidity{}, errorsmod.Wrap(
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
			return validatedRemoveLiquidity{}, errorsmod.Wrapf(
				types.ErrPoolNotFound,
				"pool %d does not exist",
				req.PoolId,
			)
		}

		return validatedRemoveLiquidity{}, err
	}

	shares, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.Shares),
	)
	if !ok || !shares.IsPositive() {
		return validatedRemoveLiquidity{}, errorsmod.Wrapf(
			types.ErrInvalidAmount,
			"invalid shares: %q",
			req.Shares,
		)
	}

	minMuc, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.MinMucAmount),
	)
	if !ok || minMuc.IsNegative() {
		return validatedRemoveLiquidity{}, errorsmod.Wrapf(
			types.ErrInvalidAmount,
			"invalid minimum MUC amount: %q",
			req.MinMucAmount,
		)
	}

	minToken, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.MinTokenAmount),
	)
	if !ok || minToken.IsNegative() {
		return validatedRemoveLiquidity{}, errorsmod.Wrapf(
			types.ErrInvalidAmount,
			"invalid minimum token amount: %q",
			req.MinTokenAmount,
		)
	}

	positionKey := collections.Join(
		req.PoolId,
		creatorString,
	)

	positionString, err := k.LiquidityPosition.Get(
		ctx,
		positionKey,
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return validatedRemoveLiquidity{}, errorsmod.Wrap(
				types.ErrInsufficientShares,
				"provider has no liquidity position",
			)
		}

		return validatedRemoveLiquidity{}, err
	}

	positionShares, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(positionString),
	)
	if !ok || positionShares.IsNegative() {
		return validatedRemoveLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			"stored liquidity position is invalid",
		)
	}

	if positionShares.LT(shares) {
		return validatedRemoveLiquidity{}, errorsmod.Wrapf(
			types.ErrInsufficientShares,
			"provider has %s shares but requested %s",
			positionShares.String(),
			shares.String(),
		)
	}

	reserveMuc, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(pool.ReserveMuc),
	)
	if !ok {
		return validatedRemoveLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			"pool has invalid MUC reserve",
		)
	}

	reserveToken, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(pool.ReserveToken),
	)
	if !ok {
		return validatedRemoveLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			"pool has invalid token reserve",
		)
	}

	totalShares, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(pool.TotalShares),
	)
	if !ok {
		return validatedRemoveLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			"pool has invalid total shares",
		)
	}

	mucAmount, tokenAmount, err :=
		calculateRemoveLiquidity(
			shares,
			reserveMuc,
			reserveToken,
			totalShares,
		)
	if err != nil {
		return validatedRemoveLiquidity{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			err.Error(),
		)
	}

	if mucAmount.LT(minMuc) ||
		tokenAmount.LT(minToken) {
		return validatedRemoveLiquidity{}, errorsmod.Wrapf(
			types.ErrSlippage,
			"withdrawal %s%s + %s%s is below minimum",
			mucAmount.String(),
			types.BaseDenom,
			tokenAmount.String(),
			pool.TokenDenom,
		)
	}

	return validatedRemoveLiquidity{
		Creator:     creator,
		Pool:        pool,
		Shares:      shares,
		MucAmount:   mucAmount,
		TokenAmount: tokenAmount,
	}, nil
}
