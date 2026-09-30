package types

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	servertypes "mucoin/x/server/types"
	servertokentypes "mucoin/x/servertoken/types"
)

type ServerKeeper interface {
	GetServer(
		context.Context,
		uint64,
	) (servertypes.Server, error)
}

type ServerTokenKeeper interface {
	GetServerToken(
		context.Context,
		uint64,
	) (servertokentypes.ServerToken, error)
}

type BankKeeper interface {
	SpendableCoins(
		context.Context,
		sdk.AccAddress,
	) sdk.Coins

	GetBalance(
		context.Context,
		sdk.AccAddress,
		string,
	) sdk.Coin

	SendCoinsFromAccountToModule(
		ctx context.Context,
		senderAddr sdk.AccAddress,
		recipientModule string,
		amt sdk.Coins,
	) error

	SendCoinsFromModuleToAccount(
		ctx context.Context,
		senderModule string,
		recipientAddr sdk.AccAddress,
		amt sdk.Coins,
	) error
}
