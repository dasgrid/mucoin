package keeper

import (
	"context"
	"fmt"
	"strings"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/servertoken/types"
)

type tokenQueryState struct {
	CurrentSupply string
	RemainingMint string
	PeriodEnd     int64
}

func (k Keeper) calculateTokenQueryState(
	ctx context.Context,
	token types.ServerToken,
) (tokenQueryState, error) {
	if err := validateServerTokenDenom(
		token.Denom,
	); err != nil {
		return tokenQueryState{}, err
	}

	maxSupply, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(token.MaxSupply),
	)
	if !ok || !maxSupply.IsPositive() {
		return tokenQueryState{}, fmt.Errorf(
			"stored max supply is invalid",
		)
	}

	currentSupply := k.bankKeeper.GetSupply(
		ctx,
		token.Denom,
	).Amount

	remainingCapacity :=
		maxSupply.Sub(currentSupply)

	if remainingCapacity.IsNegative() {
		remainingCapacity = sdkmath.ZeroInt()
	}

	switch token.SupplyModel {
	case types.SupplyModel_SUPPLY_MODEL_FIXED:
		return tokenQueryState{
			CurrentSupply: currentSupply.String(),
			RemainingMint: "0",
			PeriodEnd:     0,
		}, nil

	case types.SupplyModel_SUPPLY_MODEL_CAPPED:
		return tokenQueryState{
			CurrentSupply: currentSupply.String(),
			RemainingMint: remainingCapacity.String(),
			PeriodEnd:     0,
		}, nil

	case types.SupplyModel_SUPPLY_MODEL_CONTROLLED:
		mintLimit, ok := sdkmath.NewIntFromString(
			strings.TrimSpace(token.MintLimit),
		)
		if !ok || !mintLimit.IsPositive() {
			return tokenQueryState{}, fmt.Errorf(
				"stored mint limit is invalid",
			)
		}

		if token.MintPeriodSeconds == 0 {
			return tokenQueryState{}, fmt.Errorf(
				"stored mint period is invalid",
			)
		}

		if token.MintPeriodStart <= 0 {
			return tokenQueryState{}, fmt.Errorf(
				"stored mint period start is invalid",
			)
		}

		mintedInPeriod, ok :=
			sdkmath.NewIntFromString(
				strings.TrimSpace(
					token.MintedInPeriod,
				),
			)

		if !ok || mintedInPeriod.IsNegative() {
			return tokenQueryState{}, fmt.Errorf(
				"stored minted-in-period value is invalid",
			)
		}

		now := sdk.UnwrapSDKContext(ctx).
			BlockTime().
			Unix()

		if now < token.MintPeriodStart {
			return tokenQueryState{}, fmt.Errorf(
				"block time is before mint period start",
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

		remainingPeriod :=
			mintLimit.Sub(mintedInPeriod)

		if remainingPeriod.IsNegative() {
			remainingPeriod = sdkmath.ZeroInt()
		}

		remainingMint := remainingPeriod

		if remainingCapacity.LT(
			remainingMint,
		) {
			remainingMint = remainingCapacity
		}

		periodEnd := periodStart +
			int64(token.MintPeriodSeconds)

		return tokenQueryState{
			CurrentSupply: currentSupply.String(),
			RemainingMint: remainingMint.String(),
			PeriodEnd:     periodEnd,
		}, nil

	default:
		return tokenQueryState{}, fmt.Errorf(
			"stored supply model is invalid",
		)
	}
}
