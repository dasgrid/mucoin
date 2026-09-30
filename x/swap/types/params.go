package types

import "fmt"

const (
	DefaultSwapFeeBps     uint32 = 30
	DefaultProtocolFeeBps uint32 = 5

	// Keep an explicit safety ceiling in consensus code.
	MaxSwapFeeBps uint32 = 1000 // 10%
)

// NewParams creates module parameters.
func NewParams(
	swapFeeBps uint32,
	protocolFeeBps uint32,
) Params {
	return Params{
		SwapFeeBps:     swapFeeBps,
		ProtocolFeeBps: protocolFeeBps,
	}
}

// DefaultParams returns the default module parameters.
func DefaultParams() Params {
	return NewParams(
		DefaultSwapFeeBps,
		DefaultProtocolFeeBps,
	)
}

// Validate validates module parameters.
func (p Params) Validate() error {
	if p.SwapFeeBps > MaxSwapFeeBps {
		return fmt.Errorf(
			"swap fee cannot exceed %d bps: %d",
			MaxSwapFeeBps,
			p.SwapFeeBps,
		)
	}

	if p.ProtocolFeeBps > p.SwapFeeBps {
		return fmt.Errorf(
			"protocol fee cannot exceed total swap fee: protocol=%d swap=%d",
			p.ProtocolFeeBps,
			p.SwapFeeBps,
		)
	}

	return nil
}
