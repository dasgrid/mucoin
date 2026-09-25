package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	querytypes "github.com/cosmos/cosmos-sdk/types/query"
	"github.com/stretchr/testify/require"

	"mucoin/x/server/keeper"
	"mucoin/x/server/types"
)

func TestParamsQuery(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)

	res, err := qs.Params(
		f.ctx,
		&types.QueryParamsRequest{},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		types.DefaultRegistrationFee,
		res.Params.RegistrationFee,
	)
}

func TestServerQuery(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 60)

	id := registerPendingServer(
		t,
		f,
		bankKeeper,
		owner,
	)

	qs := keeper.NewQueryServerImpl(f.keeper)

	res, err := qs.Server(
		f.ctx,
		&types.QueryServerRequest{
			Id: id,
		},
	)
	require.NoError(t, err)

	require.Equal(t, id, res.Server.Id)
	require.Equal(t, owner, res.Server.Owner)
	require.Equal(t, "ExampleMU", res.Server.Name)
}

func TestServersQueryPagination(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 61)
	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		serverTestBlockContext(f),
	)

	names := []string{
		"AlphaMU",
		"BetaMU",
		"GammaMU",
	}

	for _, name := range names {
		msg := validRegisterServerMsg(owner)
		msg.Name = name
		msg.Website = "https://" + types.NormalizeServerName(name) + ".com"

		_, err := ms.RegisterServer(ctx, msg)
		require.NoError(t, err)
	}

	qs := keeper.NewQueryServerImpl(f.keeper)

	res, err := qs.Servers(
		ctx,
		&types.QueryServersRequest{
			Pagination: &querytypes.PageRequest{
				Limit: 2,
			},
		},
	)
	require.NoError(t, err)

	require.Len(t, res.Servers, 2)
	require.NotNil(t, res.Pagination)
	require.NotEmpty(t, res.Pagination.NextKey)
}

func TestServersByOwnerQuery(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner1 := serverTestAddress(t, f, 62)
	owner2 := serverTestAddress(t, f, 63)

	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		serverTestBlockContext(f),
	)

	first := validRegisterServerMsg(owner1)
	first.Name = "OwnerOneA"
	first.Website = "https://owneronea.com"

	_, err := ms.RegisterServer(ctx, first)
	require.NoError(t, err)

	second := validRegisterServerMsg(owner1)
	second.Name = "OwnerOneB"
	second.Website = "https://owneroneb.com"

	_, err = ms.RegisterServer(ctx, second)
	require.NoError(t, err)

	third := validRegisterServerMsg(owner2)
	third.Name = "OwnerTwo"
	third.Website = "https://ownertwo.com"

	_, err = ms.RegisterServer(ctx, third)
	require.NoError(t, err)

	qs := keeper.NewQueryServerImpl(f.keeper)

	res, err := qs.ServersByOwner(
		ctx,
		&types.QueryServersByOwnerRequest{
			Owner: owner1,
		},
	)
	require.NoError(t, err)

	require.Len(t, res.Servers, 2)

	for _, server := range res.Servers {
		require.Equal(t, owner1, server.Owner)
	}
}

func TestServersByOwnerInvalidAddress(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)

	_, err := qs.ServersByOwner(
		f.ctx,
		&types.QueryServersByOwnerRequest{
			Owner: "invalid",
		},
	)

	require.Error(t, err)
}
