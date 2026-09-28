package keeper

import (
	"errors"
	"testing"

	sdkmath "cosmossdk.io/math"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

func validBurnRequest(
	creator string,
) *types.MsgBurnServerToken {
	return &types.MsgBurnServerToken{
		Creator:  creator,
		ServerId: 1,
		Amount:   "100",
	}
}

func storeBurnTestToken(
	t *testing.T,
	f *createServerChecksFixture,
	admin string,
) {
	t.Helper()

	err := f.keeper.ServerToken.Set(
		f.ctx,
		1,
		types.ServerToken{
			ServerId:    1,
			Denom:       "server/1/gold",
			Name:        "Gold",
			Symbol:      "GLD",
			Subdenom:    "gold",
			Decimals:    6,
			Admin:       admin,
			MaxSupply:   "1000",
			MintEnabled: true,
			BurnEnabled: true,
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}
}

func TestValidateBurnServerTokenRequestSuccess(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 80)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	storeBurnTestToken(t, f, owner)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		spendable: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(500),
		},
	}

	got, err := f.keeper.validateBurnServerTokenRequest(
		f.ctx,
		validBurnRequest(owner),
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if !got.Amount.Equal(
		sdkmath.NewInt(100),
	) {
		t.Fatalf(
			"unexpected amount %s",
			got.Amount.String(),
		)
	}

	if got.Token.Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected denom %q",
			got.Token.Denom,
		)
	}

	if string(got.Creator) == "" {
		t.Fatal("expected creator address")
	}
}

func TestValidateBurnServerTokenRequestInsufficientBalance(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 81)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	storeBurnTestToken(t, f, owner)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		spendable: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(50),
		},
	}

	_, err := f.keeper.validateBurnServerTokenRequest(
		f.ctx,
		validBurnRequest(owner),
	)

	if err == nil {
		t.Fatal(
			"expected insufficient balance error",
		)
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
}

func TestValidateBurnServerTokenRequestBurnDisabled(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 82)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	storeBurnTestToken(t, f, owner)

	token, err := f.keeper.ServerToken.Get(
		f.ctx,
		1,
	)
	if err != nil {
		t.Fatalf(
			"failed to load token: %v",
			err,
		)
	}

	token.BurnEnabled = false

	if err := f.keeper.ServerToken.Set(
		f.ctx,
		1,
		token,
	); err != nil {
		t.Fatalf(
			"failed to update token: %v",
			err,
		)
	}

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		spendable: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(500),
		},
	}

	_, err = f.keeper.validateBurnServerTokenRequest(
		f.ctx,
		validBurnRequest(owner),
	)

	if !errors.Is(
		err,
		types.ErrBurnDisabled,
	) {
		t.Fatalf(
			"expected ErrBurnDisabled, got %v",
			err,
		)
	}
}

func TestValidateBurnServerTokenRequestInactiveServer(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 83)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_SUSPENDED,
	)

	storeBurnTestToken(t, f, owner)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		spendable: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(500),
		},
	}

	_, err := f.keeper.validateBurnServerTokenRequest(
		f.ctx,
		validBurnRequest(owner),
	)

	if !errors.Is(
		err,
		types.ErrServerNotActive,
	) {
		t.Fatalf(
			"expected ErrServerNotActive, got %v",
			err,
		)
	}
}

func TestValidateBurnServerTokenRequestUnauthorized(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 84)
	other := serverTokenTestAddress(t, f, 85)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	storeBurnTestToken(t, f, owner)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		spendable: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(500),
		},
	}

	_, err := f.keeper.validateBurnServerTokenRequest(
		f.ctx,
		validBurnRequest(other),
	)

	if !errors.Is(
		err,
		types.ErrUnauthorized,
	) {
		t.Fatalf(
			"expected ErrUnauthorized, got %v",
			err,
		)
	}
}

func TestValidateBurnServerTokenRequestRejectsNativeDenom(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 86)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	err := f.keeper.ServerToken.Set(
		f.ctx,
		1,
		types.ServerToken{
			ServerId:    1,
			Denom:       types.BaseDenom,
			Name:        "Invalid",
			Symbol:      "BAD",
			Subdenom:    "bad",
			Decimals:    6,
			Admin:       owner,
			MaxSupply:   "1000",
			BurnEnabled: true,
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		spendable: map[string]sdkmath.Int{
			types.BaseDenom: sdkmath.NewInt(500),
		},
	}

	_, err = f.keeper.validateBurnServerTokenRequest(
		f.ctx,
		validBurnRequest(owner),
	)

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

func TestValidateBurnServerTokenRequestInvalidAmount(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	tests := []string{
		"",
		"0",
		"-1",
		"abc",
	}

	for _, amount := range tests {
		t.Run(amount, func(t *testing.T) {
			req := &types.MsgBurnServerToken{
				ServerId: 1,
				Amount:   amount,
			}

			_, err := f.keeper.
				validateBurnServerTokenRequest(
					f.ctx,
					req,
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
	}
}
