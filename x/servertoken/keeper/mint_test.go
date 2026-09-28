package keeper

import (
	"errors"
	"testing"

	sdkmath "cosmossdk.io/math"

	"mucoin/x/servertoken/types"
)

func TestMintServerTokenToAccountSuccess(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	recipient := serverTokenTestAddress(t, f, 40)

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
			Admin:     recipient,
			MaxSupply: "1000000",
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	err = f.keeper.mintServerTokenToAccount(
		f.ctx,
		1,
		sdkmath.NewInt(100),
		recipient,
	)
	if err != nil {
		t.Fatalf(
			"unexpected mint error: %v",
			err,
		)
	}

	if bankKeeper.mintCalls != 1 {
		t.Fatalf(
			"expected 1 mint call, got %d",
			bankKeeper.mintCalls,
		)
	}

	if bankKeeper.lastMintModule != types.ModuleName {
		t.Fatalf(
			"expected mint module %q, got %q",
			types.ModuleName,
			bankKeeper.lastMintModule,
		)
	}

	if len(bankKeeper.lastMintCoins) != 1 {
		t.Fatalf(
			"expected 1 minted coin, got %d",
			len(bankKeeper.lastMintCoins),
		)
	}

	minted := bankKeeper.lastMintCoins[0]

	if minted.Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected minted denom %q",
			minted.Denom,
		)
	}

	if !minted.Amount.Equal(
		sdkmath.NewInt(100),
	) {
		t.Fatalf(
			"unexpected minted amount %s",
			minted.Amount.String(),
		)
	}

	if bankKeeper.sendModuleCalls != 1 {
		t.Fatalf(
			"expected 1 module-to-account send, got %d",
			bankKeeper.sendModuleCalls,
		)
	}

	if bankKeeper.lastSendModule != types.ModuleName {
		t.Fatalf(
			"expected send module %q, got %q",
			types.ModuleName,
			bankKeeper.lastSendModule,
		)
	}

	expectedRecipient, err := f.addressCodec.StringToBytes(
		recipient,
	)
	if err != nil {
		t.Fatalf(
			"failed to decode recipient: %v",
			err,
		)
	}

	if string(bankKeeper.lastSendTo) != string(expectedRecipient) {
		t.Fatal("unexpected recipient address")
	}

	if len(bankKeeper.lastSendCoins) != 1 {
		t.Fatalf(
			"expected 1 sent coin, got %d",
			len(bankKeeper.lastSendCoins),
		)
	}

	sent := bankKeeper.lastSendCoins[0]

	if sent.Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected sent denom %q",
			sent.Denom,
		)
	}

	if !sent.Amount.Equal(
		sdkmath.NewInt(100),
	) {
		t.Fatalf(
			"unexpected sent amount %s",
			sent.Amount.String(),
		)
	}
}

func TestMintServerTokenToAccountRejectsNativeDenom(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	recipient := serverTokenTestAddress(t, f, 41)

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
			Admin:     recipient,
			MaxSupply: "1000000",
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	err = f.keeper.mintServerTokenToAccount(
		f.ctx,
		1,
		sdkmath.NewInt(100),
		recipient,
	)

	if err == nil {
		t.Fatal(
			"expected native denom mint to fail",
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

	if bankKeeper.mintCalls != 0 {
		t.Fatalf(
			"expected 0 mint calls, got %d",
			bankKeeper.mintCalls,
		)
	}

	if bankKeeper.sendModuleCalls != 0 {
		t.Fatalf(
			"expected 0 send calls, got %d",
			bankKeeper.sendModuleCalls,
		)
	}
}

func TestMintServerTokenToAccountInvalidRecipient(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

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
			Admin:     "invalid",
			MaxSupply: "1000000",
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	err = f.keeper.mintServerTokenToAccount(
		f.ctx,
		1,
		sdkmath.NewInt(100),
		"invalid",
	)

	if err == nil {
		t.Fatal(
			"expected invalid recipient error",
		)
	}

	if !errors.Is(
		err,
		types.ErrInvalidRecipient,
	) {
		t.Fatalf(
			"expected ErrInvalidRecipient, got %v",
			err,
		)
	}

	if bankKeeper.mintCalls != 0 {
		t.Fatalf(
			"expected 0 mint calls, got %d",
			bankKeeper.mintCalls,
		)
	}
}
