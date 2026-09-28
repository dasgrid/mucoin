package keeper

import (
	"context"
	"fmt"
	"strings"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"mucoin/x/servertoken/types"
)

func (k Keeper) chargeServerTokenCreationFee(
	ctx context.Context,
	owner string,
	feeString string,
) error {
	fee, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(feeString),
	)
	if !ok || fee.IsNegative() {
		return fmt.Errorf(
			"stored token creation fee is invalid: %q",
			feeString,
		)
	}

	if fee.IsZero() {
		return nil
	}

	ownerBytes, err := k.addressCodec.StringToBytes(
		strings.TrimSpace(owner),
	)
	if err != nil {
		return fmt.Errorf(
			"invalid server owner address: %w",
			err,
		)
	}

	coins := sdk.NewCoins(
		sdk.NewCoin(
			types.BaseDenom,
			fee,
		),
	)

	if err := k.bankKeeper.SendCoinsFromAccountToModule(
		ctx,
		sdk.AccAddress(ownerBytes),
		authtypes.FeeCollectorName,
		coins,
	); err != nil {
		return fmt.Errorf(
			"failed to collect server token creation fee: %w",
			err,
		)
	}

	return nil
}
