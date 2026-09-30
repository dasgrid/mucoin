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

func (k msgServer) AddLiquidity(
	ctx context.Context,
	req *types.MsgAddLiquidity,
) (*types.MsgAddLiquidityResponse, error) {
	validated, err := k.validateAddLiquidityRequest(
		ctx,
		req,
	)
	if err != nil {
		return nil, err
	}

	creator := sdk.AccAddress(
		validated.Creator,
	)

	coins := sdk.NewCoins(
		sdk.NewCoin(
			types.BaseDenom,
			validated.MucAmount,
		),
		sdk.NewCoin(
			validated.Pool.TokenDenom,
			validated.TokenAmount,
		),
	)

	if err := k.bankKeeper.SendCoinsFromAccountToModule(
		ctx,
		creator,
		types.ModuleName,
		coins,
	); err != nil {
		return nil, err
	}

	reserveMuc, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(validated.Pool.ReserveMuc),
	)
	if !ok {
		return nil, fmt.Errorf("invalid stored MUC reserve")
	}

	reserveToken, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(validated.Pool.ReserveToken),
	)
	if !ok {
		return nil, fmt.Errorf("invalid stored token reserve")
	}

	totalShares, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(validated.Pool.TotalShares),
	)
	if !ok {
		return nil, fmt.Errorf("invalid stored total shares")
	}

	pool := validated.Pool

	pool.ReserveMuc = reserveMuc.
		Add(validated.MucAmount).
		String()

	pool.ReserveToken = reserveToken.
		Add(validated.TokenAmount).
		String()

	pool.TotalShares = totalShares.
		Add(validated.Shares).
		String()

	if err := k.Pool.Set(
		ctx,
		pool.Id,
		pool,
	); err != nil {
		return nil, err
	}

	creatorString, err := k.addressCodec.BytesToString(
		validated.Creator,
	)
	if err != nil {
		return nil, err
	}

	positionKey := collections.Join(
		pool.Id,
		creatorString,
	)

	currentShares := sdkmath.ZeroInt()

	currentSharesString, err :=
		k.LiquidityPosition.Get(
			ctx,
			positionKey,
		)

	if err == nil {
		currentShares, ok =
			sdkmath.NewIntFromString(
				strings.TrimSpace(
					currentSharesString,
				),
			)

		if !ok || currentShares.IsNegative() {
			return nil, fmt.Errorf(
				"invalid stored liquidity position",
			)
		}
	} else if !errors.Is(err, collections.ErrNotFound) {
		return nil, err
	}

	newPositionShares := currentShares.Add(
		validated.Shares,
	)

	if err := k.LiquidityPosition.Set(
		ctx,
		positionKey,
		newPositionShares.String(),
	); err != nil {
		return nil, err
	}

	if err := k.LiquidityByProvider.Set(
		ctx,
		collections.Join(
			creatorString,
			pool.Id,
		),
	); err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent(
			"swap_liquidity_added",
			sdk.NewAttribute(
				"pool_id",
				fmt.Sprintf("%d", pool.Id),
			),
			sdk.NewAttribute(
				"provider",
				creatorString,
			),
			sdk.NewAttribute(
				"muc_amount",
				validated.MucAmount.String(),
			),
			sdk.NewAttribute(
				"token_amount",
				validated.TokenAmount.String(),
			),
			sdk.NewAttribute(
				"shares",
				validated.Shares.String(),
			),
		),
	)

	return &types.MsgAddLiquidityResponse{
		Shares:      validated.Shares.String(),
		MucAmount:   validated.MucAmount.String(),
		TokenAmount: validated.TokenAmount.String(),
	}, nil
}
