package keeper_test

import (
	"bytes"
	"errors"
	"testing"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"mucoin/x/server/keeper"
	"mucoin/x/server/types"
)

func serverTestAddress(t *testing.T, f *fixture, value byte) string {
	t.Helper()

	address, err := f.addressCodec.BytesToString(
		bytes.Repeat([]byte{value}, 20),
	)
	require.NoError(t, err)

	return address
}

func serverTestBlockContext(f *fixture) sdk.Context {
	sdkCtx := sdk.UnwrapSDKContext(f.ctx)

	return sdkCtx.WithBlockHeight(100)
}

func validRegisterServerMsg(owner string) *types.MsgRegisterServer {
	return &types.MsgRegisterServer{
		Creator: owner,
		Name:    "ExampleMU",
		Website: "https://examplemu.com",
		Discord: "",
	}
}

func TestRegisterServerSuccess(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	ms := keeper.NewMsgServerImpl(f.keeper)

	owner := serverTestAddress(t, f, 1)

	ctx := sdk.WrapSDKContext(serverTestBlockContext(f))

	res, err := ms.RegisterServer(
		ctx,
		validRegisterServerMsg(owner),
	)

	require.NoError(t, err)
	require.Equal(t, uint64(1), res.Id)

	require.Equal(t, 1, bankKeeper.calls)
	require.Equal(t, types.ModuleName, bankKeeper.moduleName)
	require.Equal(t, owner, bankKeeper.sender.String())

	require.Equal(
		t,
		sdk.NewCoins(
			sdk.NewInt64Coin(
				types.BaseDenom,
				int64(types.DefaultRegistrationFee),
			),
		),
		bankKeeper.coins,
	)

	server, err := f.keeper.Server.Get(ctx, res.Id)
	require.NoError(t, err)

	require.Equal(t, uint64(1), server.Id)
	require.Equal(t, owner, server.Owner)
	require.Equal(t, "ExampleMU", server.Name)
	require.Equal(t, "https://examplemu.com", server.Website)
	require.Equal(t, "", server.Discord)
	require.Equal(
		t,
		types.ServerStatus_SERVER_STATUS_PENDING,
		server.Status,
	)
	require.Equal(t, uint64(100), server.CreatedHeight)
	require.Equal(t, uint64(100), server.UpdatedHeight)

	nameID, err := f.keeper.ServerByName.Get(
		ctx,
		"examplemu",
	)
	require.NoError(t, err)
	require.Equal(t, res.Id, nameID)

	ownerIndexed, err := f.keeper.ServerByOwner.Has(
		ctx,
		collections.Join(owner, res.Id),
	)
	require.NoError(t, err)
	require.True(t, ownerIndexed)

	statusIndexed, err := f.keeper.ServerByStatus.Has(
		ctx,
		collections.Join(
			types.ServerStatus_SERVER_STATUS_PENDING.String(),
			res.Id,
		),
	)
	require.NoError(t, err)
	require.True(t, statusIndexed)

	events := sdk.UnwrapSDKContext(ctx).EventManager().Events()

	found := false
	for _, event := range events {
		if event.Type == "server_registered" {
			found = true
			break
		}
	}

	require.True(t, found)
}

func TestRegisterServerSequentialIDs(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	ms := keeper.NewMsgServerImpl(f.keeper)

	owner := serverTestAddress(t, f, 2)
	ctx := sdk.WrapSDKContext(serverTestBlockContext(f))

	first := validRegisterServerMsg(owner)

	firstResponse, err := ms.RegisterServer(ctx, first)
	require.NoError(t, err)
	require.Equal(t, uint64(1), firstResponse.Id)

	second := validRegisterServerMsg(owner)
	second.Name = "SecondMU"
	second.Website = "https://secondmu.com"

	secondResponse, err := ms.RegisterServer(ctx, second)
	require.NoError(t, err)
	require.Equal(t, uint64(2), secondResponse.Id)
}

func TestRegisterServerDuplicateName(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	ms := keeper.NewMsgServerImpl(f.keeper)

	owner := serverTestAddress(t, f, 3)
	ctx := sdk.WrapSDKContext(serverTestBlockContext(f))

	first := validRegisterServerMsg(owner)

	_, err := ms.RegisterServer(ctx, first)
	require.NoError(t, err)

	second := validRegisterServerMsg(owner)

	// Name uniqueness must be case-insensitive.
	second.Name = "  EXAMPLEmu  "

	_, err = ms.RegisterServer(ctx, second)

	require.ErrorIs(t, err, types.ErrDuplicateServerName)

	// Only the first successful registration paid the fee.
	require.Equal(t, 1, bankKeeper.calls)
}

func TestRegisterServerOptionalDiscord(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	ms := keeper.NewMsgServerImpl(f.keeper)

	owner := serverTestAddress(t, f, 4)
	ctx := sdk.WrapSDKContext(serverTestBlockContext(f))

	msg := validRegisterServerMsg(owner)
	msg.Discord = ""

	_, err := ms.RegisterServer(ctx, msg)

	require.NoError(t, err)
}

func TestRegisterServerWithDiscord(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	ms := keeper.NewMsgServerImpl(f.keeper)

	owner := serverTestAddress(t, f, 5)
	ctx := sdk.WrapSDKContext(serverTestBlockContext(f))

	msg := validRegisterServerMsg(owner)
	msg.Discord = "https://discord.gg/example"

	res, err := ms.RegisterServer(ctx, msg)

	require.NoError(t, err)

	server, err := f.keeper.Server.Get(ctx, res.Id)
	require.NoError(t, err)
	require.Equal(t, "https://discord.gg/example", server.Discord)
}

func TestRegisterServerValidation(t *testing.T) {
	tests := []struct {
		name     string
		modify   func(*types.MsgRegisterServer)
		expected error
	}{
		{
			name: "invalid creator",
			modify: func(msg *types.MsgRegisterServer) {
				msg.Creator = "invalid"
			},
			expected: types.ErrInvalidSigner,
		},
		{
			name: "empty name",
			modify: func(msg *types.MsgRegisterServer) {
				msg.Name = ""
			},
			expected: types.ErrInvalidName,
		},
		{
			name: "empty website",
			modify: func(msg *types.MsgRegisterServer) {
				msg.Website = ""
			},
			expected: types.ErrInvalidWebsite,
		},
		{
			name: "invalid website",
			modify: func(msg *types.MsgRegisterServer) {
				msg.Website = "examplemu.com"
			},
			expected: types.ErrInvalidWebsite,
		},
		{
			name: "invalid discord",
			modify: func(msg *types.MsgRegisterServer) {
				msg.Discord = "discord.gg/example"
			},
			expected: types.ErrInvalidDiscord,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bankKeeper := &mockBankKeeper{}
			f := initFixtureWithBankKeeper(t, bankKeeper)

			ms := keeper.NewMsgServerImpl(f.keeper)

			owner := serverTestAddress(t, f, 6)
			msg := validRegisterServerMsg(owner)

			tc.modify(msg)

			ctx := sdk.WrapSDKContext(
				serverTestBlockContext(f),
			)

			_, err := ms.RegisterServer(ctx, msg)

			require.ErrorIs(t, err, tc.expected)

			// Validation errors must occur before charging anything.
			require.Equal(t, 0, bankKeeper.calls)
		})
	}
}

func TestRegisterServerInsufficientFunds(t *testing.T) {
	bankKeeper := &mockBankKeeper{
		err: errors.New("insufficient funds"),
	}

	f := initFixtureWithBankKeeper(t, bankKeeper)

	ms := keeper.NewMsgServerImpl(f.keeper)

	owner := serverTestAddress(t, f, 7)
	ctx := sdk.WrapSDKContext(serverTestBlockContext(f))

	msg := validRegisterServerMsg(owner)

	_, err := ms.RegisterServer(ctx, msg)

	require.ErrorIs(t, err, types.ErrInsufficientFunds)
	require.Equal(t, 1, bankKeeper.calls)

	exists, err := f.keeper.ServerByName.Has(
		ctx,
		types.NormalizeServerName(msg.Name),
	)
	require.NoError(t, err)
	require.False(t, exists)

	servers, err := f.keeper.Server.Iterate(ctx, nil)
	require.NoError(t, err)
	defer servers.Close()

	require.False(t, servers.Valid())
}

func TestRegisterServerZeroFee(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	require.NoError(
		t,
		f.keeper.Params.Set(
			f.ctx,
			types.NewParams(0, ""),
		),
	)

	ms := keeper.NewMsgServerImpl(f.keeper)

	owner := serverTestAddress(t, f, 8)
	ctx := sdk.WrapSDKContext(serverTestBlockContext(f))

	res, err := ms.RegisterServer(
		ctx,
		validRegisterServerMsg(owner),
	)

	require.NoError(t, err)
	require.Equal(t, uint64(1), res.Id)

	// Zero registration fee must not call the bank keeper.
	require.Equal(t, 0, bankKeeper.calls)
}
