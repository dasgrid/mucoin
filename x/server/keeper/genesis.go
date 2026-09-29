package keeper

import (
	"context"

	"cosmossdk.io/collections"

	"mucoin/x/server/types"
)

// InitGenesis initializes x/server state from genesis.
func (k Keeper) InitGenesis(
	ctx context.Context,
	genState types.GenesisState,
) error {
	for _, server := range genState.ServerList {
		if err := k.Server.Set(ctx, server.Id, server); err != nil {
			return err
		}

		normalizedName := types.NormalizeServerName(server.Name)

		if err := k.ServerByName.Set(
			ctx,
			normalizedName,
			server.Id,
		); err != nil {
			return err
		}

		if err := k.ServerByOwner.Set(
			ctx,
			collections.Join(server.Owner, server.Id),
		); err != nil {
			return err
		}

		if err := k.ServerByStatus.Set(
			ctx,
			collections.Join(server.Status.String(), server.Id),
		); err != nil {
			return err
		}
	}

	if err := k.ServerSeq.Set(ctx, genState.ServerCount); err != nil {
		return err
	}

	return k.Params.Set(ctx, genState.Params)
}

// ExportGenesis exports the complete x/server state.
func (k Keeper) ExportGenesis(
	ctx context.Context,
) (*types.GenesisState, error) {
	var err error

	genesis := types.DefaultGenesis()

	genesis.Params, err = k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	err = k.Server.Walk(
		ctx,
		nil,
		func(_ uint64, server types.Server) (bool, error) {
			genesis.ServerList = append(genesis.ServerList, server)
			return false, nil
		},
	)
	if err != nil {
		return nil, err
	}

	genesis.ServerCount, err = k.ServerSeq.Peek(ctx)
	if err != nil {
		return nil, err
	}

	return genesis, nil
}
