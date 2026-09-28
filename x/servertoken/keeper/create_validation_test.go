package keeper

import (
	"errors"
	"testing"

	"mucoin/x/servertoken/types"
)

func validCreateRequest() *types.MsgCreateServerToken {
	return &types.MsgCreateServerToken{
		Creator:       "muc1test",
		ServerId:      1,
		Name:          "MU Classic Gold",
		Symbol:        "MCG",
		Subdenom:      "gold",
		Decimals:      6,
		MaxSupply:     "1000000000000",
		InitialSupply: "1000000",
		SupplyModel:   types.SupplyModel_SUPPLY_MODEL_CAPPED,
	}
}

func TestValidateCreateServerTokenRequest(t *testing.T) {
	params := types.DefaultParams()

	t.Run("valid request", func(t *testing.T) {
		req := validCreateRequest()

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got.Denom != "server/1/gold" {
			t.Fatalf(
				"expected denom %q, got %q",
				"server/1/gold",
				got.Denom,
			)
		}

		if got.Name != "MU Classic Gold" {
			t.Fatalf(
				"unexpected name %q",
				got.Name,
			)
		}

		if got.Symbol != "MCG" {
			t.Fatalf(
				"unexpected symbol %q",
				got.Symbol,
			)
		}

		if got.MaxSupply.String() != "1000000000000" {
			t.Fatalf(
				"unexpected max supply %s",
				got.MaxSupply.String(),
			)
		}

		if got.InitialSupply.String() != "1000000" {
			t.Fatalf(
				"unexpected initial supply %s",
				got.InitialSupply.String(),
			)
		}
	})

	tests := []struct {
		name      string
		mutate    func(*types.MsgCreateServerToken)
		wantError error
	}{
		{
			name: "zero server id",
			mutate: func(req *types.MsgCreateServerToken) {
				req.ServerId = 0
			},
			wantError: types.ErrServerNotFound,
		},
		{
			name: "empty name",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Name = "   "
			},
			wantError: types.ErrInvalidName,
		},
		{
			name: "empty symbol",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Symbol = ""
			},
			wantError: types.ErrInvalidSymbol,
		},
		{
			name: "invalid subdenom",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Subdenom = "foo/bar"
			},
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name: "too many decimals",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Decimals = 19
			},
			wantError: types.ErrInvalidDecimals,
		},
		{
			name: "invalid max supply",
			mutate: func(req *types.MsgCreateServerToken) {
				req.MaxSupply = "abc"
			},
			wantError: types.ErrInvalidSupply,
		},
		{
			name: "zero max supply",
			mutate: func(req *types.MsgCreateServerToken) {
				req.MaxSupply = "0"
			},
			wantError: types.ErrInvalidSupply,
		},
		{
			name: "negative max supply",
			mutate: func(req *types.MsgCreateServerToken) {
				req.MaxSupply = "-1"
			},
			wantError: types.ErrInvalidSupply,
		},
		{
			name: "invalid initial supply",
			mutate: func(req *types.MsgCreateServerToken) {
				req.InitialSupply = "abc"
			},
			wantError: types.ErrInvalidSupply,
		},
		{
			name: "negative initial supply",
			mutate: func(req *types.MsgCreateServerToken) {
				req.InitialSupply = "-1"
			},
			wantError: types.ErrInvalidSupply,
		},
		{
			name: "initial supply exceeds max supply",
			mutate: func(req *types.MsgCreateServerToken) {
				req.MaxSupply = "100"
				req.InitialSupply = "101"
			},
			wantError: types.ErrMaxSupplyExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validCreateRequest()
			tt.mutate(req)

			_, err := validateCreateServerTokenRequest(
				req,
				params,
			)

			if err == nil {
				t.Fatalf(
					"expected error %v, got nil",
					tt.wantError,
				)
			}

			if !errors.Is(err, tt.wantError) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantError,
					err,
				)
			}
		})
	}
}

func TestValidateCreateServerTokenRequestNil(t *testing.T) {
	_, err := validateCreateServerTokenRequest(
		nil,
		types.DefaultParams(),
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !errors.Is(err, types.ErrInvalidSigner) {
		t.Fatalf(
			"expected ErrInvalidSigner, got %v",
			err,
		)
	}
}

func TestValidateCreateServerTokenSupplyModels(
	t *testing.T,
) {
	params := types.DefaultParams()

	t.Run("fixed valid", func(t *testing.T) {
		req := validCreateRequest()
		req.SupplyModel =
			types.SupplyModel_SUPPLY_MODEL_FIXED
		req.MaxSupply = "1000"
		req.InitialSupply = "1000"
		req.MintLimit = ""
		req.MintPeriodSeconds = 0

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf(
				"unexpected error: %v",
				err,
			)
		}

		if got.MintEnabled {
			t.Fatal(
				"fixed supply must disable minting",
			)
		}
	})

	t.Run("fixed initial must equal max", func(t *testing.T) {
		req := validCreateRequest()
		req.SupplyModel =
			types.SupplyModel_SUPPLY_MODEL_FIXED
		req.MaxSupply = "1000"
		req.InitialSupply = "500"

		_, err := validateCreateServerTokenRequest(
			req,
			params,
		)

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

	t.Run("capped valid", func(t *testing.T) {
		req := validCreateRequest()
		req.SupplyModel =
			types.SupplyModel_SUPPLY_MODEL_CAPPED
		req.MaxSupply = "1000"
		req.InitialSupply = "100"

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf(
				"unexpected error: %v",
				err,
			)
		}

		if !got.MintEnabled {
			t.Fatal(
				"capped supply must enable minting",
			)
		}
	})

	t.Run("capped rejects mint limit", func(t *testing.T) {
		req := validCreateRequest()
		req.SupplyModel =
			types.SupplyModel_SUPPLY_MODEL_CAPPED
		req.MintLimit = "100"

		_, err := validateCreateServerTokenRequest(
			req,
			params,
		)

		if !errors.Is(
			err,
			types.ErrInvalidMintLimit,
		) {
			t.Fatalf(
				"expected ErrInvalidMintLimit, got %v",
				err,
			)
		}
	})

	t.Run("controlled valid", func(t *testing.T) {
		req := validCreateRequest()
		req.SupplyModel =
			types.SupplyModel_SUPPLY_MODEL_CONTROLLED
		req.MaxSupply = "1000"
		req.InitialSupply = "100"
		req.MintLimit = "50"
		req.MintPeriodSeconds = 2592000

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf(
				"unexpected error: %v",
				err,
			)
		}

		if !got.MintEnabled {
			t.Fatal(
				"controlled supply must enable minting",
			)
		}

		if got.MintLimit.String() != "50" {
			t.Fatalf(
				"unexpected mint limit %s",
				got.MintLimit.String(),
			)
		}

		if got.MintPeriodSeconds != 2592000 {
			t.Fatalf(
				"unexpected mint period %d",
				got.MintPeriodSeconds,
			)
		}
	})

	t.Run("controlled requires mint limit", func(t *testing.T) {
		req := validCreateRequest()
		req.SupplyModel =
			types.SupplyModel_SUPPLY_MODEL_CONTROLLED
		req.MintLimit = "0"
		req.MintPeriodSeconds = 2592000

		_, err := validateCreateServerTokenRequest(
			req,
			params,
		)

		if !errors.Is(
			err,
			types.ErrInvalidMintLimit,
		) {
			t.Fatalf(
				"expected ErrInvalidMintLimit, got %v",
				err,
			)
		}
	})

	t.Run("controlled requires period", func(t *testing.T) {
		req := validCreateRequest()
		req.SupplyModel =
			types.SupplyModel_SUPPLY_MODEL_CONTROLLED
		req.MintLimit = "50"
		req.MintPeriodSeconds = 0

		_, err := validateCreateServerTokenRequest(
			req,
			params,
		)

		if !errors.Is(
			err,
			types.ErrInvalidMintPeriod,
		) {
			t.Fatalf(
				"expected ErrInvalidMintPeriod, got %v",
				err,
			)
		}
	})

	t.Run("unspecified rejected", func(t *testing.T) {
		req := validCreateRequest()
		req.SupplyModel =
			types.SupplyModel_SUPPLY_MODEL_UNSPECIFIED

		_, err := validateCreateServerTokenRequest(
			req,
			params,
		)

		if !errors.Is(
			err,
			types.ErrInvalidSupplyModel,
		) {
			t.Fatalf(
				"expected ErrInvalidSupplyModel, got %v",
				err,
			)
		}
	})

	t.Run("unknown enum rejected", func(t *testing.T) {
		req := validCreateRequest()
		req.SupplyModel = types.SupplyModel(99)

		_, err := validateCreateServerTokenRequest(
			req,
			params,
		)

		if !errors.Is(
			err,
			types.ErrInvalidSupplyModel,
		) {
			t.Fatalf(
				"expected ErrInvalidSupplyModel, got %v",
				err,
			)
		}
	})
}
