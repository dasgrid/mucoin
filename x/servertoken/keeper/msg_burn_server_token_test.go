package keeper

import (
	"errors"
	"testing"

	sdkmath "cosmossdk.io/math"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

func TestBurnServerTokenSuccess(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 100)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	storeBurnTestToken(
		t,
		f,
		owner,
	)

	bankKeeper := &mockServerTokenBankKeeper{
		spendable: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(500),
		},
	}
	f.keeper.bankKeeper = bankKeeper

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.BurnServerToken(
		f.ctx,
		&types.MsgBurnServerToken{
			Creator:  owner,
			ServerId: 1,
			Amount:   "100",
		},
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

func TestBurnServerTokenInsufficientBalanceRejected(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 101)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	storeBurnTestToken(
		t,
		f,
		owner,
	)

	bankKeeper := &mockServerTokenBankKeeper{
		spendable: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(50),
		},
	}
	f.keeper.bankKeeper = bankKeeper

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.BurnServerToken(
		f.ctx,
		&types.MsgBurnServerToken{
			Creator:  owner,
			ServerId: 1,
			Amount:   "100",
		},
	)

	if err == nil {
		t.Fatal(
			"expected insufficient balance rejection",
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

func TestBurnServerTokenNativeDenomRejected(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 102)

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

	bankKeeper := &mockServerTokenBankKeeper{
		spendable: map[string]sdkmath.Int{
			types.BaseDenom: sdkmath.NewInt(500),
		},
	}
	f.keeper.bankKeeper = bankKeeper

	ms := NewMsgServerImpl(f.keeper)

	_, err = ms.BurnServerToken(
		f.ctx,
		&types.MsgBurnServerToken{
			Creator:  owner,
			ServerId: 1,
			Amount:   "100",
		},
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
