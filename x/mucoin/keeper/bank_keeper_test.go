package keeper_test

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type mockBankKeeper struct {
	moduleName string
	recipient  sdk.AccAddress
	coins      sdk.Coins
	spendable  sdk.Coins
	err        error
	calls      int
}

func (m *mockBankKeeper) SpendableCoins(
	_ context.Context,
	_ sdk.AccAddress,
) sdk.Coins {
	return m.spendable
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
