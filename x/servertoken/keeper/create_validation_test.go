package keeper

import (
	"errors"
	"strings"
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

	t.Run("name at minimum length", func(t *testing.T) {
		req := validCreateRequest()
		req.Name = "MU"

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got.Name != "MU" {
			t.Fatalf("unexpected name %q", got.Name)
		}
	})

	t.Run("name at maximum length", func(t *testing.T) {
		req := validCreateRequest()
		req.Name = strings.Repeat("N", maxTokenNameLength)

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got.Name != req.Name {
			t.Fatalf("unexpected name %q", got.Name)
		}
	})

	t.Run("symbol at maximum length", func(t *testing.T) {
		req := validCreateRequest()
		req.Symbol = strings.Repeat("S", maxTokenSymbolLength)

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got.Symbol != req.Symbol {
			t.Fatalf("unexpected symbol %q", got.Symbol)
		}
	})

	t.Run("unicode name at maximum character length", func(t *testing.T) {
		req := validCreateRequest()
		req.Name = strings.Repeat("é", maxTokenNameLength)

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got.Name != req.Name {
			t.Fatalf("unexpected name %q", got.Name)
		}
	})

	t.Run("name allows unicode letters", func(t *testing.T) {
		req := validCreateRequest()
		req.Name = "MüCoin Gold"

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got.Name != req.Name {
			t.Fatalf("unexpected name %q", got.Name)
		}
	})

	t.Run("name allows hyphen", func(t *testing.T) {
		req := validCreateRequest()
		req.Name = "MU-Classic"

		_, err := validateCreateServerTokenRequest(req, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("name allows apostrophe", func(t *testing.T) {
		req := validCreateRequest()
		req.Name = "Dragon's Coin"

		_, err := validateCreateServerTokenRequest(req, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("subdenom at minimum length", func(t *testing.T) {
		req := validCreateRequest()
		req.Subdenom = "abc"

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got.Subdenom != "abc" {
			t.Fatalf("unexpected subdenom %q", got.Subdenom)
		}
	})

	t.Run("subdenom at maximum length", func(t *testing.T) {
		req := validCreateRequest()
		req.Subdenom = strings.Repeat("a", maxTokenSubdenomLength)

		got, err := validateCreateServerTokenRequest(
			req,
			params,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got.Subdenom != req.Subdenom {
			t.Fatalf("unexpected subdenom %q", got.Subdenom)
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
			name: "whitespace symbol",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Symbol = "   "
			},
			wantError: types.ErrInvalidSymbol,
		},
		{
			name: "name below minimum length",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Name = "A"
			},
			wantError: types.ErrInvalidName,
		},
		{
			name: "name exceeds maximum length",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Name = strings.Repeat("N", maxTokenNameLength+1)
			},
			wantError: types.ErrInvalidName,
		},
		{
			name: "unicode name exceeds maximum character length",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Name = strings.Repeat("é", maxTokenNameLength+1)
			},
			wantError: types.ErrInvalidName,
		},
		{
			name: "symbol exceeds maximum length",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Symbol = strings.Repeat("S", maxTokenSymbolLength+1)
			},
			wantError: types.ErrInvalidSymbol,
		},
		{
			name: "symbol too short",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Symbol = "M"
			},
			wantError: types.ErrInvalidSymbol,
		},
		{
			name: "symbol lowercase",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Symbol = "mucom"
			},
			wantError: types.ErrInvalidSymbol,
		},
		{
			name: "symbol starts with number",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Symbol = "1MUC"
			},
			wantError: types.ErrInvalidSymbol,
		},
		{
			name: "symbol contains dash",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Symbol = "MU-COM"
			},
			wantError: types.ErrInvalidSymbol,
		},
		{
			name: "symbol contains underscore",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Symbol = "MU_COM"
			},
			wantError: types.ErrInvalidSymbol,
		},
		{
			name: "symbol contains space",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Symbol = "MU COM"
			},
			wantError: types.ErrInvalidSymbol,
		},
		{
			name: "symbol contains unicode",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Symbol = "MÜC"
			},
			wantError: types.ErrInvalidSymbol,
		},
		{
			name: "name contains emoji",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Name = "MU Coin 🚀"
			},
			wantError: types.ErrInvalidName,
		},
		{
			name: "name contains newline",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Name = "MU\nCoin"
			},
			wantError: types.ErrInvalidName,
		},
		{
			name: "name contains tab",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Name = "MU\tCoin"
			},
			wantError: types.ErrInvalidName,
		},
		{
			name: "name contains unsupported symbol",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Name = "MU@Coin"
			},
			wantError: types.ErrInvalidName,
		},
		{
			name: "subdenom too short",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Subdenom = "ab"
			},
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name: "subdenom too long",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Subdenom = strings.Repeat("a", maxTokenSubdenomLength+1)
			},
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name: "subdenom uppercase",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Subdenom = "Mucoin"
			},
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name: "subdenom starts with number",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Subdenom = "1coin"
			},
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name: "subdenom contains dash",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Subdenom = "mu-coin"
			},
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name: "subdenom contains underscore",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Subdenom = "mu_coin"
			},
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name: "subdenom contains space",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Subdenom = "mu coin"
			},
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name: "subdenom contains unicode",
			mutate: func(req *types.MsgCreateServerToken) {
				req.Subdenom = "mücoin"
			},
			wantError: types.ErrInvalidSubdenom,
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
