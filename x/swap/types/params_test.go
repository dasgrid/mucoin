package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultParamsValid(
	t *testing.T,
) {
	params := DefaultParams()

	require.Equal(
		t,
		uint32(30),
		params.SwapFeeBps,
	)

	require.Equal(
		t,
		uint32(5),
		params.ProtocolFeeBps,
	)

	require.NoError(
		t,
		params.Validate(),
	)
}

func TestParamsValidateAllowsZeroFees(
	t *testing.T,
) {
	params := NewParams(
		0,
		0,
	)

	require.NoError(
		t,
		params.Validate(),
	)
}

func TestParamsValidateAllowsMaximumFee(
	t *testing.T,
) {
	params := NewParams(
		MaxSwapFeeBps,
		MaxSwapFeeBps,
	)

	require.NoError(
		t,
		params.Validate(),
	)
}

func TestParamsValidateRejectsSwapFeeAboveMaximum(
	t *testing.T,
) {
	params := NewParams(
		MaxSwapFeeBps+1,
		5,
	)

	err := params.Validate()

	require.Error(t, err)
	require.Contains(
		t,
		err.Error(),
		"swap fee cannot exceed",
	)
}

func TestParamsValidateRejectsProtocolFeeAboveSwapFee(
	t *testing.T,
) {
	params := NewParams(
		30,
		31,
	)

	err := params.Validate()

	require.Error(t, err)
	require.Contains(
		t,
		err.Error(),
		"protocol fee cannot exceed total swap fee",
	)
}

func TestParamsValidateAllowsProtocolFeeEqualSwapFee(
	t *testing.T,
) {
	params := NewParams(
		30,
		30,
	)

	require.NoError(
		t,
		params.Validate(),
	)
}
