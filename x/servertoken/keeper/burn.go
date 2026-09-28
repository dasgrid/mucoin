package keeper

import (
	"context"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/servertoken/types"
)

func (k Keeper) burnServerTokenFromAccount(
	ctx context.Context,
	serverID uint64,
	amount sdkmath.Int,
	account sdk.AccAddress,
) error {
	coin, err := k.serverTokenCoin(
		ctx,
		serverID,
		amount,
	)
	if err != nil {
		return err
	}

	coins := sdk.NewCoins(coin)

	if err := k.bankKeeper.SendCoinsFromAccountToModule(
		ctx,
		account,
		types.ModuleName,
		coins,
	); err != nil {
		return err
	}

	if err := k.bankKeeper.BurnCoins(
		ctx,
		types.ModuleName,
		coins,
	); err != nil {
		return err
	}

	return nil
}
