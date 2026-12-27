package keeper

import (
	"context"
	"errors"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

type mockRewardBankKeeper struct {
	mockServerTokenBankKeeper
	blocked string
	sendErr error
	sends   int
	from    sdk.AccAddress
	to      sdk.AccAddress
	coins   sdk.Coins
}

func (m *mockServerTokenBankKeeper) SendCoins(context.Context, sdk.AccAddress, sdk.AccAddress, sdk.Coins) error {
	return errors.New("unexpected SendCoins call")
}

func (m *mockServerTokenBankKeeper) BlockedAddr(sdk.AccAddress) bool { return false }

func (m *mockRewardBankKeeper) SendCoins(_ context.Context, from, to sdk.AccAddress, coins sdk.Coins) error {
	if m.sendErr != nil {
		return m.sendErr
	}
	m.sends++
	m.from, m.to, m.coins = from, to, coins

	return nil
}

func (m *mockRewardBankKeeper) BlockedAddr(addr sdk.AccAddress) bool {
	return string(addr) == m.blocked
}

func TestTokenRewards(t *testing.T) {
	f := initCreateServerChecksFixture(t)
	bank := &mockRewardBankKeeper{}
	f.keeper.bankKeeper = bank
	ms := NewMsgServerImpl(f.keeper)
	qs := NewQueryServerImpl(f.keeper)

	owner := serverTokenTestAddress(t, f, 10)
	payer := serverTokenTestAddress(t, f, 11)
	player := serverTokenTestAddress(t, f, 12)
	stranger := serverTokenTestAddress(t, f, 13)
	addTestServer(f, 1, owner, servertypes.ServerStatus_SERVER_STATUS_ACTIVE)
	addTestServer(f, 2, owner, servertypes.ServerStatus_SERVER_STATUS_ACTIVE)
	storeMintTestToken(t, f, owner)

	msg := func(change func(*types.MsgIssueTokenReward)) *types.MsgIssueTokenReward {
		m := &types.MsgIssueTokenReward{
			Creator: payer, ServerId: 1, Wallet: player, Character: "ElfTest",
			Amount: "25", Reason: "Golden Dragon", Reference: "monster:0:1",
		}
		if change != nil {
			change(m)
		}

		return m
	}

	// No reward wallet yet; only the owner can set it.
	_, err := ms.IssueTokenReward(f.ctx, msg(nil))
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = ms.SetRewardWallet(f.ctx, &types.MsgSetRewardWallet{Creator: stranger, ServerId: 1, Wallet: stranger})
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = ms.SetRewardWallet(f.ctx, &types.MsgSetRewardWallet{Creator: owner, ServerId: 9, Wallet: payer})
	require.ErrorIs(t, err, types.ErrServerNotFound)
	for _, id := range []uint64{1, 2} {
		_, err = ms.SetRewardWallet(f.ctx, &types.MsgSetRewardWallet{Creator: owner, ServerId: id, Wallet: payer})
		require.NoError(t, err)
	}

	playerBytes, err := f.addressCodec.StringToBytes(player)
	require.NoError(t, err)

	rejected := []struct {
		name   string
		change func(*types.MsgIssueTokenReward)
		want   error
	}{
		{"stranger", func(m *types.MsgIssueTokenReward) { m.Creator = stranger }, types.ErrUnauthorized},
		{"owner is not the payer", func(m *types.MsgIssueTokenReward) { m.Creator = owner }, types.ErrUnauthorized},
		{"zero", func(m *types.MsgIssueTokenReward) { m.Amount = "0" }, types.ErrInvalidReward},
		{"negative", func(m *types.MsgIssueTokenReward) { m.Amount = "-5" }, types.ErrInvalidReward},
		{"decimal", func(m *types.MsgIssueTokenReward) { m.Amount = "1.5" }, types.ErrInvalidReward},
		{"wallet", func(m *types.MsgIssueTokenReward) { m.Wallet = "muc1bad" }, types.ErrInvalidRecipient},
		{"reference", func(m *types.MsgIssueTokenReward) { m.Reference = " " }, types.ErrInvalidReward},
		{"character", func(m *types.MsgIssueTokenReward) { m.Character = "12345678901" }, types.ErrInvalidReward},
		{"server without token", func(m *types.MsgIssueTokenReward) { m.ServerId = 2 }, types.ErrTokenNotFound},
	}
	for _, tc := range rejected {
		_, err = ms.IssueTokenReward(f.ctx, msg(tc.change))
		require.ErrorIs(t, err, tc.want, tc.name)
	}

	bank.blocked = string(playerBytes)
	_, err = ms.IssueTokenReward(f.ctx, msg(nil))
	require.ErrorIs(t, err, types.ErrInvalidRecipient)
	bank.blocked = ""

	bank.sendErr = errors.New("spendable balance is smaller")
	_, err = ms.IssueTokenReward(f.ctx, msg(nil))
	require.ErrorIs(t, err, types.ErrInsufficientFunds)
	bank.sendErr = nil
	require.Zero(t, bank.sends)

	// A failed payment leaves the reference free; success uses it once.
	response, err := ms.IssueTokenReward(f.ctx, msg(nil))
	require.NoError(t, err)
	require.Equal(t, "25server/1/gold", bank.coins.String())
	require.Equal(t, sdk.AccAddress(playerBytes), bank.to)
	_, err = ms.IssueTokenReward(f.ctx, msg(func(m *types.MsgIssueTokenReward) { m.Reference = " monster:0:1 " }))
	require.ErrorIs(t, err, types.ErrDuplicateReference)
	require.Equal(t, 1, bank.sends)

	found, err := qs.TokenRewardByReference(f.ctx, &types.QueryTokenRewardByReferenceRequest{ServerId: 1, Reference: "monster:0:1"})
	require.NoError(t, err)
	require.Equal(t, response.Id, found.Reward.Id)
	require.Equal(t, payer, found.Reward.Payer)
	_, err = qs.TokenRewardByReference(f.ctx, &types.QueryTokenRewardByReferenceRequest{ServerId: 2, Reference: "monster:0:1"})
	require.Equal(t, codes.NotFound, status.Code(err))

	byServer, err := qs.TokenRewardsByServer(f.ctx, &types.QueryTokenRewardsByServerRequest{ServerId: 1})
	require.NoError(t, err)
	require.Len(t, byServer.Rewards, 1)
	byWallet, err := qs.TokenRewardsByWallet(f.ctx, &types.QueryTokenRewardsByWalletRequest{Wallet: player})
	require.NoError(t, err)
	require.Equal(t, byServer.Rewards, byWallet.Rewards)

	// Export and import keep the history and the duplicate protection.
	genesis, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.NoError(t, genesis.Validate())
	require.Len(t, genesis.RewardWallets, 2)
	g := initCreateServerChecksFixture(t)
	g.keeper.bankKeeper = bank
	g.serverKeeper.servers = f.serverKeeper.servers
	require.NoError(t, g.keeper.InitGenesis(g.ctx, *genesis))
	again, err := g.keeper.ExportGenesis(g.ctx)
	require.NoError(t, err)
	require.Equal(t, genesis, again)
	imported := NewMsgServerImpl(g.keeper)
	_, err = imported.IssueTokenReward(g.ctx, msg(nil))
	require.ErrorIs(t, err, types.ErrDuplicateReference)
	next, err := imported.IssueTokenReward(g.ctx, msg(func(m *types.MsgIssueTokenReward) { m.Reference = "monster:0:2" }))
	require.NoError(t, err)
	require.Equal(t, response.Id+1, next.Id)

	// Suspended server and revoked wallet stop payments.
	addTestServer(f, 1, owner, servertypes.ServerStatus_SERVER_STATUS_SUSPENDED)
	_, err = ms.IssueTokenReward(f.ctx, msg(func(m *types.MsgIssueTokenReward) { m.Reference = "x" }))
	require.ErrorIs(t, err, types.ErrServerNotActive)
	addTestServer(f, 1, owner, servertypes.ServerStatus_SERVER_STATUS_ACTIVE)
	_, err = ms.SetRewardWallet(f.ctx, &types.MsgSetRewardWallet{Creator: owner, ServerId: 1})
	require.NoError(t, err)
	_, err = ms.IssueTokenReward(f.ctx, msg(func(m *types.MsgIssueTokenReward) { m.Reference = "y" }))
	require.ErrorIs(t, err, types.ErrUnauthorized)
}
