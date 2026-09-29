package keeper

import (
	"fmt"
	"testing"
	"time"

	"cosmossdk.io/collections"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	querytypes "github.com/cosmos/cosmos-sdk/types/query"

	"mucoin/x/servertoken/types"
)

func TestQueryTokenReturnsDerivedSupplyState(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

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
			Admin:             serverTokenTestAddress(t, f, 130),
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

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			"server/1/gold": sdkmath.NewInt(9800),
		},
	}

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).
			WithBlockTime(time.Unix(1050, 0)),
	)

	queryServer := queryServer{
		k: f.keeper,
	}

	res, err := queryServer.Token(
		ctx,
		&types.QueryTokenRequest{
			ServerId: 1,
		},
	)
	if err != nil {
		t.Fatalf(
			"unexpected query error: %v",
			err,
		)
	}

	if res.Token.ServerId != 1 {
		t.Fatalf(
			"expected server id 1, got %d",
			res.Token.ServerId,
		)
	}

	if res.CurrentSupply != "9800" {
		t.Fatalf(
			"expected current supply 9800, got %q",
			res.CurrentSupply,
		)
	}

	// Period allowance is 400, but only 200 remain
	// before max supply is reached.
	if res.RemainingMint != "200" {
		t.Fatalf(
			"expected remaining mint 200, got %q",
			res.RemainingMint,
		)
	}

	if res.PeriodEnd != 1100 {
		t.Fatalf(
			"expected period end 1100, got %d",
			res.PeriodEnd,
		)
	}
}

func storeIndexedQueryToken(
	t *testing.T,
	f *createServerChecksFixture,
	token types.ServerToken,
) {
	t.Helper()

	if err := f.keeper.ServerToken.Set(
		f.ctx,
		token.ServerId,
		token,
	); err != nil {
		t.Fatalf("failed to store token: %v", err)
	}

	if err := f.keeper.TokenByDenom.Set(
		f.ctx,
		token.Denom,
		token.ServerId,
	); err != nil {
		t.Fatalf("failed to store denom index: %v", err)
	}

	if err := f.keeper.TokenByAdmin.Set(
		f.ctx,
		collections.Join(token.Admin, token.ServerId),
	); err != nil {
		t.Fatalf("failed to store admin index: %v", err)
	}
}

func queryTestToken(
	t *testing.T,
	f *createServerChecksFixture,
	serverID uint64,
	subdenom string,
	admin string,
) types.ServerToken {
	t.Helper()

	return types.ServerToken{
		ServerId:      serverID,
		Denom:         "server/" + fmt.Sprint(serverID) + "/" + subdenom,
		Name:          "Query Token",
		Symbol:        "QUERY",
		Subdenom:      subdenom,
		Decimals:      6,
		Admin:         admin,
		MaxSupply:     "1000",
		MintEnabled:   false,
		BurnEnabled:   true,
		SupplyModel:   types.SupplyModel_SUPPLY_MODEL_FIXED,
		InitialSupply: "1000",
	}
}

func TestQueryTokensPagination(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	admin := serverTokenTestAddress(t, f, 150)

	tokens := []types.ServerToken{
		queryTestToken(t, f, 1, "alpha", admin),
		queryTestToken(t, f, 2, "beta", admin),
		queryTestToken(t, f, 3, "gamma", admin),
	}

	bankKeeper := &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{},
	}
	f.keeper.bankKeeper = bankKeeper

	for _, token := range tokens {
		storeIndexedQueryToken(t, f, token)
		bankKeeper.supply[token.Denom] = sdkmath.NewInt(1000)
	}

	qs := queryServer{k: f.keeper}

	res, err := qs.Tokens(
		f.ctx,
		&types.QueryTokensRequest{
			Pagination: &querytypes.PageRequest{
				Limit: 2,
			},
		},
	)
	if err != nil {
		t.Fatalf("unexpected query error: %v", err)
	}

	if len(res.Tokens) != 2 {
		t.Fatalf(
			"expected 2 tokens, got %d",
			len(res.Tokens),
		)
	}

	if res.Pagination == nil {
		t.Fatal("expected pagination response")
	}

	if len(res.Pagination.NextKey) == 0 {
		t.Fatal("expected non-empty next key")
	}

	for _, result := range res.Tokens {
		if result.CurrentSupply != "1000" {
			t.Fatalf(
				"expected current supply 1000, got %q",
				result.CurrentSupply,
			)
		}
	}
}

func TestQueryTokenByDenom(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	admin := serverTokenTestAddress(t, f, 151)

	token := queryTestToken(
		t,
		f,
		9,
		"mucomando",
		admin,
	)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{
			token.Denom: sdkmath.NewInt(1000),
		},
	}

	storeIndexedQueryToken(t, f, token)

	qs := queryServer{k: f.keeper}

	res, err := qs.TokenByDenom(
		f.ctx,
		&types.QueryTokenByDenomRequest{
			Denom: "server/9/mucomando",
		},
	)
	if err != nil {
		t.Fatalf("unexpected query error: %v", err)
	}

	if res.Token.ServerId != 9 {
		t.Fatalf(
			"expected server id 9, got %d",
			res.Token.ServerId,
		)
	}

	if res.Token.Denom != "server/9/mucomando" {
		t.Fatalf(
			"unexpected denom %q",
			res.Token.Denom,
		)
	}

	if res.CurrentSupply != "1000" {
		t.Fatalf(
			"expected current supply 1000, got %q",
			res.CurrentSupply,
		)
	}
}

func TestQueryTokenByDenomNotFound(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	f.keeper.bankKeeper = &mockServerTokenBankKeeper{}

	qs := queryServer{k: f.keeper}

	_, err := qs.TokenByDenom(
		f.ctx,
		&types.QueryTokenByDenomRequest{
			Denom: "server/999/missing",
		},
	)
	if err == nil {
		t.Fatal("expected missing denom query to fail")
	}
}

func TestQueryTokenByDenomRejectsEmptyDenom(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	qs := queryServer{k: f.keeper}

	_, err := qs.TokenByDenom(
		f.ctx,
		&types.QueryTokenByDenomRequest{
			Denom: "   ",
		},
	)
	if err == nil {
		t.Fatal("expected empty denom query to fail")
	}
}

func TestQueryTokensByAdmin(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	admin1 := serverTokenTestAddress(t, f, 152)
	admin2 := serverTokenTestAddress(t, f, 153)

	tokens := []types.ServerToken{
		queryTestToken(t, f, 10, "one", admin1),
		queryTestToken(t, f, 11, "two", admin1),
		queryTestToken(t, f, 12, "three", admin2),
	}

	bankKeeper := &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{},
	}
	f.keeper.bankKeeper = bankKeeper

	for _, token := range tokens {
		storeIndexedQueryToken(t, f, token)
		bankKeeper.supply[token.Denom] = sdkmath.NewInt(1000)
	}

	qs := queryServer{k: f.keeper}

	res, err := qs.TokensByAdmin(
		f.ctx,
		&types.QueryTokensByAdminRequest{
			Admin: admin1,
		},
	)
	if err != nil {
		t.Fatalf("unexpected query error: %v", err)
	}

	if len(res.Tokens) != 2 {
		t.Fatalf(
			"expected 2 tokens for admin, got %d",
			len(res.Tokens),
		)
	}

	for _, result := range res.Tokens {
		if result.Token.Admin != admin1 {
			t.Fatalf(
				"unexpected admin %q",
				result.Token.Admin,
			)
		}
	}
}

func TestQueryTokensByAdminPagination(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	admin := serverTokenTestAddress(t, f, 154)

	tokens := []types.ServerToken{
		queryTestToken(t, f, 20, "alpha", admin),
		queryTestToken(t, f, 21, "beta", admin),
		queryTestToken(t, f, 22, "gamma", admin),
	}

	bankKeeper := &mockServerTokenBankKeeper{
		supply: map[string]sdkmath.Int{},
	}
	f.keeper.bankKeeper = bankKeeper

	for _, token := range tokens {
		storeIndexedQueryToken(t, f, token)
		bankKeeper.supply[token.Denom] = sdkmath.NewInt(1000)
	}

	qs := queryServer{k: f.keeper}

	res, err := qs.TokensByAdmin(
		f.ctx,
		&types.QueryTokensByAdminRequest{
			Admin: admin,
			Pagination: &querytypes.PageRequest{
				Limit: 2,
			},
		},
	)
	if err != nil {
		t.Fatalf("unexpected query error: %v", err)
	}

	if len(res.Tokens) != 2 {
		t.Fatalf(
			"expected 2 tokens, got %d",
			len(res.Tokens),
		)
	}

	if res.Pagination == nil {
		t.Fatal("expected pagination response")
	}

	if len(res.Pagination.NextKey) == 0 {
		t.Fatal("expected non-empty next key")
	}
}

func TestQueryTokensByAdminRejectsInvalidAddress(t *testing.T) {
	f := initCreateServerChecksFixture(t)

	qs := queryServer{k: f.keeper}

	_, err := qs.TokensByAdmin(
		f.ctx,
		&types.QueryTokensByAdminRequest{
			Admin: "invalid",
		},
	)
	if err == nil {
		t.Fatal("expected invalid admin query to fail")
	}
}
