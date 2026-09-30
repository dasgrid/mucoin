package keeper

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"cosmossdk.io/collections"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/swap/types"
)

func (k msgServer) RemoveLiquidity(
	ctx context.Context,
	req *types.MsgRemoveLiquidity,
) (*types.MsgRemoveLiquidityResponse, error) {
	validated, err := k.validateRemoveLiquidityRequest(
		ctx,
		req,
	)
	if err != nil {
		return nil, err
	}

	creatorString, err := k.addressCodec.BytesToString(
		validated.Creator,
	)
	if err != nil {
		return nil, err
	}

	positionKey := collections.Join(
		validated.Pool.Id,
		creatorString,
	)

	currentSharesString, err :=
		k.LiquidityPosition.Get(
			ctx,
			positionKey,
		)
	if err != nil {
		return nil, err
	}

	currentShares, ok :=
		sdkmath.NewIntFromString(
			strings.TrimSpace(
				currentSharesString,
			),
		)
	if !ok {
		return nil, fmt.Errorf(
			"invalid stored liquidity position",
		)
	}

	reserveMuc, ok :=
		sdkmath.NewIntFromString(
			strings.TrimSpace(
				validated.Pool.ReserveMuc,
			),
		)
	if !ok {
		return nil, fmt.Errorf(
			"invalid stored MUC reserve",
		)
	}

	reserveToken, ok :=
		sdkmath.NewIntFromString(
			strings.TrimSpace(
				validated.Pool.ReserveToken,
			),
		)
	if !ok {
		return nil, fmt.Errorf(
			"invalid stored token reserve",
		)
	}

	totalShares, ok :=
		sdkmath.NewIntFromString(
			strings.TrimSpace(
				validated.Pool.TotalShares,
			),
		)
	if !ok {
		return nil, fmt.Errorf(
			"invalid stored total shares",
		)
	}

	remainingPosition := currentShares.Sub(
		validated.Shares,
	)

	pool := validated.Pool

	pool.ReserveMuc = reserveMuc.
		Sub(validated.MucAmount).
		String()

	pool.ReserveToken = reserveToken.
		Sub(validated.TokenAmount).
		String()

	pool.TotalShares = totalShares.
		Sub(validated.Shares).
		String()

	recipient := sdk.AccAddress(
		validated.Creator,
	)

	coins := sdk.NewCoins(
		sdk.NewCoin(
			types.BaseDenom,
			validated.MucAmount,
		),
		sdk.NewCoin(
			pool.TokenDenom,
			validated.TokenAmount,
		),
	)

	if err := k.bankKeeper.SendCoinsFromModuleToAccount(
		ctx,
		types.ModuleName,
		recipient,
		coins,
	); err != nil {
		return nil, err
	}

	if err := k.Pool.Set(
		ctx,
		pool.Id,
		pool,
	); err != nil {
		return nil, err
	}

	if remainingPosition.IsZero() {
		if err := k.LiquidityPosition.Remove(
			ctx,
			positionKey,
		); err != nil &&
			!errors.Is(
				err,
				collections.ErrNotFound,
			) {
			return nil, err
		}

		if err := k.LiquidityByProvider.Remove(
			ctx,
			collections.Join(
				creatorString,
				pool.Id,
			),
		); err != nil &&
			!errors.Is(
				err,
				collections.ErrNotFound,
			) {
			return nil, err
		}
	} else {
		if err := k.LiquidityPosition.Set(
			ctx,
			positionKey,
			remainingPosition.String(),
		); err != nil {
			return nil, err
		}
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent(
			"swap_liquidity_removed",
			sdk.NewAttribute(
				"pool_id",
				fmt.Sprintf(
					"%d",
					pool.Id,
				),
			),
			sdk.NewAttribute(
				"provider",
				creatorString,
			),
			sdk.NewAttribute(
				"shares",
				validated.Shares.String(),
			),
			sdk.NewAttribute(
				"muc_amount",
				validated.MucAmount.String(),
			),
			sdk.NewAttribute(
				"token_amount",
				validated.TokenAmount.String(),
			),
		),
	)

	return &types.MsgRemoveLiquidityResponse{
		MucAmount:   validated.MucAmount.String(),
		TokenAmount: validated.TokenAmount.String(),
	}, nil
}
