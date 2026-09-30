package keeper_test

import (
	"testing"

	"cosmossdk.io/collections"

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

func TestInitGenesisRebuildsRewardIndexes(t *testing.T) {
	f := initFixture(t)

	reward := types.Reward{
		Id:            1,
		Wallet:        "muc1q883l2j0esjtcq6pz8ue4hvm9wnz5cfqyw4f80",
		Character:     "TestChar",
		Amount:        1000000,
		Reason:        "test",
		Reference:     "genesis-index-test-1",
		CreatedHeight: 100,
		CreatedAt:     1,
		Issuer:        "muc1q883l2j0esjtcq6pz8ue4hvm9wnz5cfqyw4f80",
	}

	genesis := types.GenesisState{
		Params:      types.DefaultParams(),
		RewardList:  []types.Reward{reward},
		RewardCount: 2,
	}

	require.NoError(t, f.keeper.InitGenesis(f.ctx, genesis))

	storedReward, err := f.keeper.Reward.Get(f.ctx, reward.Id)
	require.NoError(t, err)
	require.Equal(t, reward, storedReward)

	rewardID, err := f.keeper.RewardReference.Get(f.ctx, reward.Reference)
	require.NoError(t, err)
	require.Equal(t, reward.Id, rewardID)

	hasWalletIndex, err := f.keeper.RewardByWallet.Has(
		f.ctx,
		collections.Join(reward.Wallet, reward.Id),
	)
	require.NoError(t, err)
	require.True(t, hasWalletIndex)

	hasCharacterIndex, err := f.keeper.RewardByCharacter.Has(
		f.ctx,
		collections.Join(reward.Character, reward.Id),
	)
	require.NoError(t, err)
	require.True(t, hasCharacterIndex)
}
