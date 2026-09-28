package keeper

import (
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/servertoken/types"
)

func TestCalculateTokenQueryStateFixed(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(1000),
		},
	}

	token := types.ServerToken{
		ServerId:    1,
		Denom:       "server/1/gold",
		Subdenom:    "gold",
		MaxSupply:   "1000",
		SupplyModel: types.SupplyModel_SUPPLY_MODEL_FIXED,
	}

	got, err := f.keeper.calculateTokenQueryState(
		f.ctx,
		token,
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if got.CurrentSupply != "1000" {
		t.Fatalf(
			"expected current supply 1000, got %q",
			got.CurrentSupply,
		)
	}

	if got.RemainingMint != "0" {
		t.Fatalf(
			"expected remaining mint 0, got %q",
			got.RemainingMint,
		)
	}

	if got.PeriodEnd != 0 {
		t.Fatalf(
			"expected period end 0, got %d",
			got.PeriodEnd,
		)
	}
}

func TestCalculateTokenQueryStateCapped(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(700),
		},
	}

	token := types.ServerToken{
		ServerId:    1,
		Denom:       "server/1/gold",
		Subdenom:    "gold",
		MaxSupply:   "1000",
		SupplyModel: types.SupplyModel_SUPPLY_MODEL_CAPPED,
	}

	got, err := f.keeper.calculateTokenQueryState(
		f.ctx,
		token,
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if got.CurrentSupply != "700" {
		t.Fatalf(
			"expected current supply 700, got %q",
			got.CurrentSupply,
		)
	}

	if got.RemainingMint != "300" {
		t.Fatalf(
			"expected remaining mint 300, got %q",
			got.RemainingMint,
		)
	}

	if got.PeriodEnd != 0 {
		t.Fatalf(
			"expected period end 0, got %d",
			got.PeriodEnd,
		)
	}
}

func TestCalculateTokenQueryStateControlled(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(5000),
		},
	}

	token := types.ServerToken{
		ServerId:          1,
		Denom:             "server/1/gold",
		Subdenom:          "gold",
		MaxSupply:         "10000",
		SupplyModel:       types.SupplyModel_SUPPLY_MODEL_CONTROLLED,
		MintLimit:         "1000",
		MintPeriodSeconds: 100,
		MintedInPeriod:    "600",
		MintPeriodStart:   1000,
	}

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockTime(time.Unix(1050, 0)),
	)

	got, err := f.keeper.calculateTokenQueryState(
		ctx,
		token,
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if got.CurrentSupply != "5000" {
		t.Fatalf(
			"expected current supply 5000, got %q",
			got.CurrentSupply,
		)
	}

	if got.RemainingMint != "400" {
		t.Fatalf(
			"expected remaining mint 400, got %q",
			got.RemainingMint,
		)
	}

	if got.PeriodEnd != 1100 {
		t.Fatalf(
			"expected period end 1100, got %d",
			got.PeriodEnd,
		)
	}
}

func TestCalculateTokenQueryStateControlledLimitedByMaxSupply(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(9800),
		},
	}

	token := types.ServerToken{
		ServerId:          1,
		Denom:             "server/1/gold",
		Subdenom:          "gold",
		MaxSupply:         "10000",
		SupplyModel:       types.SupplyModel_SUPPLY_MODEL_CONTROLLED,
		MintLimit:         "1000",
		MintPeriodSeconds: 100,
		MintedInPeriod:    "100",
		MintPeriodStart:   1000,
	}

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockTime(time.Unix(1050, 0)),
	)

	got, err := f.keeper.calculateTokenQueryState(
		ctx,
		token,
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if got.RemainingMint != "200" {
		t.Fatalf(
			"expected remaining mint 200, got %q",
			got.RemainingMint,
		)
	}
}

func TestCalculateTokenQueryStateControlledExpiredPeriod(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(5000),
		},
	}

	token := types.ServerToken{
		ServerId:          1,
		Denom:             "server/1/gold",
		Subdenom:          "gold",
		MaxSupply:         "10000",
		SupplyModel:       types.SupplyModel_SUPPLY_MODEL_CONTROLLED,
		MintLimit:         "1000",
		MintPeriodSeconds: 100,
		MintedInPeriod:    "900",
		MintPeriodStart:   1000,
	}

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockTime(time.Unix(1260, 0)),
	)

	got, err := f.keeper.calculateTokenQueryState(
		ctx,
		token,
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if got.RemainingMint != "1000" {
		t.Fatalf(
			"expected reset remaining mint 1000, got %q",
			got.RemainingMint,
		)
	}

	if got.PeriodEnd != 1300 {
		t.Fatalf(
			"expected period end 1300, got %d",
			got.PeriodEnd,
		)
	}

	// Query calculation must not mutate persistent token state.
	if token.MintedInPeriod != "900" {
		t.Fatalf(
			"query mutated token minted-in-period: %q",
			token.MintedInPeriod,
		)
	}

	if token.MintPeriodStart != 1000 {
		t.Fatalf(
			"query mutated token period start: %d",
			token.MintPeriodStart,
		)
	}
}
