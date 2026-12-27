package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/mucoin/types"
)

// Migrator runs the in-place store migrations of x/mucoin.
type Migrator struct {
	keeper Keeper
}

// NewMigrator returns a Migrator for the keeper.
func NewMigrator(keeper Keeper) Migrator {
	return Migrator{keeper: keeper}
}

// Migrate1to2 adds the reward limits introduced in v0.11.0. The configured
// issuer and the reward history are preserved.
func (m Migrator) Migrate1to2(ctx sdk.Context) error {
	params, err := m.keeper.Params.Get(ctx)
	if err != nil {
		return err
	}

	params.MaxRewardAmount = types.DefaultMaxRewardAmount
	params.DailyRewardLimit = types.DefaultDailyRewardLimit

	if err := params.Validate(); err != nil {
		return err
	}

	return m.keeper.Params.Set(ctx, params)
}
