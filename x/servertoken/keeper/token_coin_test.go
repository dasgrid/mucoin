package keeper

import (
	"errors"
	"testing"

	sdkmath "cosmossdk.io/math"

	"mucoin/x/servertoken/types"
)

func TestServerTokenCoinSuccess(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	err := f.keeper.ServerToken.Set(
		f.ctx,
		1,
		types.ServerToken{
			ServerId:  1,
			Denom:     "server/1/gold",
			Name:      "Gold",
			Symbol:    "GLD",
			Subdenom:  "gold",
			Decimals:  6,
			Admin:     serverTokenTestAddress(t, f, 20),
			MaxSupply: "1000000",
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	coin, err := f.keeper.serverTokenCoin(
		f.ctx,
		1,
		sdkmath.NewInt(100),
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if coin.Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected denom %q",
			coin.Denom,
		)
	}

	if !coin.Amount.Equal(
		sdkmath.NewInt(100),
	) {
		t.Fatalf(
			"unexpected amount %s",
			coin.Amount.String(),
		)
	}
}

func TestServerTokenCoinRejectsNativeDenom(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	err := f.keeper.ServerToken.Set(
		f.ctx,
		1,
		types.ServerToken{
			ServerId:  1,
			Denom:     types.BaseDenom,
			Name:      "Invalid",
			Symbol:    "BAD",
			Subdenom:  "bad",
			Decimals:  6,
			Admin:     serverTokenTestAddress(t, f, 21),
			MaxSupply: "1000000",
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	_, err = f.keeper.serverTokenCoin(
		f.ctx,
		1,
		sdkmath.NewInt(100),
	)

	if err == nil {
		t.Fatal(
			"expected native denom to be rejected",
		)
	}

	if !errors.Is(
		err,
		types.ErrNativeDenom,
	) {
		t.Fatalf(
			"expected ErrNativeDenom, got %v",
			err,
		)
	}
}

func TestServerTokenCoinNotFound(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	_, err := f.keeper.serverTokenCoin(
		f.ctx,
		999,
		sdkmath.NewInt(100),
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !errors.Is(
		err,
		types.ErrTokenNotFound,
	) {
		t.Fatalf(
			"expected ErrTokenNotFound, got %v",
			err,
		)
	}
}

func TestServerTokenCoinInvalidAmount(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	err := f.keeper.ServerToken.Set(
		f.ctx,
		1,
		types.ServerToken{
			ServerId:  1,
			Denom:     "server/1/gold",
			Name:      "Gold",
			Symbol:    "GLD",
			Subdenom:  "gold",
			Decimals:  6,
			Admin:     serverTokenTestAddress(t, f, 22),
			MaxSupply: "1000000",
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	tests := []struct {
		name   string
		amount sdkmath.Int
	}{
		{
			name:   "zero",
			amount: sdkmath.ZeroInt(),
		},
		{
			name:   "negative",
			amount: sdkmath.NewInt(-1),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := f.keeper.serverTokenCoin(
				f.ctx,
				1,
				tt.amount,
			)

			if err == nil {
				t.Fatal("expected error")
			}

			if !errors.Is(
				err,
				types.ErrInvalidSupply,
			) {
				t.Fatalf(
					"expected ErrInvalidSupply, got %v",
					err,
				)
			}
		})
	}
}

func TestServerTokenCoinRejectsMismatchedServerDenom(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	err := f.keeper.ServerToken.Set(
		f.ctx,
		1,
		types.ServerToken{
			ServerId:  1,
			Denom:     "server/999/gold",
			Name:      "Gold",
			Symbol:    "GLD",
			Subdenom:  "gold",
			Decimals:  6,
			Admin:     serverTokenTestAddress(t, f, 23),
			MaxSupply: "1000000",
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	_, err = f.keeper.serverTokenCoin(
		f.ctx,
		1,
		sdkmath.NewInt(100),
	)

	if err == nil {
		t.Fatal(
			"expected mismatched server denom to be rejected",
		)
	}

	if !errors.Is(
		err,
		types.ErrInvalidSubdenom,
	) {
		t.Fatalf(
			"expected ErrInvalidSubdenom, got %v",
			err,
		)
	}
}

func TestServerTokenCoinRejectsMismatchedSubdenom(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	err := f.keeper.ServerToken.Set(
		f.ctx,
		1,
		types.ServerToken{
			ServerId:  1,
			Denom:     "server/1/gold",
			Name:      "Gold",
			Symbol:    "GLD",
			Subdenom:  "silver",
			Decimals:  6,
			Admin:     serverTokenTestAddress(t, f, 24),
			MaxSupply: "1000000",
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	_, err = f.keeper.serverTokenCoin(
		f.ctx,
		1,
		sdkmath.NewInt(100),
	)

	if err == nil {
		t.Fatal(
			"expected mismatched subdenom to be rejected",
		)
	}

	if !errors.Is(
		err,
		types.ErrInvalidSubdenom,
	) {
		t.Fatalf(
			"expected ErrInvalidSubdenom, got %v",
			err,
		)
	}
}
