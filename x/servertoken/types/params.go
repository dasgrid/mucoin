package types

import (
	"fmt"
	"strings"

	sdkmath "cosmossdk.io/math"
)

const (
	DefaultMaxDecimals uint32 = 18

	// Token creation starts without a protocol fee.
	// Governance may configure a positive fee after activation.
	DefaultTokenCreationFee = "0"
)

// NewParams creates module parameters.
func NewParams(
	maxDecimals uint32,
	tokenCreationFee string,
) Params {
	return Params{
		MaxDecimals:      maxDecimals,
		TokenCreationFee: tokenCreationFee,
	}
}

// DefaultParams returns the default module parameters.
func DefaultParams() Params {
	return NewParams(
		DefaultMaxDecimals,
		DefaultTokenCreationFee,
	)
}

// Validate validates module parameters.
func (p Params) Validate() error {
	if p.MaxDecimals > 18 {
		return fmt.Errorf(
			"max decimals cannot exceed 18: %d",
			p.MaxDecimals,
		)
	}

	feeString := strings.TrimSpace(
		p.TokenCreationFee,
	)

	fee, ok := sdkmath.NewIntFromString(
		feeString,
	)
	if !ok {
		return fmt.Errorf(
			"token creation fee must be a valid integer: %q",
			p.TokenCreationFee,
		)
	}

	if fee.IsNegative() {
		return fmt.Errorf(
			"token creation fee cannot be negative: %s",
			fee.String(),
		)
	}

	return nil
}
