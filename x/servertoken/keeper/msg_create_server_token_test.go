package keeper

import (
	"context"
	"errors"
	"testing"
	"time"

	"cosmossdk.io/collections"
	sdkmath "cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

type mockServerTokenBankKeeper struct {
	metadata []banktypes.Metadata

	supply    map[string]sdkmath.Int
	spendable map[string]sdkmath.Int

	mintCalls int
	burnCalls int

	lastMintModule string
	lastMintCoins  sdk.Coins

	lastBurnModule string
	lastBurnCoins  sdk.Coins

	sendModuleCalls int
	lastSendModule  string
	lastSendTo      sdk.AccAddress
	lastSendCoins   sdk.Coins

	sendAccountCalls     int
	lastSendFrom         sdk.AccAddress
	lastSendToModule     string
	lastSendAccountCoins sdk.Coins
	sendAccountErr       error
}

func (m *mockServerTokenBankKeeper) SpendableCoins(
	_ context.Context,
	_ sdk.AccAddress,
) sdk.Coins {
	if len(m.spendable) == 0 {
		return nil
	}

	coins := sdk.NewCoins()

	for denom, amount := range m.spendable {
		if amount.IsPositive() {
			coins = coins.Add(
				sdk.NewCoin(
					denom,
					amount,
				),
			)
		}
	}

	return coins
}

func (m *mockServerTokenBankKeeper) GetSupply(
	_ context.Context,
	denom string,
) sdk.Coin {
	amount := sdkmath.ZeroInt()

	if m.supply != nil {
		if value, ok := m.supply[denom]; ok {
			amount = value
		}
	}

	return sdk.NewCoin(
		denom,
		amount,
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
	moduleName string,
	coins sdk.Coins,
) error {
	m.mintCalls++
	m.lastMintModule = moduleName
	m.lastMintCoins = coins
	return nil
}

func (m *mockServerTokenBankKeeper) BurnCoins(
	_ context.Context,
	moduleName string,
	coins sdk.Coins,
) error {
	m.burnCalls++
	m.lastBurnModule = moduleName
	m.lastBurnCoins = coins
	return nil
}

func (m *mockServerTokenBankKeeper) SendCoinsFromModuleToAccount(
	_ context.Context,
	moduleName string,
	recipient sdk.AccAddress,
	coins sdk.Coins,
) error {
	m.sendModuleCalls++
	m.lastSendModule = moduleName
	m.lastSendTo = recipient
	m.lastSendCoins = coins
	return nil
}

func (m *mockServerTokenBankKeeper) SendCoinsFromAccountToModule(
	_ context.Context,
	sender sdk.AccAddress,
	moduleName string,
	coins sdk.Coins,
) error {
	m.sendAccountCalls++
	m.lastSendFrom = sender
	m.lastSendToModule = moduleName
	m.lastSendAccountCoins = coins

	if m.sendAccountErr != nil {
		return m.sendAccountErr
	}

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

	indexedServerID, err := f.keeper.TokenByDenom.Get(
		ctx,
		token.Denom,
	)
	if err != nil {
		t.Fatalf(
			"failed to load denom index: %v",
			err,
		)
	}

	if indexedServerID != token.ServerId {
		t.Fatalf(
			"expected denom index server id %d, got %d",
			token.ServerId,
			indexedServerID,
		)
	}

	adminIndexed, err := f.keeper.TokenByAdmin.Has(
		ctx,
		collections.Join(token.Admin, token.ServerId),
	)
	if err != nil {
		t.Fatalf(
			"failed to load admin index: %v",
			err,
		)
	}

	if !adminIndexed {
		t.Fatal("expected token admin index to exist")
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

	if bankKeeper.lastMintCoins[0].Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected minted denom %q",
			bankKeeper.lastMintCoins[0].Denom,
		)
	}

	if !bankKeeper.lastMintCoins[0].Amount.Equal(
		sdkmath.NewInt(1000000),
	) {
		t.Fatalf(
			"unexpected minted amount %s",
			bankKeeper.lastMintCoins[0].Amount.String(),
		)
	}

	if bankKeeper.sendModuleCalls != 1 {
		t.Fatalf(
			"expected 1 module-to-account send, got %d",
			bankKeeper.sendModuleCalls,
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

func TestCreateServerTokenZeroInitialSupply(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	owner := serverTokenTestAddress(
		t,
		f,
		12,
	)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockHeight(502),
	)

	msg := validCreateRequest()
	msg.Creator = owner
	msg.ServerId = 1
	msg.InitialSupply = "0"

	ms := NewMsgServerImpl(f.keeper)

	res, err := ms.CreateServerToken(
		ctx,
		msg,
	)
	if err != nil {
		t.Fatalf(
			"unexpected create error: %v",
			err,
		)
	}

	if res.Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected denom %q",
			res.Denom,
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

	if token.Denom != "server/1/gold" {
		t.Fatalf(
			"unexpected stored denom %q",
			token.Denom,
		)
	}

	if len(bankKeeper.metadata) != 1 {
		t.Fatalf(
			"expected 1 metadata call, got %d",
			len(bankKeeper.metadata),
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
			"expected 0 module-to-account sends, got %d",
			bankKeeper.sendModuleCalls,
		)
	}

	if bankKeeper.burnCalls != 0 {
		t.Fatalf(
			"expected 0 burn calls, got %d",
			bankKeeper.burnCalls,
		)
	}
}

func TestCreateServerTokenFixedSupplyModel(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	owner := serverTokenTestAddress(
		t,
		f,
		110,
	)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockHeight(600),
	)

	msg := validCreateRequest()
	msg.Creator = owner
	msg.ServerId = 1
	msg.SupplyModel =
		types.SupplyModel_SUPPLY_MODEL_FIXED
	msg.MaxSupply = "1000"
	msg.InitialSupply = "1000"
	msg.MintLimit = ""
	msg.MintPeriodSeconds = 0

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.CreateServerToken(
		ctx,
		msg,
	)
	if err != nil {
		t.Fatalf(
			"unexpected create error: %v",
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

	if token.SupplyModel !=
		types.SupplyModel_SUPPLY_MODEL_FIXED {
		t.Fatalf(
			"unexpected supply model %v",
			token.SupplyModel,
		)
	}

	if token.MintEnabled {
		t.Fatal(
			"fixed token must have mint disabled",
		)
	}

	if token.InitialSupply != "1000" {
		t.Fatalf(
			"unexpected initial supply %q",
			token.InitialSupply,
		)
	}

	if token.MaxSupply != "1000" {
		t.Fatalf(
			"unexpected max supply %q",
			token.MaxSupply,
		)
	}

	if token.MintLimit != "0" {
		t.Fatalf(
			"expected zero mint limit, got %q",
			token.MintLimit,
		)
	}

	if token.MintPeriodSeconds != 0 {
		t.Fatalf(
			"expected zero mint period, got %d",
			token.MintPeriodSeconds,
		)
	}

	if token.MintedInPeriod != "0" {
		t.Fatalf(
			"expected zero minted in period, got %q",
			token.MintedInPeriod,
		)
	}

	if token.MintPeriodStart != 0 {
		t.Fatalf(
			"expected zero period start, got %d",
			token.MintPeriodStart,
		)
	}
}

func TestCreateServerTokenControlledSupplyModel(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	owner := serverTokenTestAddress(
		t,
		f,
		111,
	)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	blockTime := time.Unix(
		1800000000,
		0,
	)

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockHeight(601).
			WithBlockTime(blockTime),
	)

	msg := validCreateRequest()
	msg.Creator = owner
	msg.ServerId = 1
	msg.SupplyModel =
		types.SupplyModel_SUPPLY_MODEL_CONTROLLED
	msg.MaxSupply = "100000000"
	msg.InitialSupply = "10000000"
	msg.MintLimit = "1000000"
	msg.MintPeriodSeconds = 2592000

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.CreateServerToken(
		ctx,
		msg,
	)
	if err != nil {
		t.Fatalf(
			"unexpected create error: %v",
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

	if token.SupplyModel !=
		types.SupplyModel_SUPPLY_MODEL_CONTROLLED {
		t.Fatalf(
			"unexpected supply model %v",
			token.SupplyModel,
		)
	}

	if !token.MintEnabled {
		t.Fatal(
			"controlled token must have mint enabled",
		)
	}

	if token.InitialSupply != "10000000" {
		t.Fatalf(
			"unexpected initial supply %q",
			token.InitialSupply,
		)
	}

	if token.MaxSupply != "100000000" {
		t.Fatalf(
			"unexpected max supply %q",
			token.MaxSupply,
		)
	}

	if token.MintLimit != "1000000" {
		t.Fatalf(
			"unexpected mint limit %q",
			token.MintLimit,
		)
	}

	if token.MintPeriodSeconds != 2592000 {
		t.Fatalf(
			"unexpected mint period %d",
			token.MintPeriodSeconds,
		)
	}

	if token.MintedInPeriod != "0" {
		t.Fatalf(
			"expected zero minted in period, got %q",
			token.MintedInPeriod,
		)
	}

	if token.MintPeriodStart != blockTime.Unix() {
		t.Fatalf(
			"expected period start %d, got %d",
			blockTime.Unix(),
			token.MintPeriodStart,
		)
	}
}

func TestCreateServerTokenChargesCreationFee(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	params := types.DefaultParams()
	params.TokenCreationFee = "1000000000"

	if err := f.keeper.Params.Set(
		f.ctx,
		params,
	); err != nil {
		t.Fatalf(
			"failed to set params: %v",
			err,
		)
	}

	owner := serverTokenTestAddress(t, f, 140)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	msg := validCreateRequest()
	msg.Creator = owner
	msg.ServerId = 1
	msg.InitialSupply = "0"

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.CreateServerToken(
		f.ctx,
		msg,
	)
	if err != nil {
		t.Fatalf(
			"unexpected create error: %v",
			err,
		)
	}

	if bankKeeper.sendAccountCalls != 1 {
		t.Fatalf(
			"expected 1 creation fee transfer, got %d",
			bankKeeper.sendAccountCalls,
		)
	}

	if bankKeeper.lastSendToModule != "fee_collector" {
		t.Fatalf(
			"expected destination fee_collector, got %q",
			bankKeeper.lastSendToModule,
		)
	}

	ownerBytes, err := f.addressCodec.StringToBytes(
		owner,
	)
	if err != nil {
		t.Fatalf(
			"failed to decode owner: %v",
			err,
		)
	}

	if string(bankKeeper.lastSendFrom) !=
		string(ownerBytes) {
		t.Fatal(
			"unexpected creation fee sender",
		)
	}

	if len(bankKeeper.lastSendAccountCoins) != 1 {
		t.Fatalf(
			"expected 1 creation fee coin, got %d",
			len(bankKeeper.lastSendAccountCoins),
		)
	}

	feeCoin := bankKeeper.lastSendAccountCoins[0]

	if feeCoin.Denom != types.BaseDenom {
		t.Fatalf(
			"expected creation fee denom %q, got %q",
			types.BaseDenom,
			feeCoin.Denom,
		)
	}

	if feeCoin.Amount.String() != "1000000000" {
		t.Fatalf(
			"expected creation fee 1000000000, got %s",
			feeCoin.Amount.String(),
		)
	}
}

func TestCreateServerTokenZeroCreationFee(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{}
	f.keeper.bankKeeper = bankKeeper

	params := types.DefaultParams()
	params.TokenCreationFee = "0"

	if err := f.keeper.Params.Set(
		f.ctx,
		params,
	); err != nil {
		t.Fatalf(
			"failed to set params: %v",
			err,
		)
	}

	owner := serverTokenTestAddress(t, f, 141)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	msg := validCreateRequest()
	msg.Creator = owner
	msg.ServerId = 1
	msg.InitialSupply = "0"

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.CreateServerToken(
		f.ctx,
		msg,
	)
	if err != nil {
		t.Fatalf(
			"unexpected create error: %v",
			err,
		)
	}

	if bankKeeper.sendAccountCalls != 0 {
		t.Fatalf(
			"expected no creation fee transfer, got %d",
			bankKeeper.sendAccountCalls,
		)
	}
}

func TestCreateServerTokenCreationFeeFailureLeavesNoState(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	bankKeeper := &mockServerTokenBankKeeper{
		sendAccountErr: errors.New(
			"insufficient funds",
		),
	}
	f.keeper.bankKeeper = bankKeeper

	params := types.DefaultParams()
	params.TokenCreationFee = "1000000000"

	if err := f.keeper.Params.Set(
		f.ctx,
		params,
	); err != nil {
		t.Fatalf(
			"failed to set params: %v",
			err,
		)
	}

	owner := serverTokenTestAddress(t, f, 142)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	msg := validCreateRequest()
	msg.Creator = owner
	msg.ServerId = 1
	msg.InitialSupply = "1000"

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.CreateServerToken(
		f.ctx,
		msg,
	)
	if err == nil {
		t.Fatal(
			"expected creation fee error",
		)
	}

	if bankKeeper.sendAccountCalls != 1 {
		t.Fatalf(
			"expected 1 fee transfer attempt, got %d",
			bankKeeper.sendAccountCalls,
		)
	}

	if bankKeeper.mintCalls != 0 {
		t.Fatalf(
			"expected no mint calls after fee failure, got %d",
			bankKeeper.mintCalls,
		)
	}

	if bankKeeper.sendModuleCalls != 0 {
		t.Fatalf(
			"expected no module-to-account sends after fee failure, got %d",
			bankKeeper.sendModuleCalls,
		)
	}

	if len(bankKeeper.metadata) != 0 {
		t.Fatalf(
			"expected no metadata after fee failure, got %d entries",
			len(bankKeeper.metadata),
		)
	}

	_, err = f.keeper.ServerToken.Get(
		f.ctx,
		1,
	)
	if err == nil {
		t.Fatal(
			"expected no stored server token after fee failure",
		)
	}
}
