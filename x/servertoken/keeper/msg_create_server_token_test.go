package keeper

import (
	"context"
	"testing"

	sdkmath "cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	servertypes "mucoin/x/server/types"
)

type mockServerTokenBankKeeper struct {
	metadata []banktypes.Metadata

	mintCalls int
	burnCalls int
}

func (m *mockServerTokenBankKeeper) SpendableCoins(
	context.Context,
	sdk.AccAddress,
) sdk.Coins {
	return nil
}

func (m *mockServerTokenBankKeeper) GetSupply(
	_ context.Context,
	denom string,
) sdk.Coin {
	return sdk.NewCoin(
		denom,
		sdkmath.ZeroInt(),
	)
}

func (m *mockServerTokenBankKeeper) SetDenomMetaData(
	_ context.Context,
	metadata banktypes.Metadata,
) {
	m.metadata = append(
		m.metadata,
		metadata,
	)
}

func (m *mockServerTokenBankKeeper) MintCoins(
	_ context.Context,
	_ string,
	_ sdk.Coins,
) error {
	m.mintCalls++
	return nil
}

func (m *mockServerTokenBankKeeper) BurnCoins(
	_ context.Context,
	_ string,
	_ sdk.Coins,
) error {
	m.burnCalls++
	return nil
}

func (m *mockServerTokenBankKeeper) SendCoinsFromModuleToAccount(
	_ context.Context,
	_ string,
	_ sdk.AccAddress,
	_ sdk.Coins,
) error {
	return nil
}

func (m *mockServerTokenBankKeeper) SendCoinsFromAccountToModule(
	_ context.Context,
	_ sdk.AccAddress,
	_ string,
	_ sdk.Coins,
) error {
	return nil
}

func TestCreateServerTokenSuccess(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{}

	f.keeper.bankKeeper = bankKeeper

	owner := serverTokenTestAddress(
		t,
		f,
		10,
	)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockHeight(500),
	)

	msg := validCreateRequest()
	msg.Creator = owner
	msg.ServerId = 1

	ms := NewMsgServerImpl(f.keeper)

	res, err := ms.CreateServerToken(
		ctx,
		msg,
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if res.Denom != "server/1/gold" {
		t.Fatalf(
			"expected denom %q, got %q",
			"server/1/gold",
			res.Denom,
		)
	}

	token, err := f.keeper.ServerToken.Get(
		ctx,
		1,
	)
	if err != nil {
		t.Fatalf(
			"failed to load stored token: %v",
			err,
		)
	}

	if token.ServerId != 1 {
		t.Fatalf(
			"expected server id 1, got %d",
			token.ServerId,
		)
	}

	if token.Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected denom %q",
			token.Denom,
		)
	}

	if token.Name != "MU Classic Gold" {
		t.Fatalf(
			"unexpected name %q",
			token.Name,
		)
	}

	if token.Symbol != "MCG" {
		t.Fatalf(
			"unexpected symbol %q",
			token.Symbol,
		)
	}

	if token.Subdenom != "gold" {
		t.Fatalf(
			"unexpected subdenom %q",
			token.Subdenom,
		)
	}

	if token.Decimals != 6 {
		t.Fatalf(
			"expected 6 decimals, got %d",
			token.Decimals,
		)
	}

	if token.Admin != owner {
		t.Fatalf(
			"expected admin %q, got %q",
			owner,
			token.Admin,
		)
	}

	if token.MaxSupply != "1000000000000" {
		t.Fatalf(
			"unexpected max supply %q",
			token.MaxSupply,
		)
	}

	if !token.MintEnabled {
		t.Fatal("expected mint to be enabled")
	}

	if !token.BurnEnabled {
		t.Fatal("expected burn to be enabled")
	}

	if token.CreatedHeight != 500 {
		t.Fatalf(
			"expected created height 500, got %d",
			token.CreatedHeight,
		)
	}

	if len(bankKeeper.metadata) != 1 {
		t.Fatalf(
			"expected 1 metadata call, got %d",
			len(bankKeeper.metadata),
		)
	}

	metadata := bankKeeper.metadata[0]

	if metadata.Base != "server/1/gold" {
		t.Fatalf(
			"unexpected metadata base %q",
			metadata.Base,
		)
	}

	if metadata.Display != "gold" {
		t.Fatalf(
			"unexpected metadata display %q",
			metadata.Display,
		)
	}

	if metadata.Name != "MU Classic Gold" {
		t.Fatalf(
			"unexpected metadata name %q",
			metadata.Name,
		)
	}

	if metadata.Symbol != "MCG" {
		t.Fatalf(
			"unexpected metadata symbol %q",
			metadata.Symbol,
		)
	}

	if len(metadata.DenomUnits) != 2 {
		t.Fatalf(
			"expected 2 denom units, got %d",
			len(metadata.DenomUnits),
		)
	}

	if metadata.DenomUnits[0].Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected base denom unit %q",
			metadata.DenomUnits[0].Denom,
		)
	}

	if metadata.DenomUnits[0].Exponent != 0 {
		t.Fatalf(
			"expected base exponent 0, got %d",
			metadata.DenomUnits[0].Exponent,
		)
	}

	if metadata.DenomUnits[1].Denom != "gold" {
		t.Fatalf(
			"unexpected display denom unit %q",
			metadata.DenomUnits[1].Denom,
		)
	}

	if metadata.DenomUnits[1].Exponent != 6 {
		t.Fatalf(
			"expected display exponent 6, got %d",
			metadata.DenomUnits[1].Exponent,
		)
	}

	if bankKeeper.mintCalls != 0 {
		t.Fatalf(
			"expected no mint calls, got %d",
			bankKeeper.mintCalls,
		)
	}

	if bankKeeper.burnCalls != 0 {
		t.Fatalf(
			"expected no burn calls, got %d",
			bankKeeper.burnCalls,
		)
	}
}

func TestCreateServerTokenDuplicateRejected(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	owner := serverTokenTestAddress(
		t,
		f,
		11,
	)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockHeight(501),
	)

	msg := validCreateRequest()
	msg.Creator = owner

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.CreateServerToken(
		ctx,
		msg,
	)
	if err != nil {
		t.Fatalf(
			"unexpected first create error: %v",
			err,
		)
	}

	_, err = ms.CreateServerToken(
		ctx,
		msg,
	)
	if err == nil {
		t.Fatal(
			"expected duplicate token creation to fail",
		)
	}

	if len(bankKeeper.metadata) != 1 {
		t.Fatalf(
			"expected metadata to be written once, got %d",
			len(bankKeeper.metadata),
		)
	}
}
