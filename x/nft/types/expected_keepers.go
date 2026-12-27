package types

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	servertypes "mucoin/x/server/types"
	servertokentypes "mucoin/x/servertoken/types"
)

type ServerKeeper interface {
	GetServer(context.Context, uint64) (servertypes.Server, error)
}

type ServerTokenKeeper interface {
	GetServerToken(context.Context, uint64) (servertokentypes.ServerToken, error)
}

type BankKeeper interface {
	BlockedAddr(sdk.AccAddress) bool
	SendCoins(ctx context.Context, from, to sdk.AccAddress, amt sdk.Coins) error
	SendCoinsFromAccountToModule(ctx context.Context, sender sdk.AccAddress, recipientModule string, amt sdk.Coins) error
}
