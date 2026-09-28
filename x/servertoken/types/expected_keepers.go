package types

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	servertypes "mucoin/x/server/types"
)

// ServerKeeper defines the x/server functionality required by x/servertoken.
type ServerKeeper interface {
	GetServer(
		context.Context,
		uint64,
	) (servertypes.Server, error)
}

// BankKeeper defines the bank functionality required by x/servertoken.
//
// Mint/burn methods will be added only when the monetary logic is implemented.
type BankKeeper interface {
	SpendableCoins(
		context.Context,
		sdk.AccAddress,
	) sdk.Coins
}
