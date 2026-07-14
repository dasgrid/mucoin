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

func storeWalletReward(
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
		f.keeper.RewardByWallet.Set(
			ctx,
			collections.Join(reward.Wallet, reward.Id),
		),
	)
}

func TestRewardsByWalletQuery(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)

	walletA := testAddress(t, f, 21)
	walletB := testAddress(t, f, 22)

	rewardsA := []types.Reward{
		{
			Id:        0,
			Wallet:    walletA,
			Character: "ElfOne",
			Amount:    1000000,
			Reason:    "event-one",
			Reference: "wallet-a-0001",
			Issuer:    testAddress(t, f, 23),
		},
		{
			Id:        2,
			Wallet:    walletA,
			Character: "ElfTwo",
			Amount:    2000000,
			Reason:    "event-two",
			Reference: "wallet-a-0002",
			Issuer:    testAddress(t, f, 23),
		},
		{
			Id:        4,
			Wallet:    walletA,
			Character: "ElfThree",
			Amount:    3000000,
			Reason:    "event-three",
			Reference: "wallet-a-0003",
			Issuer:    testAddress(t, f, 23),
		},
	}

	rewardB := types.Reward{
		Id:        1,
		Wallet:    walletB,
		Character: "Knight",
		Amount:    9000000,
		Reason:    "other-wallet",
		Reference: "wallet-b-0001",
		Issuer:    testAddress(t, f, 23),
	}

	for _, reward := range rewardsA {
		storeWalletReward(t, f, f.ctx, reward)
	}
	storeWalletReward(t, f, f.ctx, rewardB)

	t.Run("returns only requested wallet", func(t *testing.T) {
		response, err := qs.RewardsByWallet(
			f.ctx,
			&types.QueryRewardsByWalletRequest{
				Wallet: walletA,
				Pagination: &query.PageRequest{
					Limit:      10,
					CountTotal: true,
				},
			},
		)

		require.NoError(t, err)
		require.EqualExportedValues(t, rewardsA, response.Rewards)
		require.Equal(t, uint64(3), response.Pagination.Total)
	})

	t.Run("supports pagination by key", func(t *testing.T) {
		first, err := qs.RewardsByWallet(
			f.ctx,
			&types.QueryRewardsByWalletRequest{
				Wallet: walletA,
				Pagination: &query.PageRequest{
					Limit: 2,
				},
			},
		)

		require.NoError(t, err)
		require.Len(t, first.Rewards, 2)
		require.NotEmpty(t, first.Pagination.NextKey)

		second, err := qs.RewardsByWallet(
			f.ctx,
			&types.QueryRewardsByWalletRequest{
				Wallet: walletA,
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
		require.EqualExportedValues(t, rewardsA, combined)
	})

	t.Run("returns empty list for wallet without rewards", func(t *testing.T) {
		emptyWallet := testAddress(t, f, 24)

		response, err := qs.RewardsByWallet(
			f.ctx,
			&types.QueryRewardsByWalletRequest{
				Wallet: emptyWallet,
			},
		)

		require.NoError(t, err)
		require.Empty(t, response.Rewards)
		require.NotNil(t, response.Pagination)
	})

	t.Run("trims wallet spaces", func(t *testing.T) {
		response, err := qs.RewardsByWallet(
			f.ctx,
			&types.QueryRewardsByWalletRequest{
				Wallet: "  " + walletA + "  ",
			},
		)

		require.NoError(t, err)
		require.Len(t, response.Rewards, 3)
	})

	t.Run("rejects nil request", func(t *testing.T) {
		response, err := qs.RewardsByWallet(f.ctx, nil)

		require.Nil(t, response)
		require.ErrorIs(
			t,
			err,
			status.Error(codes.InvalidArgument, "invalid request"),
		)
	})

	t.Run("rejects empty wallet", func(t *testing.T) {
		response, err := qs.RewardsByWallet(
			f.ctx,
			&types.QueryRewardsByWalletRequest{
				Wallet: "   ",
			},
		)

		require.Nil(t, response)
		require.ErrorIs(
			t,
			err,
			status.Error(codes.InvalidArgument, "wallet is required"),
		)
	})

	t.Run("rejects invalid wallet", func(t *testing.T) {
		response, err := qs.RewardsByWallet(
			f.ctx,
			&types.QueryRewardsByWalletRequest{
				Wallet: "not-a-mucoin-wallet",
			},
		)

		require.Nil(t, response)
		require.ErrorIs(
			t,
			err,
			status.Error(codes.InvalidArgument, "invalid wallet address"),
		)
	})
}
