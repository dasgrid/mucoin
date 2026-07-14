package keeper_test

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"mucoin/x/mucoin/keeper"
	"mucoin/x/mucoin/types"
)

func testAddress(t *testing.T, f *fixture, value byte) string {
	t.Helper()

	address, err := f.addressCodec.BytesToString(bytes.Repeat([]byte{value}, 20))
	require.NoError(t, err)

	return address
}

func testBlockContext(f *fixture) sdk.Context {
	sdkCtx := sdk.UnwrapSDKContext(f.ctx)

	return sdkCtx.
		WithBlockHeight(42).
		WithBlockTime(time.Unix(1783998839, 0).UTC())
}

func validIssueRewardMsg(issuer, wallet string) *types.MsgIssueReward {
	return &types.MsgIssueReward{
		Creator:   issuer,
		Wallet:    wallet,
		Character: "ElfTest",
		Amount:    1000000,
		Reason:    "beta-test",
		Reference: "test-reward-0001",
	}
}

func TestIssueRewardSuccess(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)
	ms := keeper.NewMsgServerImpl(f.keeper)

	issuer := testAddress(t, f, 1)
	wallet := testAddress(t, f, 2)

	require.NoError(
		t,
		f.keeper.Params.Set(f.ctx, types.NewParams(issuer)),
	)

	sdkCtx := testBlockContext(f)
	ctx := sdk.WrapSDKContext(sdkCtx)

	response, err := ms.IssueReward(
		ctx,
		validIssueRewardMsg(issuer, wallet),
	)
	require.NoError(t, err)
	require.Equal(t, uint64(0), response.Id)

	require.Equal(t, 1, bankKeeper.calls)
	require.Equal(t, types.ModuleName, bankKeeper.moduleName)
	require.Equal(t, wallet, bankKeeper.recipient.String())
	require.Equal(
		t,
		sdk.NewCoins(sdk.NewInt64Coin("umuc", 1000000)),
		bankKeeper.coins,
	)

	reward, err := f.keeper.Reward.Get(ctx, response.Id)
	require.NoError(t, err)

	require.Equal(t, uint64(0), reward.Id)
	require.Equal(t, wallet, reward.Wallet)
	require.Equal(t, "ElfTest", reward.Character)
	require.Equal(t, uint64(1000000), reward.Amount)
	require.Equal(t, "beta-test", reward.Reason)
	require.Equal(t, "test-reward-0001", reward.Reference)
	require.Equal(t, uint64(42), reward.CreatedHeight)
	require.Equal(t, int64(1783998839), reward.CreatedAt)
	require.Equal(t, issuer, reward.Issuer)

	rewardID, err := f.keeper.RewardReference.Get(
		ctx,
		"test-reward-0001",
	)
	require.NoError(t, err)
	require.Equal(t, response.Id, rewardID)

	indexed, err := f.keeper.RewardByWallet.Has(
		ctx,
		collections.Join(wallet, response.Id),
	)
	require.NoError(t, err)
	require.True(t, indexed)

	indexedByCharacter, err := f.keeper.RewardByCharacter.Has(
		ctx,
		collections.Join("ElfTest", response.Id),
	)
	require.NoError(t, err)
	require.True(t, indexedByCharacter)

	events := sdk.UnwrapSDKContext(ctx).EventManager().Events()

	foundRewardEvent := false
	for _, event := range events {
		if event.Type == "reward_issued" {
			foundRewardEvent = true
			break
		}
	}

	require.True(t, foundRewardEvent)
}

func TestIssueRewardSequentialIDs(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)
	ms := keeper.NewMsgServerImpl(f.keeper)

	issuer := testAddress(t, f, 3)
	wallet := testAddress(t, f, 4)

	require.NoError(
		t,
		f.keeper.Params.Set(f.ctx, types.NewParams(issuer)),
	)

	ctx := sdk.WrapSDKContext(testBlockContext(f))

	first := validIssueRewardMsg(issuer, wallet)
	first.Reference = "sequential-0001"

	firstResponse, err := ms.IssueReward(ctx, first)
	require.NoError(t, err)
	require.Equal(t, uint64(0), firstResponse.Id)

	second := validIssueRewardMsg(issuer, wallet)
	second.Reference = "sequential-0002"

	secondResponse, err := ms.IssueReward(ctx, second)
	require.NoError(t, err)
	require.Equal(t, uint64(1), secondResponse.Id)
}

func TestIssueRewardDuplicateReference(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)
	ms := keeper.NewMsgServerImpl(f.keeper)

	issuer := testAddress(t, f, 5)
	wallet := testAddress(t, f, 6)

	require.NoError(
		t,
		f.keeper.Params.Set(f.ctx, types.NewParams(issuer)),
	)

	ctx := sdk.WrapSDKContext(testBlockContext(f))
	msg := validIssueRewardMsg(issuer, wallet)

	_, err := ms.IssueReward(ctx, msg)
	require.NoError(t, err)

	_, err = ms.IssueReward(ctx, msg)
	require.ErrorIs(t, err, types.ErrDuplicateReference)
}

func TestIssueRewardDisabled(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	issuer := testAddress(t, f, 7)
	wallet := testAddress(t, f, 8)

	require.NoError(
		t,
		f.keeper.Params.Set(f.ctx, types.DefaultParams()),
	)

	ctx := sdk.WrapSDKContext(testBlockContext(f))

	_, err := ms.IssueReward(
		ctx,
		validIssueRewardMsg(issuer, wallet),
	)
	require.ErrorIs(t, err, types.ErrIssuerDisabled)
}

func TestIssueRewardUnauthorizedIssuer(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	authorizedIssuer := testAddress(t, f, 9)
	unauthorizedIssuer := testAddress(t, f, 10)
	wallet := testAddress(t, f, 11)

	require.NoError(
		t,
		f.keeper.Params.Set(
			f.ctx,
			types.NewParams(authorizedIssuer),
		),
	)

	ctx := sdk.WrapSDKContext(testBlockContext(f))

	_, err := ms.IssueReward(
		ctx,
		validIssueRewardMsg(unauthorizedIssuer, wallet),
	)
	require.ErrorIs(t, err, types.ErrUnauthorizedIssuer)
}

func TestIssueRewardValidation(t *testing.T) {
	tests := []struct {
		name     string
		modify   func(*types.MsgIssueReward)
		expected error
	}{
		{
			name: "invalid creator",
			modify: func(msg *types.MsgIssueReward) {
				msg.Creator = "invalid"
			},
			expected: types.ErrInvalidSigner,
		},
		{
			name: "invalid wallet",
			modify: func(msg *types.MsgIssueReward) {
				msg.Wallet = "invalid"
			},
			expected: types.ErrInvalidWallet,
		},
		{
			name: "zero amount",
			modify: func(msg *types.MsgIssueReward) {
				msg.Amount = 0
			},
			expected: types.ErrInvalidAmount,
		},
		{
			name: "empty character",
			modify: func(msg *types.MsgIssueReward) {
				msg.Character = ""
			},
			expected: types.ErrInvalidCharacter,
		},
		{
			name: "character too long",
			modify: func(msg *types.MsgIssueReward) {
				msg.Character = "Character11"
			},
			expected: types.ErrInvalidCharacter,
		},
		{
			name: "empty reason",
			modify: func(msg *types.MsgIssueReward) {
				msg.Reason = ""
			},
			expected: types.ErrInvalidReason,
		},
		{
			name: "empty reference",
			modify: func(msg *types.MsgIssueReward) {
				msg.Reference = ""
			},
			expected: types.ErrInvalidReference,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := initFixture(t)
			ms := keeper.NewMsgServerImpl(f.keeper)

			issuer := testAddress(t, f, 12)
			wallet := testAddress(t, f, 13)

			require.NoError(
				t,
				f.keeper.Params.Set(
					f.ctx,
					types.NewParams(issuer),
				),
			)

			msg := validIssueRewardMsg(issuer, wallet)
			tc.modify(msg)

			ctx := sdk.WrapSDKContext(testBlockContext(f))

			_, err := ms.IssueReward(ctx, msg)
			require.ErrorIs(t, err, tc.expected)
		})
	}
}

func TestIssueRewardInsufficientFunds(t *testing.T) {
	bankKeeper := &mockBankKeeper{
		err: errors.New("insufficient funds"),
	}

	f := initFixtureWithBankKeeper(t, bankKeeper)
	ms := keeper.NewMsgServerImpl(f.keeper)

	issuer := testAddress(t, f, 14)
	wallet := testAddress(t, f, 15)

	require.NoError(
		t,
		f.keeper.Params.Set(f.ctx, types.NewParams(issuer)),
	)

	ctx := sdk.WrapSDKContext(testBlockContext(f))
	msg := validIssueRewardMsg(issuer, wallet)
	msg.Reference = "insufficient-funds-0001"

	_, err := ms.IssueReward(ctx, msg)
	require.ErrorIs(t, err, types.ErrInsufficientFunds)
	require.Equal(t, 1, bankKeeper.calls)

	exists, err := f.keeper.RewardReference.Has(
		ctx,
		msg.Reference,
	)
	require.NoError(t, err)
	require.False(t, exists)

	rewards, err := f.keeper.Reward.Iterate(ctx, nil)
	require.NoError(t, err)
	defer rewards.Close()

	require.False(t, rewards.Valid())
}
