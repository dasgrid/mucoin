package keeper

import (
	"context"
	"strings"

	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/servertoken/types"
)

type controlledEmissionResult struct {
	MintedInPeriod sdkmath.Int
	PeriodStart    int64
}

func validateControlledEmission(
	ctx context.Context,
	token types.ServerToken,
	amount sdkmath.Int,
) (controlledEmissionResult, error) {
	mintLimit, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(token.MintLimit),
	)
	if !ok || !mintLimit.IsPositive() {
		return controlledEmissionResult{}, errorsmod.Wrap(
			types.ErrInvalidMintLimit,
			"stored mint limit must be a positive integer",
		)
	}

	if token.MintPeriodSeconds == 0 {
		return controlledEmissionResult{}, errorsmod.Wrap(
			types.ErrInvalidMintPeriod,
			"stored mint period must be greater than zero",
		)
	}

	if token.MintPeriodStart <= 0 {
		return controlledEmissionResult{}, errorsmod.Wrap(
			types.ErrInvalidMintPeriod,
			"stored mint period start must be greater than zero",
		)
	}

	mintedInPeriod, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(token.MintedInPeriod),
	)
	if !ok || mintedInPeriod.IsNegative() {
		return controlledEmissionResult{}, errorsmod.Wrap(
			types.ErrInvalidMintLimit,
			"stored minted-in-period value is invalid",
		)
	}

	now := sdk.UnwrapSDKContext(ctx).
		BlockTime().
		Unix()

	if now < token.MintPeriodStart {
		return controlledEmissionResult{}, errorsmod.Wrap(
			types.ErrInvalidMintPeriod,
			"block time is before stored mint period start",
		)
	}

	periodStart := token.MintPeriodStart

	elapsed := uint64(
		now - token.MintPeriodStart,
	)

	if elapsed >= token.MintPeriodSeconds {
		periodsElapsed :=
			elapsed / token.MintPeriodSeconds

		periodStart += int64(
			periodsElapsed *
				token.MintPeriodSeconds,
		)

		mintedInPeriod = sdkmath.ZeroInt()
	}

	newMintedInPeriod :=
		mintedInPeriod.Add(amount)

	if newMintedInPeriod.GT(mintLimit) {
		return controlledEmissionResult{}, errorsmod.Wrapf(
			types.ErrMintLimitExceeded,
			"mint would increase period issuance to %s above period limit %s",
			newMintedInPeriod.String(),
			mintLimit.String(),
		)
	}

	return controlledEmissionResult{
		MintedInPeriod: newMintedInPeriod,
		PeriodStart:    periodStart,
	}, nil
}
