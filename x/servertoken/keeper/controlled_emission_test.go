package keeper

import (
	"errors"
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/servertoken/types"
)

func controlledEmissionTestContext(
	t *testing.T,
	unixTime int64,
) sdk.Context {
	t.Helper()

	f := initCreateServerChecksFixture(t)

	return sdk.UnwrapSDKContext(f.ctx).
		WithBlockTime(time.Unix(unixTime, 0))
}

func controlledEmissionTestToken() types.ServerToken {
	return types.ServerToken{
		SupplyModel:       types.SupplyModel_SUPPLY_MODEL_CONTROLLED,
		MintEnabled:       true,
		MintLimit:         "1000",
		MintPeriodSeconds: 100,
		MintedInPeriod:    "600",
		MintPeriodStart:   1000,
	}
}

func TestValidateControlledEmissionWithinPeriod(
	t *testing.T,
) {
	ctx := sdk.WrapSDKContext(
		controlledEmissionTestContext(t, 1050),
	)

	token := controlledEmissionTestToken()

	got, err := validateControlledEmission(
		ctx,
		token,
		sdkmath.NewInt(300),
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if got.MintedInPeriod.String() != "900" {
		t.Fatalf(
			"expected minted in period 900, got %s",
			got.MintedInPeriod.String(),
		)
	}

	if got.PeriodStart != 1000 {
		t.Fatalf(
			"expected period start 1000, got %d",
			got.PeriodStart,
		)
	}
}

func TestValidateControlledEmissionLimitExceeded(
	t *testing.T,
) {
	ctx := sdk.WrapSDKContext(
		controlledEmissionTestContext(t, 1050),
	)

	token := controlledEmissionTestToken()

	_, err := validateControlledEmission(
		ctx,
		token,
		sdkmath.NewInt(500),
	)

	if !errors.Is(
		err,
		types.ErrMintLimitExceeded,
	) {
		t.Fatalf(
			"expected ErrMintLimitExceeded, got %v",
			err,
		)
	}
}

func TestValidateControlledEmissionNewPeriod(
	t *testing.T,
) {
	ctx := sdk.WrapSDKContext(
		controlledEmissionTestContext(t, 1110),
	)

	token := controlledEmissionTestToken()

	got, err := validateControlledEmission(
		ctx,
		token,
		sdkmath.NewInt(300),
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if got.MintedInPeriod.String() != "300" {
		t.Fatalf(
			"expected reset counter 300, got %s",
			got.MintedInPeriod.String(),
		)
	}

	if got.PeriodStart != 1100 {
		t.Fatalf(
			"expected period start 1100, got %d",
			got.PeriodStart,
		)
	}
}

func TestValidateControlledEmissionMultiplePeriodsElapsed(
	t *testing.T,
) {
	ctx := sdk.WrapSDKContext(
		controlledEmissionTestContext(t, 1260),
	)

	token := controlledEmissionTestToken()

	got, err := validateControlledEmission(
		ctx,
		token,
		sdkmath.NewInt(250),
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if got.MintedInPeriod.String() != "250" {
		t.Fatalf(
			"expected reset counter 250, got %s",
			got.MintedInPeriod.String(),
		)
	}

	if got.PeriodStart != 1200 {
		t.Fatalf(
			"expected period start 1200, got %d",
			got.PeriodStart,
		)
	}
}

func TestValidateControlledEmissionExactBoundary(
	t *testing.T,
) {
	ctx := sdk.WrapSDKContext(
		controlledEmissionTestContext(t, 1100),
	)

	token := controlledEmissionTestToken()

	got, err := validateControlledEmission(
		ctx,
		token,
		sdkmath.NewInt(1000),
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if got.MintedInPeriod.String() != "1000" {
		t.Fatalf(
			"expected minted in period 1000, got %s",
			got.MintedInPeriod.String(),
		)
	}

	if got.PeriodStart != 1100 {
		t.Fatalf(
			"expected period start 1100, got %d",
			got.PeriodStart,
		)
	}
}

func TestValidateControlledEmissionInvalidStoredState(
	t *testing.T,
) {
	ctx := sdk.WrapSDKContext(
		controlledEmissionTestContext(t, 1050),
	)

	tests := []struct {
		name      string
		mutate    func(*types.ServerToken)
		wantError error
	}{
		{
			name: "zero mint limit",
			mutate: func(token *types.ServerToken) {
				token.MintLimit = "0"
			},
			wantError: types.ErrInvalidMintLimit,
		},
		{
			name: "invalid minted in period",
			mutate: func(token *types.ServerToken) {
				token.MintedInPeriod = "abc"
			},
			wantError: types.ErrInvalidMintLimit,
		},
		{
			name: "zero period",
			mutate: func(token *types.ServerToken) {
				token.MintPeriodSeconds = 0
			},
			wantError: types.ErrInvalidMintPeriod,
		},
		{
			name: "zero period start",
			mutate: func(token *types.ServerToken) {
				token.MintPeriodStart = 0
			},
			wantError: types.ErrInvalidMintPeriod,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := controlledEmissionTestToken()
			tt.mutate(&token)

			_, err := validateControlledEmission(
				ctx,
				token,
				sdkmath.NewInt(1),
			)

			if !errors.Is(
				err,
				tt.wantError,
			) {
				t.Fatalf(
					"expected %v, got %v",
					tt.wantError,
					err,
				)
			}
		})
	}
}
