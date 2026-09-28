package keeper

import (
	"context"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/servertoken/types"
)

func (k Keeper) mintServerTokenToAccount(
	ctx context.Context,
	serverID uint64,
	amount sdkmath.Int,
	recipient string,
) error {
	coin, err := k.serverTokenCoin(
		ctx,
		serverID,
		amount,
	)
	if err != nil {
		return err
	}

	recipientAddr, err := k.addressCodec.StringToBytes(
		recipient,
	)
	if err != nil {
		return types.ErrInvalidRecipient
	}

	coins := sdk.NewCoins(coin)

	if err := k.bankKeeper.MintCoins(
		ctx,
		types.ModuleName,
		coins,
	); err != nil {
		return err
	}

	if err := k.bankKeeper.SendCoinsFromModuleToAccount(
		ctx,
		types.ModuleName,
		sdk.AccAddress(recipientAddr),
		coins,
	); err != nil {
		return err
	}

	return nil
}
