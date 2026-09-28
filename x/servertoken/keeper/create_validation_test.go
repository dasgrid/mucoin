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
