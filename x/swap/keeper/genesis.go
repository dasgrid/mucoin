package keeper

import (
	"context"

	"cosmossdk.io/collections"

	"mucoin/x/swap/types"
)

// InitGenesis initializes x/swap state from genesis.
func (k Keeper) InitGenesis(
	ctx context.Context,
	genState types.GenesisState,
) error {
	if err := genState.Validate(); err != nil {
		return err
	}

	if err := k.Params.Set(
		ctx,
		genState.Params,
	); err != nil {
		return err
	}

	if err := k.PoolSeq.Set(
		ctx,
		genState.PoolSeq,
	); err != nil {
		return err
	}

	for _, pool := range genState.PoolList {
		if err := k.Pool.Set(
			ctx,
			pool.Id,
			pool,
		); err != nil {
			return err
		}

		if err := k.PoolByServer.Set(
			ctx,
			pool.ServerId,
			pool.Id,
		); err != nil {
			return err
		}

		if err := k.PoolByDenom.Set(
			ctx,
			pool.TokenDenom,
			pool.Id,
		); err != nil {
			return err
		}
	}

	for _, position := range genState.LiquidityPositionList {
		if err := k.LiquidityPosition.Set(
			ctx,
			collections.Join(
				position.PoolId,
				position.Provider,
			),
			position.Shares,
		); err != nil {
			return err
		}

		if err := k.LiquidityByProvider.Set(
			ctx,
			collections.Join(
				position.Provider,
				position.PoolId,
			),
		); err != nil {
			return err
		}
	}

	for _, fee := range genState.ProtocolFeeList {
		if err := k.ProtocolFees.Set(
			ctx,
			fee.Denom,
			fee.Amount,
		); err != nil {
			return err
		}
	}

	return nil
}

// ExportGenesis exports the complete x/swap state.
func (k Keeper) ExportGenesis(
	ctx context.Context,
) (*types.GenesisState, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	poolSeq, err := k.PoolSeq.Get(ctx)
	if err != nil {
		return nil, err
	}

	genState := &types.GenesisState{
		Params:                params,
		PoolSeq:               poolSeq,
		PoolList:              []types.Pool{},
		LiquidityPositionList: []types.LiquidityPosition{},
		ProtocolFeeList:       []types.ProtocolFee{},
	}

	if err := k.Pool.Walk(
		ctx,
		nil,
		func(
			id uint64,
			pool types.Pool,
		) (bool, error) {
			genState.PoolList = append(
				genState.PoolList,
				pool,
			)

			return false, nil
		},
	); err != nil {
		return nil, err
	}

	if err := k.LiquidityPosition.Walk(
		ctx,
		nil,
		func(
			key collections.Pair[uint64, string],
			shares string,
		) (bool, error) {
			genState.LiquidityPositionList = append(
				genState.LiquidityPositionList,
				types.LiquidityPosition{
					PoolId:   key.K1(),
					Provider: key.K2(),
					Shares:   shares,
				},
			)

			return false, nil
		},
	); err != nil {
		return nil, err
	}

	if err := k.ProtocolFees.Walk(
		ctx,
		nil,
		func(
			denom string,
			amount string,
		) (bool, error) {
			genState.ProtocolFeeList = append(
				genState.ProtocolFeeList,
				types.ProtocolFee{
					Denom:  denom,
					Amount: amount,
				},
			)

			return false, nil
		},
	); err != nil {
		return nil, err
	}

	return genState, nil
}
