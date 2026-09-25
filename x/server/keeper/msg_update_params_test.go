package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"mucoin/x/server/keeper"
	"mucoin/x/server/types"
)

func TestUpdateParamsSuccess(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	authority := authorityAddress(t, f)

	_, err := ms.UpdateParams(
		f.ctx,
		&types.MsgUpdateParams{
			Authority: authority,
			Params:    types.NewParams(250_000_000, serverTestAddress(t, f, 60)),
		},
	)
	require.NoError(t, err)

	params, err := f.keeper.Params.Get(f.ctx)
	require.NoError(t, err)

	require.Equal(
		t,
		uint64(250_000_000),
		params.RegistrationFee,
	)

	require.Equal(
		t,
		serverTestAddress(t, f, 60),
		params.AdminAuthority,
	)
}

func TestUpdateParamsUnauthorized(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	unauthorized := serverTestAddress(t, f, 50)

	_, err := ms.UpdateParams(
		f.ctx,
		&types.MsgUpdateParams{
			Authority: unauthorized,
			Params:    types.NewParams(1, ""),
		},
	)

	require.ErrorIs(t, err, types.ErrUnauthorized)

	params, err := f.keeper.Params.Get(f.ctx)
	require.NoError(t, err)

	require.Equal(
		t,
		types.DefaultRegistrationFee,
		params.RegistrationFee,
	)
}

func TestUpdateParamsZeroFee(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	_, err := ms.UpdateParams(
		f.ctx,
		&types.MsgUpdateParams{
			Authority: authorityAddress(t, f),
			Params:    types.NewParams(0, ""),
		},
	)
	require.NoError(t, err)

	params, err := f.keeper.Params.Get(f.ctx)
	require.NoError(t, err)
	require.Equal(t, uint64(0), params.RegistrationFee)
}

func TestUpdateParamsChangeAdminAuthority(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	rootAuthority := authorityAddress(t, f)

	adminA := serverTestAddress(t, f, 80)
	adminB := serverTestAddress(t, f, 81)

	_, err := ms.UpdateParams(
		f.ctx,
		&types.MsgUpdateParams{
			Authority: rootAuthority,
			Params: types.NewParams(
				types.DefaultRegistrationFee,
				adminA,
			),
		},
	)
	require.NoError(t, err)

	params, err := f.keeper.Params.Get(f.ctx)
	require.NoError(t, err)
	require.Equal(t, adminA, params.AdminAuthority)

	_, err = ms.UpdateParams(
		f.ctx,
		&types.MsgUpdateParams{
			Authority: rootAuthority,
			Params: types.NewParams(
				types.DefaultRegistrationFee,
				adminB,
			),
		},
	)
	require.NoError(t, err)

	params, err = f.keeper.Params.Get(f.ctx)
	require.NoError(t, err)
	require.Equal(t, adminB, params.AdminAuthority)
}

func TestUpdateParamsInvalidAdminAuthority(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	_, err := ms.UpdateParams(
		f.ctx,
		&types.MsgUpdateParams{
			Authority: authorityAddress(t, f),
			Params: types.NewParams(
				types.DefaultRegistrationFee,
				"not-a-valid-mucoin-address",
			),
		},
	)

	require.Error(t, err)

	params, getErr := f.keeper.Params.Get(f.ctx)
	require.NoError(t, getErr)

	require.Equal(t, "", params.AdminAuthority)
}
