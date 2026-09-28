package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/servertoken/types"
)

func (k Keeper) serverTokenCoin(
	ctx context.Context,
	serverID uint64,
	amount sdkmath.Int,
) (sdk.Coin, error) {
	if serverID == 0 {
		return sdk.Coin{}, errorsmod.Wrap(
			types.ErrTokenNotFound,
			"server id must be greater than zero",
		)
	}

	if !amount.IsPositive() {
		return sdk.Coin{}, errorsmod.Wrap(
			types.ErrInvalidSupply,
			"amount must be positive",
		)
	}

	token, err := k.ServerToken.Get(
		ctx,
		serverID,
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return sdk.Coin{}, errorsmod.Wrapf(
				types.ErrTokenNotFound,
				"server token %d not found",
				serverID,
			)
		}

		return sdk.Coin{}, err
	}

	if err := validateServerTokenDenom(
		token.Denom,
	); err != nil {
		return sdk.Coin{}, err
	}

	if token.Denom == types.BaseDenom {
		return sdk.Coin{}, errorsmod.Wrapf(
			types.ErrNativeDenom,
			"x/servertoken cannot operate on %s",
			types.BaseDenom,
		)
	}

	expectedDenom, err := buildServerTokenDenom(
		serverID,
		token.Subdenom,
	)
	if err != nil {
		return sdk.Coin{}, err
	}

	if token.Denom != expectedDenom {
		return sdk.Coin{}, errorsmod.Wrapf(
			types.ErrInvalidSubdenom,
			"stored denom %q does not match canonical denom %q",
			token.Denom,
			expectedDenom,
		)
	}

	return sdk.NewCoin(
		token.Denom,
		amount,
	), nil
}
