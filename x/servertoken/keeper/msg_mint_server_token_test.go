package keeper

import (
	"errors"
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

func TestMintServerTokenSuccess(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 70)
	recipient := serverTokenTestAddress(t, f, 71)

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

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.MintServerToken(
		f.ctx,
		&types.MsgMintServerToken{
			Creator:   owner,
			ServerId:  1,
			Amount:    "100",
			Recipient: recipient,
		},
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
			"expected 1 send call, got %d",
			bankKeeper.sendModuleCalls,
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
		t.Fatal("unexpected mint recipient")
	}

	if len(bankKeeper.lastSendCoins) != 1 {
		t.Fatalf(
			"expected 1 sent coin, got %d",
			len(bankKeeper.lastSendCoins),
		)
	}

	if bankKeeper.lastSendCoins[0].Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected sent denom %q",
			bankKeeper.lastSendCoins[0].Denom,
		)
	}
}

func TestMintServerTokenMaxSupplyRejected(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 72)
	recipient := serverTokenTestAddress(t, f, 73)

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

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.MintServerToken(
		f.ctx,
		&types.MsgMintServerToken{
			Creator:   owner,
			ServerId:  1,
			Amount:    "100",
			Recipient: recipient,
		},
	)

	if err == nil {
		t.Fatal(
			"expected max supply rejection",
		)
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

func TestMintServerTokenNativeDenomRejected(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 74)
	recipient := serverTokenTestAddress(t, f, 75)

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

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	ms := NewMsgServerImpl(f.keeper)

	_, err = ms.MintServerToken(
		f.ctx,
		&types.MsgMintServerToken{
			Creator:   owner,
			ServerId:  1,
			Amount:    "100",
			Recipient: recipient,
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

	if bankKeeper.mintCalls != 0 {
		t.Fatalf(
			"expected 0 mint calls, got %d",
			bankKeeper.mintCalls,
		)
	}
}

func TestMintServerTokenControlledUpdatesTracking(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(
		t,
		f,
		120,
	)

	recipient := serverTokenTestAddress(
		t,
		f,
		121,
	)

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
			ServerId:          1,
			Denom:             "server/1/gold",
			Name:              "Gold",
			Symbol:            "GLD",
			Subdenom:          "gold",
			Decimals:          6,
			Admin:             owner,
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

	bankKeeper := &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(1000),
		},
	}
	f.keeper.bankKeeper = bankKeeper

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockTime(
				time.Unix(1050, 0),
			),
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err = ms.MintServerToken(
		ctx,
		&types.MsgMintServerToken{
			Creator:   owner,
			ServerId:  1,
			Amount:    "300",
			Recipient: recipient,
		},
	)
	if err != nil {
		t.Fatalf(
			"unexpected mint error: %v",
			err,
		)
	}

	token, err := f.keeper.ServerToken.Get(
		ctx,
		1,
	)
	if err != nil {
		t.Fatalf(
			"failed to load token: %v",
			err,
		)
	}

	if token.MintedInPeriod != "900" {
		t.Fatalf(
			"expected minted in period 900, got %q",
			token.MintedInPeriod,
		)
	}

	if token.MintPeriodStart != 1000 {
		t.Fatalf(
			"expected period start 1000, got %d",
			token.MintPeriodStart,
		)
	}
}

func TestMintServerTokenControlledLimitExceeded(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 122)
	recipient := serverTokenTestAddress(t, f, 123)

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
			ServerId:          1,
			Denom:             "server/1/gold",
			Name:              "Gold",
			Symbol:            "GLD",
			Subdenom:          "gold",
			Decimals:          6,
			Admin:             owner,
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

	bankKeeper := &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(1000),
		},
	}
	f.keeper.bankKeeper = bankKeeper

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockTime(time.Unix(1050, 0)),
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err = ms.MintServerToken(
		ctx,
		&types.MsgMintServerToken{
			Creator:   owner,
			ServerId:  1,
			Amount:    "500",
			Recipient: recipient,
		},
	)

	if !errors.Is(
		err,
		types.ErrMintLimitExceeded,
	) {
		t.Fatalf(
			"expected ErrMintLimitExceeded, got %v",
			err,
		)
	}

	token, err := f.keeper.ServerToken.Get(
		ctx,
		1,
	)
	if err != nil {
		t.Fatalf(
			"failed to load token: %v",
			err,
		)
	}

	if token.MintedInPeriod != "600" {
		t.Fatalf(
			"minted in period changed after rejected mint: %q",
			token.MintedInPeriod,
		)
	}

	if token.MintPeriodStart != 1000 {
		t.Fatalf(
			"period start changed after rejected mint: %d",
			token.MintPeriodStart,
		)
	}

	if bankKeeper.mintCalls != 0 {
		t.Fatalf(
			"expected no bank mint calls, got %d",
			bankKeeper.mintCalls,
		)
	}
}

func TestMintServerTokenControlledResetsExpiredPeriod(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(t, f, 124)
	recipient := serverTokenTestAddress(t, f, 125)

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
			ServerId:          1,
			Denom:             "server/1/gold",
			Name:              "Gold",
			Symbol:            "GLD",
			Subdenom:          "gold",
			Decimals:          6,
			Admin:             owner,
			MaxSupply:         "10000",
			MintEnabled:       true,
			BurnEnabled:       true,
			SupplyModel:       types.SupplyModel_SUPPLY_MODEL_CONTROLLED,
			InitialSupply:     "1000",
			MintLimit:         "1000",
			MintPeriodSeconds: 100,
			MintedInPeriod:    "900",
			MintPeriodStart:   1000,
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store token: %v",
			err,
		)
	}

	bankKeeper := &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(1000),
		},
	}
	f.keeper.bankKeeper = bankKeeper

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockTime(time.Unix(1260, 0)),
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err = ms.MintServerToken(
		ctx,
		&types.MsgMintServerToken{
			Creator:   owner,
			ServerId:  1,
			Amount:    "250",
			Recipient: recipient,
		},
	)
	if err != nil {
		t.Fatalf(
			"unexpected mint error: %v",
			err,
		)
	}

	token, err := f.keeper.ServerToken.Get(
		ctx,
		1,
	)
	if err != nil {
		t.Fatalf(
			"failed to load token: %v",
			err,
		)
	}

	if token.MintedInPeriod != "250" {
		t.Fatalf(
			"expected minted in period 250, got %q",
			token.MintedInPeriod,
		)
	}

	if token.MintPeriodStart != 1200 {
		t.Fatalf(
			"expected period start 1200, got %d",
			token.MintPeriodStart,
		)
	}
}
