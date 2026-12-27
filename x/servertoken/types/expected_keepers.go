package types

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	servertypes "mucoin/x/server/types"
)

type ServerKeeper interface {
	GetServer(
		context.Context,
		uint64,
	) (servertypes.Server, error)
}

type BankKeeper interface {
	BlockedAddr(sdk.AccAddress) bool

	SendCoins(
		ctx context.Context,
		fromAddr sdk.AccAddress,
		toAddr sdk.AccAddress,
		amt sdk.Coins,
	) error

	SpendableCoins(
		context.Context,
		sdk.AccAddress,
	) sdk.Coins

	GetSupply(
		ctx context.Context,
		denom string,
	) sdk.Coin

	SetDenomMetaData(
		ctx context.Context,
		metadata banktypes.Metadata,
	)

	MintCoins(
		ctx context.Context,
		moduleName string,
		amt sdk.Coins,
	) error

	BurnCoins(
		ctx context.Context,
		moduleName string,
		amt sdk.Coins,
	) error

	SendCoinsFromModuleToAccount(
		ctx context.Context,
		senderModule string,
		recipientAddr sdk.AccAddress,
		amt sdk.Coins,
	) error

	SendCoinsFromAccountToModule(
		ctx context.Context,
		senderAddr sdk.AccAddress,
		recipientModule string,
		amt sdk.Coins,
	) error
}
