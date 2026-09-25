package types

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// BankKeeper defines the bank functionality required by x/server.
type BankKeeper interface {
	SpendableCoins(context.Context, sdk.AccAddress) sdk.Coins

	SendCoinsFromAccountToModule(
		context.Context,
		sdk.AccAddress,
		string,
		sdk.Coins,
	) error
}
