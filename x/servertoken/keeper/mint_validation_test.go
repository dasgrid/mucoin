package keeper

import (
	"errors"
	"testing"

	sdkmath "cosmossdk.io/math"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

func validMintRequest(
	creator string,
	recipient string,
) *types.MsgMintServerToken {
	return &types.MsgMintServerToken{
		Creator:   creator,
		ServerId:  1,
		Amount:    "100",
		Recipient: recipient,
	}
}

func storeMintTestToken(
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
			SupplyModel: types.SupplyModel_SUPPLY_MODEL_CAPPED,
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}
}

func TestValidateMintServerTokenRequestSuccess(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 50)
	recipient := serverTokenTestAddress(t, f, 51)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	storeMintTestToken(t, f, owner)

	bankKeeper := &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(500),
		},
	}
	f.keeper.bankKeeper = bankKeeper

	got, err := f.keeper.validateMintServerTokenRequest(
		f.ctx,
		validMintRequest(owner, recipient),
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

	if got.Recipient != recipient {
		t.Fatalf(
			"unexpected recipient %q",
			got.Recipient,
		)
	}

	if got.Token.Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected denom %q",
			got.Token.Denom,
		)
	}
}

func TestValidateMintServerTokenRequestMaxSupply(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 52)
	recipient := serverTokenTestAddress(t, f, 53)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	storeMintTestToken(t, f, owner)

	bankKeeper := &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(950),
		},
	}
	f.keeper.bankKeeper = bankKeeper

	_, err := f.keeper.validateMintServerTokenRequest(
		f.ctx,
		validMintRequest(owner, recipient),
	)

	if err == nil {
		t.Fatal("expected max supply error")
	}

	if !errors.Is(
		err,
		types.ErrMaxSupplyExceeded,
	) {
		t.Fatalf(
			"expected ErrMaxSupplyExceeded, got %v",
			err,
		)
	}
}

func TestValidateMintServerTokenRequestMintDisabled(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 54)
	recipient := serverTokenTestAddress(t, f, 55)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	storeMintTestToken(t, f, owner)

	token, err := f.keeper.ServerToken.Get(f.ctx, 1)
	if err != nil {
		t.Fatalf(
			"failed to load token: %v",
			err,
		)
	}

	token.MintEnabled = false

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

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{}

	_, err = f.keeper.validateMintServerTokenRequest(
		f.ctx,
		validMintRequest(owner, recipient),
	)

	if !errors.Is(
		err,
		types.ErrMintDisabled,
	) {
		t.Fatalf(
			"expected ErrMintDisabled, got %v",
			err,
		)
	}
}

func TestValidateMintServerTokenRequestInactiveServer(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 56)
	recipient := serverTokenTestAddress(t, f, 57)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_SUSPENDED,
	)

	storeMintTestToken(t, f, owner)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{}

	_, err := f.keeper.validateMintServerTokenRequest(
		f.ctx,
		validMintRequest(owner, recipient),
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

func TestValidateMintServerTokenRequestUnauthorized(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 58)
	other := serverTokenTestAddress(t, f, 59)
	recipient := serverTokenTestAddress(t, f, 60)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	storeMintTestToken(t, f, owner)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{}

	_, err := f.keeper.validateMintServerTokenRequest(
		f.ctx,
		validMintRequest(other, recipient),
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

func TestValidateMintServerTokenRequestRejectsNativeDenom(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 61)
	recipient := serverTokenTestAddress(t, f, 62)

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
			MintEnabled: true,
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{}

	_, err = f.keeper.validateMintServerTokenRequest(
		f.ctx,
		validMintRequest(owner, recipient),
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

func TestValidateMintServerTokenRequestInvalidAmount(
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
			req := &types.MsgMintServerToken{
				ServerId: 1,
				Amount:   amount,
			}

			_, err := f.keeper.
				validateMintServerTokenRequest(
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
