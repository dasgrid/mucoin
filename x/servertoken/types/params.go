package types

import "fmt"

const (
	DefaultMaxDecimals uint32 = 18
)

// NewParams creates module parameters.
func NewParams(maxDecimals uint32) Params {
	return Params{
		MaxDecimals: maxDecimals,
	}
}

// DefaultParams returns the default module parameters.
func DefaultParams() Params {
	return NewParams(DefaultMaxDecimals)
}

// Validate validates module parameters.
func (p Params) Validate() error {
	if p.MaxDecimals > 18 {
		return fmt.Errorf(
			"max decimals cannot exceed 18: %d",
			p.MaxDecimals,
		)
	}

	return nil
}
