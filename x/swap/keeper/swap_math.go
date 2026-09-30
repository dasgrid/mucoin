package keeper

import (
	"fmt"

	sdkmath "cosmossdk.io/math"
)

const feeBasisPointsDenominator int64 = 10_000

type swapCalculation struct {
	AmountOut      sdkmath.Int
	TotalFee       sdkmath.Int
	ProtocolFee    sdkmath.Int
	LPFee          sdkmath.Int
	EffectiveInput sdkmath.Int
}

func calculateSwapExactIn(
	amountIn sdkmath.Int,
	reserveIn sdkmath.Int,
	reserveOut sdkmath.Int,
	swapFeeBps uint32,
	protocolFeeBps uint32,
) (swapCalculation, error) {
	if !amountIn.IsPositive() {
		return swapCalculation{},
			fmt.Errorf("input amount must be positive")
	}

	if !reserveIn.IsPositive() ||
		!reserveOut.IsPositive() {
		return swapCalculation{},
			fmt.Errorf("pool reserves must be positive")
	}

	if protocolFeeBps > swapFeeBps {
		return swapCalculation{},
			fmt.Errorf(
				"protocol fee %d bps exceeds swap fee %d bps",
				protocolFeeBps,
				swapFeeBps,
			)
	}

	if swapFeeBps >= uint32(feeBasisPointsDenominator) {
		return swapCalculation{},
			fmt.Errorf("swap fee must be below 10000 bps")
	}

	totalFee := amountIn.
		MulRaw(int64(swapFeeBps)).
		QuoRaw(feeBasisPointsDenominator)

	protocolFee := amountIn.
		MulRaw(int64(protocolFeeBps)).
		QuoRaw(feeBasisPointsDenominator)

	lpFee := totalFee.Sub(protocolFee)

	effectiveInput := amountIn.Sub(totalFee)

	if !effectiveInput.IsPositive() {
		return swapCalculation{},
			fmt.Errorf("effective input must be positive")
	}

	// Constant-product exact-in:
	//
	// amountOut =
	// reserveOut * effectiveInput
	// --------------------------------
	// reserveIn + effectiveInput
	amountOut := reserveOut.
		Mul(effectiveInput).
		Quo(
			reserveIn.Add(effectiveInput),
		)

	if !amountOut.IsPositive() {
		return swapCalculation{},
			fmt.Errorf("swap output rounds to zero")
	}

	if amountOut.GTE(reserveOut) {
		return swapCalculation{},
			fmt.Errorf("swap would exhaust output reserve")
	}

	return swapCalculation{
		AmountOut:      amountOut,
		TotalFee:       totalFee,
		ProtocolFee:    protocolFee,
		LPFee:          lpFee,
		EffectiveInput: effectiveInput,
	}, nil
}
