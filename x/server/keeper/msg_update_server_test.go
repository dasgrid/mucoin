package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"mucoin/x/server/keeper"
	"mucoin/x/server/types"
)

func registerServerForUpdate(
	t *testing.T,
	f *fixture,
	bankKeeper *mockBankKeeper,
	owner string,
	name string,
) uint64 {
	t.Helper()

	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		serverTestBlockContext(f),
	)

	msg := validRegisterServerMsg(owner)
	msg.Name = name
	msg.Website = "https://" + types.NormalizeServerName(name) + ".com"

	res, err := ms.RegisterServer(ctx, msg)
	require.NoError(t, err)

	return res.Id
}

func TestUpdateServerSuccess(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 20)

	id := registerServerForUpdate(
		t,
		f,
		bankKeeper,
		owner,
		"ExampleMU",
	)

	ms := keeper.NewMsgServerImpl(f.keeper)

	sdkCtx := sdk.UnwrapSDKContext(f.ctx).
		WithBlockHeight(200)

	ctx := sdk.WrapSDKContext(sdkCtx)

	_, err := ms.UpdateServer(
		ctx,
		&types.MsgUpdateServer{
			Creator: owner,
			Id:      id,
			Name:    "ExampleMU Reloaded",
			Website: "https://examplemu-reloaded.com",
			Discord: "https://discord.gg/example",
		},
	)

	require.NoError(t, err)

	server, err := f.keeper.Server.Get(ctx, id)
	require.NoError(t, err)

	require.Equal(t, owner, server.Owner)
	require.Equal(t, "ExampleMU Reloaded", server.Name)
	require.Equal(
		t,
		"https://examplemu-reloaded.com",
		server.Website,
	)
	require.Equal(
		t,
		"https://discord.gg/example",
		server.Discord,
	)

	require.Equal(
		t,
		types.ServerStatus_SERVER_STATUS_PENDING,
		server.Status,
	)

	require.Equal(t, uint64(100), server.CreatedHeight)
	require.Equal(t, uint64(200), server.UpdatedHeight)

	_, err = f.keeper.ServerByName.Get(
		ctx,
		"examplemu",
	)
	require.Error(t, err)

	nameID, err := f.keeper.ServerByName.Get(
		ctx,
		"examplemu reloaded",
	)
	require.NoError(t, err)
	require.Equal(t, id, nameID)

	// Only registration charges the fee.
	require.Equal(t, 1, bankKeeper.calls)
}

func TestUpdateServerSameNameDifferentCase(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 21)

	id := registerServerForUpdate(
		t,
		f,
		bankKeeper,
		owner,
		"ExampleMU",
	)

	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).WithBlockHeight(201),
	)

	_, err := ms.UpdateServer(
		ctx,
		&types.MsgUpdateServer{
			Creator: owner,
			Id:      id,
			Name:    "EXAMPLEmu",
			Website: "https://examplemu.com",
			Discord: "",
		},
	)

	require.NoError(t, err)

	nameID, err := f.keeper.ServerByName.Get(
		ctx,
		"examplemu",
	)
	require.NoError(t, err)
	require.Equal(t, id, nameID)
}

func TestUpdateServerUnauthorized(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 22)
	other := serverTestAddress(t, f, 23)

	id := registerServerForUpdate(
		t,
		f,
		bankKeeper,
		owner,
		"ExampleMU",
	)

	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		serverTestBlockContext(f),
	)

	_, err := ms.UpdateServer(
		ctx,
		&types.MsgUpdateServer{
			Creator: other,
			Id:      id,
			Name:    "StolenName",
			Website: "https://stolen.com",
			Discord: "",
		},
	)

	require.ErrorIs(t, err, types.ErrUnauthorized)

	server, err := f.keeper.Server.Get(ctx, id)
	require.NoError(t, err)

	require.Equal(t, "ExampleMU", server.Name)
}

func TestUpdateServerDuplicateName(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 24)

	firstID := registerServerForUpdate(
		t,
		f,
		bankKeeper,
		owner,
		"FirstMU",
	)

	_ = firstID

	secondID := registerServerForUpdate(
		t,
		f,
		bankKeeper,
		owner,
		"SecondMU",
	)

	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		serverTestBlockContext(f),
	)

	_, err := ms.UpdateServer(
		ctx,
		&types.MsgUpdateServer{
			Creator: owner,
			Id:      secondID,
			Name:    "FIRSTmu",
			Website: "https://secondmu.com",
			Discord: "",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrDuplicateServerName,
	)
}

func TestUpdateServerNotFound(t *testing.T) {
	f := initFixture(t)

	ms := keeper.NewMsgServerImpl(f.keeper)

	owner := serverTestAddress(t, f, 25)

	ctx := sdk.WrapSDKContext(
		serverTestBlockContext(f),
	)

	_, err := ms.UpdateServer(
		ctx,
		&types.MsgUpdateServer{
			Creator: owner,
			Id:      999,
			Name:    "UnknownMU",
			Website: "https://unknown.com",
			Discord: "",
		},
	)

	require.ErrorIs(t, err, types.ErrServerNotFound)
}
