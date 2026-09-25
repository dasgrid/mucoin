package keeper_test

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type mockBankKeeper struct {
	moduleName string
	sender     sdk.AccAddress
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

func (m *mockBankKeeper) SendCoinsFromAccountToModule(
	_ context.Context,
	sender sdk.AccAddress,
	moduleName string,
	coins sdk.Coins,
) error {
	m.calls++
	m.sender = sender
	m.moduleName = moduleName
	m.coins = coins

	return m.err
}
