package keeper

import (
	"context"
	"fmt"
	"math"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/swap/types"
)

func (k msgServer) CreatePool(
	ctx context.Context,
	req *types.MsgCreatePool,
) (*types.MsgCreatePoolResponse, error) {
	validated, err := k.validateCreatePoolRequest(
		ctx,
		req,
	)
	if err != nil {
		return nil, err
	}

	poolSeq, err := k.PoolSeq.Get(ctx)
	if err != nil {
		return nil, err
	}

	if poolSeq == math.MaxUint64 {
		return nil, fmt.Errorf(
			"swap pool sequence exhausted",
		)
	}

	poolID := poolSeq + 1

	creator := sdk.AccAddress(
		validated.Creator,
	)

	coins := sdk.NewCoins(
		sdk.NewCoin(
			types.BaseDenom,
			validated.MucAmount,
		),
		sdk.NewCoin(
			validated.TokenDenom,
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

	sdkCtx := sdk.UnwrapSDKContext(ctx)

	pool := types.Pool{
		Id:            poolID,
		ServerId:      validated.ServerID,
		TokenDenom:    validated.TokenDenom,
		ReserveMuc:    validated.MucAmount.String(),
		ReserveToken:  validated.TokenAmount.String(),
		TotalShares:   validated.TotalShares.String(),
		CreatedHeight: sdkCtx.BlockHeight(),
	}

	if err := k.Pool.Set(
		ctx,
		poolID,
		pool,
	); err != nil {
		return nil, err
	}

	if err := k.PoolByServer.Set(
		ctx,
		validated.ServerID,
		poolID,
	); err != nil {
		return nil, err
	}

	if err := k.PoolByDenom.Set(
		ctx,
		validated.TokenDenom,
		poolID,
	); err != nil {
		return nil, err
	}

	creatorString, err := k.addressCodec.BytesToString(
		validated.Creator,
	)
	if err != nil {
		return nil, err
	}

	if err := k.LiquidityPosition.Set(
		ctx,
		collections.Join(
			poolID,
			creatorString,
		),
		validated.CreatorShares.String(),
	); err != nil {
		return nil, err
	}

	if err := k.LiquidityByProvider.Set(
		ctx,
		collections.Join(
			creatorString,
			poolID,
		),
	); err != nil {
		return nil, err
	}

	if err := k.PoolSeq.Set(
		ctx,
		poolID,
	); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent(
			"swap_pool_created",
			sdk.NewAttribute(
				"pool_id",
				fmt.Sprintf("%d", poolID),
			),
			sdk.NewAttribute(
				"server_id",
				fmt.Sprintf(
					"%d",
					validated.ServerID,
				),
			),
			sdk.NewAttribute(
				"token_denom",
				validated.TokenDenom,
			),
			sdk.NewAttribute(
				"creator",
				creatorString,
			),
		),
	)

	return &types.MsgCreatePoolResponse{
		PoolId: poolID,
		Shares: validated.CreatorShares.String(),
	}, nil
}
