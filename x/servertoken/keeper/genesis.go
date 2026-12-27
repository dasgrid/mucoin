package keeper

import (
	"context"

	"cosmossdk.io/collections"

	"mucoin/x/servertoken/types"
)

// InitGenesis initializes x/servertoken state from genesis.
func (k Keeper) InitGenesis(
	ctx context.Context,
	genState types.GenesisState,
) error {
	if err := genState.Validate(); err != nil {
		return err
	}

	if err := k.Params.Set(ctx, genState.Params); err != nil {
		return err
	}

	for _, token := range genState.TokenList {
		if err := k.ServerToken.Set(
			ctx,
			token.ServerId,
			token,
		); err != nil {
			return err
		}

		if err := k.TokenByDenom.Set(
			ctx,
			token.Denom,
			token.ServerId,
		); err != nil {
			return err
		}

		if err := k.TokenByAdmin.Set(
			ctx,
			collections.Join(token.Admin, token.ServerId),
		); err != nil {
			return err
		}
	}

	for _, entry := range genState.RewardWallets {
		if err := k.RewardWallet.Set(ctx, entry.ServerId, entry.Wallet); err != nil {
			return err
		}
	}

	for _, reward := range genState.TokenRewards {
		if err := k.storeTokenReward(ctx, reward); err != nil {
			return err
		}
	}

	return k.TokenRewardSeq.Set(ctx, genState.TokenRewardCount)
}

// ExportGenesis exports the complete x/servertoken state.
func (k Keeper) ExportGenesis(
	ctx context.Context,
) (*types.GenesisState, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	genesis := &types.GenesisState{
		Params:    params,
		TokenList: []types.ServerToken{},
	}

	err = k.ServerToken.Walk(
		ctx,
		nil,
		func(
			_ uint64,
			token types.ServerToken,
		) (bool, error) {
			genesis.TokenList = append(
				genesis.TokenList,
				token,
			)

			return false, nil
		},
	)
	if err != nil {
		return nil, err
	}

	err = k.RewardWallet.Walk(ctx, nil, func(serverID uint64, wallet string) (bool, error) {
		genesis.RewardWallets = append(genesis.RewardWallets, types.ServerRewardWallet{
			ServerId: serverID,
			Wallet:   wallet,
		})

		return false, nil
	})
	if err != nil {
		return nil, err
	}

	err = k.TokenReward.Walk(ctx, nil, func(_ uint64, reward types.TokenReward) (bool, error) {
		genesis.TokenRewards = append(genesis.TokenRewards, reward)

		return false, nil
	})
	if err != nil {
		return nil, err
	}

	genesis.TokenRewardCount, err = k.TokenRewardSeq.Peek(ctx)
	if err != nil {
		return nil, err
	}

	return genesis, nil
}
