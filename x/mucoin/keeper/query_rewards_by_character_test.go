package keeper_test

import (
	"context"
	"testing"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/mucoin/keeper"
	"mucoin/x/mucoin/types"
)

func storeCharacterReward(
	t *testing.T,
	f *fixture,
	ctx context.Context,
	reward types.Reward,
) {
	t.Helper()

	require.NoError(
		t,
		f.keeper.Reward.Set(ctx, reward.Id, reward),
	)

	require.NoError(
		t,
		f.keeper.RewardByCharacter.Set(
			ctx,
			collections.Join(reward.Character, reward.Id),
		),
	)
}

func TestRewardsByCharacterQuery(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)

	wallet := testAddress(t, f, 31)
	issuer := testAddress(t, f, 32)

	elfRewards := []types.Reward{
		{
			Id:        0,
			Wallet:    wallet,
			Character: "ElfTest",
			Amount:    1000000,
			Reason:    "event-one",
			Reference: "character-elf-0001",
			Issuer:    issuer,
		},
		{
			Id:        2,
			Wallet:    wallet,
			Character: "ElfTest",
			Amount:    2000000,
			Reason:    "event-two",
			Reference: "character-elf-0002",
			Issuer:    issuer,
		},
		{
			Id:        4,
			Wallet:    wallet,
			Character: "ElfTest",
			Amount:    3000000,
			Reason:    "event-three",
			Reference: "character-elf-0003",
			Issuer:    issuer,
		},
	}

	knightReward := types.Reward{
		Id:        1,
		Wallet:    wallet,
		Character: "Knight",
		Amount:    9000000,
		Reason:    "other-character",
		Reference: "character-knight-0001",
		Issuer:    issuer,
	}

	lowercaseReward := types.Reward{
		Id:        3,
		Wallet:    wallet,
		Character: "elftest",
		Amount:    4000000,
		Reason:    "lowercase-character",
		Reference: "character-lowercase-0001",
		Issuer:    issuer,
	}

	for _, reward := range elfRewards {
		storeCharacterReward(t, f, f.ctx, reward)
	}

	storeCharacterReward(t, f, f.ctx, knightReward)
	storeCharacterReward(t, f, f.ctx, lowercaseReward)

	t.Run("returns only requested character", func(t *testing.T) {
		response, err := qs.RewardsByCharacter(
			f.ctx,
			&types.QueryRewardsByCharacterRequest{
				Character: "ElfTest",
				Pagination: &query.PageRequest{
					Limit:      10,
					CountTotal: true,
				},
			},
		)

		require.NoError(t, err)
		require.EqualExportedValues(t, elfRewards, response.Rewards)
		require.Equal(t, uint64(3), response.Pagination.Total)
	})

	t.Run("supports pagination by key", func(t *testing.T) {
		first, err := qs.RewardsByCharacter(
			f.ctx,
			&types.QueryRewardsByCharacterRequest{
				Character: "ElfTest",
				Pagination: &query.PageRequest{
					Limit: 2,
				},
			},
		)

		require.NoError(t, err)
		require.Len(t, first.Rewards, 2)
		require.NotEmpty(t, first.Pagination.NextKey)

		second, err := qs.RewardsByCharacter(
			f.ctx,
			&types.QueryRewardsByCharacterRequest{
				Character: "ElfTest",
				Pagination: &query.PageRequest{
					Key:   first.Pagination.NextKey,
					Limit: 2,
				},
			},
		)

		require.NoError(t, err)
		require.Len(t, second.Rewards, 1)
		require.Empty(t, second.Pagination.NextKey)

		combined := append(first.Rewards, second.Rewards...)
		require.EqualExportedValues(t, elfRewards, combined)
	})

	t.Run("returns empty list for unknown character", func(t *testing.T) {
		response, err := qs.RewardsByCharacter(
			f.ctx,
			&types.QueryRewardsByCharacterRequest{
				Character: "Unknown",
			},
		)

		require.NoError(t, err)
		require.Empty(t, response.Rewards)
		require.NotNil(t, response.Pagination)
	})

	t.Run("trims character spaces", func(t *testing.T) {
		response, err := qs.RewardsByCharacter(
			f.ctx,
			&types.QueryRewardsByCharacterRequest{
				Character: "  ElfTest  ",
			},
		)

		require.NoError(t, err)
		require.Len(t, response.Rewards, 3)
	})

	t.Run("is case sensitive", func(t *testing.T) {
		response, err := qs.RewardsByCharacter(
			f.ctx,
			&types.QueryRewardsByCharacterRequest{
				Character: "elftest",
			},
		)

		require.NoError(t, err)
		require.Len(t, response.Rewards, 1)
		require.Equal(t, lowercaseReward.Id, response.Rewards[0].Id)
	})

	t.Run("rejects nil request", func(t *testing.T) {
		response, err := qs.RewardsByCharacter(f.ctx, nil)

		require.Nil(t, response)
		require.ErrorIs(
			t,
			err,
			status.Error(codes.InvalidArgument, "invalid request"),
		)
	})

	t.Run("rejects empty character", func(t *testing.T) {
		response, err := qs.RewardsByCharacter(
			f.ctx,
			&types.QueryRewardsByCharacterRequest{
				Character: "   ",
			},
		)

		require.Nil(t, response)
		require.ErrorIs(
			t,
			err,
			status.Error(codes.InvalidArgument, "character is required"),
		)
	})

	t.Run("rejects long character", func(t *testing.T) {
		response, err := qs.RewardsByCharacter(
			f.ctx,
			&types.QueryRewardsByCharacterRequest{
				Character: "Character11",
			},
		)

		require.Nil(t, response)
		require.ErrorIs(
			t,
			err,
			status.Error(codes.InvalidArgument, "invalid character"),
		)
	})
}
