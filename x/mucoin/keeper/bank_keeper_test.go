package keeper_test

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type mockBankKeeper struct {
	moduleName string
	recipient  sdk.AccAddress
	coins      sdk.Coins
	err        error
	calls      int
}

func (m *mockBankKeeper) SpendableCoins(
	context.Context,
	sdk.AccAddress,
) sdk.Coins {
	return nil
}

func (m *mockBankKeeper) SendCoinsFromModuleToAccount(
	_ context.Context,
	moduleName string,
	recipient sdk.AccAddress,
	coins sdk.Coins,
) error {
	m.calls++
	m.moduleName = moduleName
	m.recipient = recipient
	m.coins = coins

	return m.err
}
