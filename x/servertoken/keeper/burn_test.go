package keeper

import (
	"errors"
	"testing"

	sdkmath "cosmossdk.io/math"

	"mucoin/x/servertoken/types"
)

func TestBurnServerTokenFromAccountSuccess(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	accountString := serverTokenTestAddress(t, f, 90)

	accountBytes, err := f.addressCodec.StringToBytes(
		accountString,
	)
	if err != nil {
		t.Fatalf(
			"failed to decode account: %v",
			err,
		)
	}

	storeBurnTestToken(
		t,
		f,
		accountString,
	)

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	err = f.keeper.burnServerTokenFromAccount(
		f.ctx,
		1,
		sdkmath.NewInt(100),
		accountBytes,
	)
	if err != nil {
		t.Fatalf(
			"unexpected burn error: %v",
			err,
		)
	}

	if bankKeeper.sendAccountCalls != 1 {
		t.Fatalf(
			"expected 1 account-to-module send, got %d",
			bankKeeper.sendAccountCalls,
		)
	}

	if bankKeeper.lastSendToModule != types.ModuleName {
		t.Fatalf(
			"expected destination module %q, got %q",
			types.ModuleName,
			bankKeeper.lastSendToModule,
		)
	}

	if string(bankKeeper.lastSendFrom) != string(accountBytes) {
		t.Fatal("unexpected source account")
	}

	if len(bankKeeper.lastSendAccountCoins) != 1 {
		t.Fatalf(
			"expected 1 sent coin, got %d",
			len(bankKeeper.lastSendAccountCoins),
		)
	}

	sent := bankKeeper.lastSendAccountCoins[0]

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

	if bankKeeper.burnCalls != 1 {
		t.Fatalf(
			"expected 1 burn call, got %d",
			bankKeeper.burnCalls,
		)
	}

	if bankKeeper.lastBurnModule != types.ModuleName {
		t.Fatalf(
			"expected burn module %q, got %q",
			types.ModuleName,
			bankKeeper.lastBurnModule,
		)
	}

	if len(bankKeeper.lastBurnCoins) != 1 {
		t.Fatalf(
			"expected 1 burned coin, got %d",
			len(bankKeeper.lastBurnCoins),
		)
	}

	burned := bankKeeper.lastBurnCoins[0]

	if burned.Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected burned denom %q",
			burned.Denom,
		)
	}

	if !burned.Amount.Equal(
		sdkmath.NewInt(100),
	) {
		t.Fatalf(
			"unexpected burned amount %s",
			burned.Amount.String(),
		)
	}
}

func TestBurnServerTokenFromAccountRejectsNativeDenom(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	accountString := serverTokenTestAddress(t, f, 91)

	accountBytes, err := f.addressCodec.StringToBytes(
		accountString,
	)
	if err != nil {
		t.Fatalf(
			"failed to decode account: %v",
			err,
		)
	}

	err = f.keeper.ServerToken.Set(
		f.ctx,
		1,
		types.ServerToken{
			ServerId:  1,
			Denom:     types.BaseDenom,
			Name:      "Invalid",
			Symbol:    "BAD",
			Subdenom:  "bad",
			Decimals:  6,
			Admin:     accountString,
			MaxSupply: "1000",
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	err = f.keeper.burnServerTokenFromAccount(
		f.ctx,
		1,
		sdkmath.NewInt(100),
		accountBytes,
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

	if bankKeeper.sendAccountCalls != 0 {
		t.Fatalf(
			"expected 0 sends, got %d",
			bankKeeper.sendAccountCalls,
		)
	}

	if bankKeeper.burnCalls != 0 {
		t.Fatalf(
			"expected 0 burn calls, got %d",
			bankKeeper.burnCalls,
		)
	}
}
