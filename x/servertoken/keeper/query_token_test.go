package keeper

import (
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/servertoken/types"
)

func TestQueryTokenReturnsDerivedSupplyState(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	err := f.keeper.ServerToken.Set(
		f.ctx,
		1,
		types.ServerToken{
			ServerId:          1,
			Denom:             "server/1/gold",
			Name:              "Gold",
			Symbol:            "GLD",
			Subdenom:          "gold",
			Decimals:          6,
			Admin:             serverTokenTestAddress(t, f, 130),
			MaxSupply:         "10000",
			MintEnabled:       true,
			BurnEnabled:       true,
			SupplyModel:       types.SupplyModel_SUPPLY_MODEL_CONTROLLED,
			InitialSupply:     "1000",
			MintLimit:         "1000",
			MintPeriodSeconds: 100,
			MintedInPeriod:    "600",
			MintPeriodStart:   1000,
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(9800),
		},
	}

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockTime(time.Unix(1050, 0)),
	)

	queryServer := queryServer{
		k: f.keeper,
	}

	res, err := queryServer.Token(
		ctx,
		&types.QueryTokenRequest{
			ServerId: 1,
		},
	)
	if err != nil {
		t.Fatalf(
			"unexpected query error: %v",
			err,
		)
	}

	if res.Token.ServerId != 1 {
		t.Fatalf(
			"expected server id 1, got %d",
			res.Token.ServerId,
		)
	}

	if res.CurrentSupply != "9800" {
		t.Fatalf(
			"expected current supply 9800, got %q",
			res.CurrentSupply,
		)
	}

	// Period allowance is 400, but only 200 remain
	// before max supply is reached.
	if res.RemainingMint != "200" {
		t.Fatalf(
			"expected remaining mint 200, got %q",
			res.RemainingMint,
		)
	}

	if res.PeriodEnd != 1100 {
		t.Fatalf(
			"expected period end 1100, got %d",
			res.PeriodEnd,
		)
	}
}
