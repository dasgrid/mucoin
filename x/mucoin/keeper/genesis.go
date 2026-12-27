package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"

	"mucoin/x/mucoin/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func (k Keeper) InitGenesis(ctx context.Context, genState types.GenesisState) error {
	for _, elem := range genState.RewardList {
		if err := k.Reward.Set(ctx, elem.Id, elem); err != nil {
			return err
		}

		if err := k.RewardReference.Set(ctx, elem.Reference, elem.Id); err != nil {
			return err
		}

		if err := k.RewardByWallet.Set(
			ctx,
			collections.Join(elem.Wallet, elem.Id),
		); err != nil {
			return err
		}

		if err := k.RewardByCharacter.Set(
			ctx,
			collections.Join(elem.Character, elem.Id),
		); err != nil {
			return err
		}
	}

	if err := k.RewardSeq.Set(ctx, genState.RewardCount); err != nil {
		return err
	}

	if err := k.RewardPeriod.Set(ctx, genState.RewardPeriod); err != nil {
		return err
	}

	return k.Params.Set(ctx, genState.Params)
}

// ExportGenesis returns the module's exported genesis.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	var err error

	genesis := types.DefaultGenesis()
	genesis.Params, err = k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	err = k.Reward.Walk(ctx, nil, func(key uint64, elem types.Reward) (bool, error) {
		genesis.RewardList = append(genesis.RewardList, elem)
		return false, nil
	})
	if err != nil {
		return nil, err
	}

	genesis.RewardCount, err = k.RewardSeq.Peek(ctx)
	if err != nil {
		return nil, err
	}

	genesis.RewardPeriod, err = k.RewardPeriod.Get(ctx)
	if err != nil && !errors.Is(err, collections.ErrNotFound) {
		return nil, err
	}

	return genesis, nil
}
