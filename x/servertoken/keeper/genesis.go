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

	return nil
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

	return genesis, nil
}
