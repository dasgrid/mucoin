package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"

	"mucoin/x/server/keeper"
	"mucoin/x/server/types"
)

func TestRegistrationPoolQuery(t *testing.T) {
	bankKeeper := &mockBankKeeper{
		spendable: sdk.NewCoins(
			sdk.NewInt64Coin(
				types.BaseDenom,
				350_000_000,
			),
		),
	}

	f := initFixtureWithBankKeeper(t, bankKeeper)
	qs := keeper.NewQueryServerImpl(f.keeper)

	res, err := qs.RegistrationPool(
		f.ctx,
		&types.QueryRegistrationPoolRequest{},
	)
	require.NoError(t, err)

	expectedAddress, err := f.addressCodec.BytesToString(
		authtypes.NewModuleAddress(types.ModuleName),
	)
	require.NoError(t, err)

	require.Equal(t, expectedAddress, res.Address)

	require.Equal(
		t,
		sdk.NewInt64Coin(
			types.BaseDenom,
			350_000_000,
		),
		res.Balance,
	)
}
