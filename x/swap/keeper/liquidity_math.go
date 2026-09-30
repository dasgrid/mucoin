package keeper

import (
	"fmt"
	"math/big"

	sdkmath "cosmossdk.io/math"
)

const lockedInitialShares int64 = 1

func calculateInitialShares(
	mucAmount sdkmath.Int,
	tokenAmount sdkmath.Int,
) (sdkmath.Int, sdkmath.Int, error) {
	if !mucAmount.IsPositive() {
		return sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf("MUC amount must be positive")
	}

	if !tokenAmount.IsPositive() {
		return sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf("token amount must be positive")
	}

	product := new(big.Int).Mul(
		mucAmount.BigInt(),
		tokenAmount.BigInt(),
	)

	root := new(big.Int).Sqrt(product)

	totalShares := sdkmath.NewIntFromBigInt(root)

	locked := sdkmath.NewInt(lockedInitialShares)

	if totalShares.LTE(locked) {
		return sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf(
				"initial liquidity is too small: total shares %s",
				totalShares.String(),
			)
	}

	creatorShares := totalShares.Sub(locked)

	return totalShares, creatorShares, nil
}

func calculateAddLiquidity(
	maxMucAmount sdkmath.Int,
	maxTokenAmount sdkmath.Int,
	reserveMuc sdkmath.Int,
	reserveToken sdkmath.Int,
	totalShares sdkmath.Int,
) (
	shares sdkmath.Int,
	actualMuc sdkmath.Int,
	actualToken sdkmath.Int,
	err error,
) {
	if !maxMucAmount.IsPositive() ||
		!maxTokenAmount.IsPositive() {
		return sdkmath.Int{}, sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf("maximum deposit amounts must be positive")
	}

	if !reserveMuc.IsPositive() ||
		!reserveToken.IsPositive() ||
		!totalShares.IsPositive() {
		return sdkmath.Int{}, sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf("pool reserves and total shares must be positive")
	}

	sharesByMuc := maxMucAmount.
		Mul(totalShares).
		Quo(reserveMuc)

	sharesByToken := maxTokenAmount.
		Mul(totalShares).
		Quo(reserveToken)

	shares = sharesByMuc
	if sharesByToken.LT(shares) {
		shares = sharesByToken
	}

	if !shares.IsPositive() {
		return sdkmath.Int{}, sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf("deposit is too small to mint one LP share")
	}

	actualMuc = ceilPositiveIntDivision(
		shares.Mul(reserveMuc),
		totalShares,
	)

	actualToken = ceilPositiveIntDivision(
		shares.Mul(reserveToken),
		totalShares,
	)

	if actualMuc.GT(maxMucAmount) ||
		actualToken.GT(maxTokenAmount) {
		return sdkmath.Int{}, sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf("calculated deposit exceeds maximum amounts")
	}

	return shares, actualMuc, actualToken, nil
}

func ceilPositiveIntDivision(
	numerator sdkmath.Int,
	denominator sdkmath.Int,
) sdkmath.Int {
	n := new(big.Int).Set(
		numerator.BigInt(),
	)

	d := new(big.Int).Set(
		denominator.BigInt(),
	)

	oneLess := new(big.Int).Sub(
		d,
		big.NewInt(1),
	)

	n.Add(
		n,
		oneLess,
	)

	n.Quo(
		n,
		d,
	)

	return sdkmath.NewIntFromBigInt(n)
}

func calculateRemoveLiquidity(
	shares sdkmath.Int,
	reserveMuc sdkmath.Int,
	reserveToken sdkmath.Int,
	totalShares sdkmath.Int,
) (
	mucAmount sdkmath.Int,
	tokenAmount sdkmath.Int,
	err error,
) {
	if !shares.IsPositive() {
		return sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf("shares must be positive")
	}

	if !reserveMuc.IsPositive() ||
		!reserveToken.IsPositive() ||
		!totalShares.IsPositive() {
		return sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf("pool reserves and total shares must be positive")
	}

	if shares.GTE(totalShares) {
		return sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf("cannot remove all pool shares")
	}

	mucAmount = shares.
		Mul(reserveMuc).
		Quo(totalShares)

	tokenAmount = shares.
		Mul(reserveToken).
		Quo(totalShares)

	if !mucAmount.IsPositive() ||
		!tokenAmount.IsPositive() {
		return sdkmath.Int{}, sdkmath.Int{},
			fmt.Errorf("withdrawal amount is too small")
	}

	return mucAmount, tokenAmount, nil
}
