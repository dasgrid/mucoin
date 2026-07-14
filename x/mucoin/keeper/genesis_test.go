package keeper_test

import (
	"testing"

	"mucoin/x/mucoin/types"

	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params:      types.DefaultParams(),
		RewardList:  []types.Reward{{Id: 0}, {Id: 1}},
		RewardCount: 2,
	}
	f := initFixture(t)
	err := f.keeper.InitGenesis(f.ctx, genesisState)
	require.NoError(t, err)
	got, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.NotNil(t, got)

	require.EqualExportedValues(t, genesisState.Params, got.Params)
	require.EqualExportedValues(t, genesisState.RewardList, got.RewardList)
	require.Equal(t, genesisState.RewardCount, got.RewardCount)

}
