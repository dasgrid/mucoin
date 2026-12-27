package keeper

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	"github.com/cosmos/cosmos-sdk/types/query"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/nft/types"
	servertypes "mucoin/x/server/types"
	servertokentypes "mucoin/x/servertoken/types"
)

const testToken = "server/1/muy"

type mockServers map[uint64]servertypes.Server

func (m mockServers) GetServer(_ context.Context, id uint64) (servertypes.Server, error) {
	server, ok := m[id]
	if !ok {
		return servertypes.Server{}, collections.ErrNotFound
	}

	return server, nil
}

type mockTokens struct{}

func (mockTokens) GetServerToken(_ context.Context, id uint64) (servertokentypes.ServerToken, error) {
	if id != 1 {
		return servertokentypes.ServerToken{}, collections.ErrNotFound
	}

	return servertokentypes.ServerToken{ServerId: 1, Denom: testToken}, nil
}

// mockBank keeps real balances by address. Modules use their name.
type mockBank struct {
	balances map[string]sdk.Coins
	blocked  string
}

func (m *mockBank) BlockedAddr(addr sdk.AccAddress) bool { return string(addr) == m.blocked }

func (m *mockBank) move(from, to string, amt sdk.Coins) error {
	left, negative := m.balances[from].SafeSub(amt...)
	if negative {
		return errors.New("spendable balance is smaller")
	}
	m.balances[from] = left
	m.balances[to] = m.balances[to].Add(amt...)

	return nil
}

func (m *mockBank) SendCoins(_ context.Context, from, to sdk.AccAddress, amt sdk.Coins) error {
	return m.move(string(from), string(to), amt)
}

func (m *mockBank) SendCoinsFromAccountToModule(_ context.Context, from sdk.AccAddress, module string, amt sdk.Coins) error {
	return m.move(string(from), module, amt)
}

type fixture struct {
	t       *testing.T
	ctx     sdk.Context
	k       Keeper
	ms      types.MsgServer
	qs      types.QueryServer
	codec   address.Codec
	bank    *mockBank
	servers mockServers

	owner, issuer, alice, bob string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	f := &fixture{
		t:       t,
		ctx:     testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test")).Ctx,
		codec:   addresscodec.NewBech32Codec(sdk.GetConfig().GetBech32AccountAddrPrefix()),
		bank:    &mockBank{balances: map[string]sdk.Coins{}},
		servers: mockServers{},
	}
	f.owner, f.issuer, f.alice, f.bob = f.addr(1), f.addr(2), f.addr(3), f.addr(4)
	for _, id := range []uint64{1, 2} {
		f.servers[id] = servertypes.Server{Id: id, Owner: f.owner, Status: servertypes.ServerStatus_SERVER_STATUS_ACTIVE}
	}
	f.k = NewKeeper(runtime.NewKVStoreService(key), moduletestutil.MakeTestEncodingConfig().Codec, f.codec,
		f.bank, f.servers, mockTokens{}, authtypes.NewModuleAddress(types.GovModuleName))
	f.ms, f.qs = NewMsgServerImpl(f.k), NewQueryServerImpl(f.k)
	require.NoError(t, f.k.InitGenesis(f.ctx, *types.DefaultGenesis()))

	return f
}

func (f *fixture) addr(value byte) string {
	text, err := f.codec.BytesToString(bytes.Repeat([]byte{value}, 20))
	require.NoError(f.t, err)

	return text
}

func (f *fixture) raw(text string) string {
	address, err := f.codec.StringToBytes(text)
	require.NoError(f.t, err)

	return string(address)
}

func (f *fixture) collection(change func(*types.MsgCreateCollection)) uint64 {
	f.t.Helper()
	msg := &types.MsgCreateCollection{Creator: f.owner, ServerId: 1, Name: "Wings", RoyaltyBps: 500, Redeemable: true}
	if change != nil {
		change(msg)
	}
	response, err := f.ms.CreateCollection(f.ctx, msg)
	require.NoError(f.t, err)

	return response.Id
}

func (f *fixture) mintMsg(collection uint64, n int) *types.MsgMint {
	return &types.MsgMint{
		Creator: f.owner, CollectionId: collection, Recipient: f.alice, Name: "Wings of Storm +15",
		ImageUri: "https://mucoin.org/nft/1.webp", ImageHash: strings.Repeat("ab", 32),
		Attributes: []types.Attribute{{Key: "Nivel", Value: "15"}, {Key: "Opción", Value: "+16"}},
		ItemSerial: fmt.Sprintf("serial-%d", n), Reference: fmt.Sprintf("ref-%d", n),
	}
}

func (f *fixture) mint(collection uint64, n int) uint64 {
	f.t.Helper()
	response, err := f.ms.Mint(f.ctx, f.mintMsg(collection, n))
	require.NoError(f.t, err)

	return response.Id
}

func (f *fixture) nft(id uint64) types.Nft {
	f.t.Helper()
	nft, err := f.k.Nft.Get(f.ctx, id)
	require.NoError(f.t, err)

	return nft
}

// check verifies that the state can be exported, is valid and that rebuilding
// it from genesis gives the same result for every index.
func (f *fixture) check() {
	f.t.Helper()
	exported, err := f.k.ExportGenesis(f.ctx)
	require.NoError(f.t, err)
	require.NoError(f.t, exported.Validate())

	g := newFixture(f.t)
	require.NoError(f.t, g.k.InitGenesis(g.ctx, *exported))
	again, err := g.k.ExportGenesis(g.ctx)
	require.NoError(f.t, err)
	require.Equal(f.t, exported, again)

	dump := func(x *fixture) []string {
		var out []string
		add := func(name string) func(collections.Pair[uint64, uint64]) (bool, error) {
			return func(key collections.Pair[uint64, uint64]) (bool, error) {
				out = append(out, fmt.Sprint(name, key.K1(), key.K2()))
				return false, nil
			}
		}
		text := func(name string) func(collections.Pair[uint64, string], uint64) (bool, error) {
			return func(key collections.Pair[uint64, string], id uint64) (bool, error) {
				out = append(out, fmt.Sprint(name, key.K1(), key.K2(), id))
				return false, nil
			}
		}
		require.NoError(f.t, x.k.CollectionByServer.Walk(x.ctx, nil, add("collection")))
		require.NoError(f.t, x.k.NftByCollection.Walk(x.ctx, nil, add("nft")))
		require.NoError(f.t, x.k.Redeeming.Walk(x.ctx, nil, add("redeeming")))
		require.NoError(f.t, x.k.ListingByServer.Walk(x.ctx, nil, add("listing")))
		require.NoError(f.t, x.k.NftReference.Walk(x.ctx, nil, text("reference")))
		require.NoError(f.t, x.k.NftItemSerial.Walk(x.ctx, nil, text("serial")))
		require.NoError(f.t, x.k.NftByOwner.Walk(x.ctx, nil, func(key collections.Pair[string, uint64]) (bool, error) {
			out = append(out, fmt.Sprint("owner", key.K1(), key.K2()))
			return false, nil
		}))

		return out
	}
	require.Equal(f.t, dump(f), dump(g))
}

func TestCollectionPermissionsAndLimits(t *testing.T) {
	f := newFixture(t)
	base := types.MsgCreateCollection{Creator: f.owner, ServerId: 1, Name: "Trophies"}
	for _, tc := range []struct {
		name   string
		change func(*types.MsgCreateCollection)
		want   error
	}{
		{"stranger", func(m *types.MsgCreateCollection) { m.Creator = f.alice }, types.ErrUnauthorized},
		{"unknown server", func(m *types.MsgCreateCollection) { m.ServerId = 9 }, types.ErrServerNotFound},
		{"royalty", func(m *types.MsgCreateCollection) { m.RoyaltyBps = 1001 }, types.ErrInvalidRequest},
		{"no name", func(m *types.MsgCreateCollection) { m.Name = " " }, types.ErrInvalidRequest},
		{"control characters", func(m *types.MsgCreateCollection) { m.Description = "a\nb" }, types.ErrInvalidRequest},
	} {
		msg := base
		tc.change(&msg)
		_, err := f.ms.CreateCollection(f.ctx, &msg)
		require.ErrorIs(t, err, tc.want, tc.name)
	}

	// The issuer mints but does not manage collections.
	_, err := f.ms.SetIssuer(f.ctx, &types.MsgSetIssuer{Creator: f.alice, ServerId: 1, Wallet: f.alice})
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = f.ms.SetIssuer(f.ctx, &types.MsgSetIssuer{Creator: f.owner, ServerId: 1, Wallet: f.issuer})
	require.NoError(t, err)
	msg := base
	msg.Creator = f.issuer
	_, err = f.ms.CreateCollection(f.ctx, &msg)
	require.ErrorIs(t, err, types.ErrUnauthorized)

	id := f.collection(func(m *types.MsgCreateCollection) { m.MaxSupply = 2 })
	first := f.mintMsg(id, 1)
	first.Creator = f.issuer
	_, err = f.ms.Mint(f.ctx, first)
	require.NoError(t, err)

	_, err = f.ms.SetCollectionPaused(f.ctx, &types.MsgSetCollectionPaused{Creator: f.issuer, CollectionId: id, Paused: true})
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = f.ms.SetCollectionPaused(f.ctx, &types.MsgSetCollectionPaused{Creator: f.owner, CollectionId: id, Paused: true})
	require.NoError(t, err)
	_, err = f.ms.Mint(f.ctx, f.mintMsg(id, 2))
	require.ErrorIs(t, err, types.ErrCollectionPaused)
	_, err = f.ms.SetCollectionPaused(f.ctx, &types.MsgSetCollectionPaused{Creator: f.owner, CollectionId: id})
	require.NoError(t, err)

	require.Equal(t, uint64(2), f.nft(f.mint(id, 2)).Edition)
	_, err = f.ms.Mint(f.ctx, f.mintMsg(id, 3))
	require.ErrorIs(t, err, types.ErrMaxSupply)

	// Another server cannot be managed with this issuer and revoking it works.
	other := f.collection(func(m *types.MsgCreateCollection) { m.ServerId = 2 })
	foreign := f.mintMsg(other, 1)
	foreign.Creator = f.issuer
	_, err = f.ms.Mint(f.ctx, foreign)
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = f.ms.SetIssuer(f.ctx, &types.MsgSetIssuer{Creator: f.owner, ServerId: 1})
	require.NoError(t, err)
	_, err = f.ms.Mint(f.ctx, first)
	require.ErrorIs(t, err, types.ErrUnauthorized)
	f.check()
}

func TestMintRejectsDuplicatesAndBadData(t *testing.T) {
	f := newFixture(t)
	id := f.collection(nil)
	trophies := f.collection(func(m *types.MsgCreateCollection) { m.Redeemable = false })
	f.mint(id, 1)

	for _, tc := range []struct {
		name   string
		change func(*types.MsgMint)
		want   error
	}{
		{"same reference", func(m *types.MsgMint) { m.Reference = "ref-1" }, types.ErrDuplicateReference},
		{"same reference with spaces", func(m *types.MsgMint) { m.Reference = " ref-1 " }, types.ErrDuplicateReference},
		{"same item", func(m *types.MsgMint) { m.ItemSerial = "serial-1" }, types.ErrDuplicateItemSerial},
		{"item without serial", func(m *types.MsgMint) { m.ItemSerial = "" }, types.ErrInvalidRequest},
		{"trophy with serial", func(m *types.MsgMint) { m.CollectionId = trophies }, types.ErrInvalidRequest},
		{"http image", func(m *types.MsgMint) { m.ImageUri = "http://x" }, types.ErrInvalidRequest},
		{"bad hash", func(m *types.MsgMint) { m.ImageHash = "abcd" }, types.ErrInvalidRequest},
		{"repeated attribute", func(m *types.MsgMint) { m.Attributes = append(m.Attributes, m.Attributes[0]) }, types.ErrInvalidRequest},
		{"too many attributes", func(m *types.MsgMint) { m.Attributes = make([]types.Attribute, 33) }, types.ErrInvalidRequest},
		{"unknown collection", func(m *types.MsgMint) { m.CollectionId = 9 }, types.ErrCollectionNotFound},
		{"bad recipient", func(m *types.MsgMint) { m.Recipient = "x" }, types.ErrInvalidRecipient},
		{"stranger", func(m *types.MsgMint) { m.Creator = f.alice }, types.ErrUnauthorized},
	} {
		msg := f.mintMsg(id, 2)
		tc.change(msg)
		_, err := f.ms.Mint(f.ctx, msg)
		require.ErrorIs(t, err, tc.want, tc.name)
	}

	// References and serials belong to each server.
	other := f.collection(func(m *types.MsgCreateCollection) { m.ServerId = 2 })
	f.mint(other, 1)

	server := f.servers[1]
	server.Status = servertypes.ServerStatus_SERVER_STATUS_SUSPENDED
	f.servers[1] = server
	_, err := f.ms.Mint(f.ctx, f.mintMsg(id, 3))
	require.ErrorIs(t, err, types.ErrServerNotActive)
	// Players keep using what they own.
	_, err = f.ms.Transfer(f.ctx, &types.MsgTransfer{Creator: f.alice, NftId: 1, Recipient: f.bob})
	require.NoError(t, err)
	f.check()
}

func TestTransfer(t *testing.T) {
	f := newFixture(t)
	nft := f.mint(f.collection(nil), 1)

	_, err := f.ms.Transfer(f.ctx, &types.MsgTransfer{Creator: f.bob, NftId: nft, Recipient: f.bob})
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = f.ms.Transfer(f.ctx, &types.MsgTransfer{Creator: f.owner, NftId: nft, Recipient: f.bob})
	require.ErrorIs(t, err, types.ErrUnauthorized, "the server cannot take back an nft")
	_, err = f.ms.Transfer(f.ctx, &types.MsgTransfer{Creator: f.alice, NftId: nft, Recipient: f.alice})
	require.ErrorIs(t, err, types.ErrInvalidRecipient)
	f.bank.blocked = f.raw(f.bob)
	_, err = f.ms.Transfer(f.ctx, &types.MsgTransfer{Creator: f.alice, NftId: nft, Recipient: f.bob})
	require.ErrorIs(t, err, types.ErrInvalidRecipient)
	f.bank.blocked = ""
	_, err = f.ms.Transfer(f.ctx, &types.MsgTransfer{Creator: f.alice, NftId: nft, Recipient: f.bob})
	require.NoError(t, err)
	_, err = f.ms.Transfer(f.ctx, &types.MsgTransfer{Creator: f.alice, NftId: nft, Recipient: f.owner})
	require.ErrorIs(t, err, types.ErrUnauthorized)

	mine, err := f.qs.NftsByOwner(f.ctx, &types.QueryNftsByOwnerRequest{Owner: f.bob})
	require.NoError(t, err)
	require.Len(t, mine.Nfts, 1)
	mine, err = f.qs.NftsByOwner(f.ctx, &types.QueryNftsByOwnerRequest{Owner: f.alice})
	require.NoError(t, err)
	require.Empty(t, mine.Nfts)
	f.check()
}

func TestMarket(t *testing.T) {
	f := newFixture(t)
	nft := f.mint(f.collection(nil), 1)
	list := func(price, denom string) error {
		_, err := f.ms.List(f.ctx, &types.MsgList{Creator: f.alice, NftId: nft, Price: price, Denom: denom})
		return err
	}
	buy := func(who, price, denom string) (*types.MsgBuyResponse, error) {
		return f.ms.Buy(f.ctx, &types.MsgBuy{Creator: who, NftId: nft, Price: price, Denom: denom})
	}
	balance := func(who, denom string) string { return f.bank.balances[who].AmountOf(denom).String() }

	for _, bad := range [][2]string{{"0", "umuc"}, {"-1", "umuc"}, {"1.5", "umuc"}, {strings.Repeat("9", 60), "umuc"}, {"10", "server/2/nept"}, {"10", ""}} {
		require.ErrorIs(t, list(bad[0], bad[1]), types.ErrInvalidPrice)
	}
	_, err := f.ms.List(f.ctx, &types.MsgList{Creator: f.bob, NftId: nft, Price: "1", Denom: "umuc"})
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = buy(f.bob, "1", "umuc")
	require.ErrorIs(t, err, types.ErrInvalidStatus)

	require.NoError(t, list("10000019", "umuc"))
	f.check()
	require.ErrorIs(t, list("5", "umuc"), types.ErrInvalidStatus)
	_, err = f.ms.Transfer(f.ctx, &types.MsgTransfer{Creator: f.alice, NftId: nft, Recipient: f.bob})
	require.ErrorIs(t, err, types.ErrInvalidStatus)
	_, err = f.ms.RequestRedeem(f.ctx, &types.MsgRequestRedeem{Creator: f.alice, NftId: nft, Character: "Elf"})
	require.ErrorIs(t, err, types.ErrInvalidStatus)

	_, err = buy(f.alice, "10000019", "umuc")
	require.ErrorIs(t, err, types.ErrInvalidRecipient)
	_, err = buy(f.bob, "10000018", "umuc")
	require.ErrorIs(t, err, types.ErrPriceMismatch)
	_, err = buy(f.bob, "10000019", testToken)
	require.ErrorIs(t, err, types.ErrPriceMismatch)
	_, err = buy(f.bob, "10000019", "umuc")
	require.ErrorIs(t, err, types.ErrInsufficientFunds)

	// 1% for the network, 5% for the server and the rest for the seller.
	f.bank.balances[f.raw(f.bob)] = sdk.NewCoins(sdk.NewInt64Coin("umuc", 10000019))
	response, err := buy(f.bob, "10000019", "umuc")
	require.NoError(t, err)
	require.Equal(t, &types.MsgBuyResponse{NetworkFee: "100000", Royalty: "500000", SellerAmount: "9400019"}, response)
	require.Equal(t, "0", balance(f.raw(f.bob), "umuc"))
	require.Equal(t, "100000", balance("mucoin", "umuc"))
	require.Equal(t, "500000", balance(f.raw(f.owner), "umuc"))
	require.Equal(t, "9400019", balance(f.raw(f.alice), "umuc"))
	require.Equal(t, f.bob, f.nft(nft).Owner)
	require.Equal(t, types.NFT_STATUS_OWNED, f.nft(nft).Status)
	_, err = buy(f.alice, "10000019", "umuc")
	require.ErrorIs(t, err, types.ErrInvalidStatus)

	// Token sales pay the royalty but no network fee.
	_, err = f.ms.List(f.ctx, &types.MsgList{Creator: f.bob, NftId: nft, Price: "1000", Denom: testToken})
	require.NoError(t, err)
	f.bank.balances[f.raw(f.alice)] = sdk.NewCoins(sdk.NewInt64Coin(testToken, 1000))
	response, err = buy(f.alice, "1000", testToken)
	require.NoError(t, err)
	require.Equal(t, &types.MsgBuyResponse{NetworkFee: "0", Royalty: "50", SellerAmount: "950"}, response)

	// A canceled sale cannot be bought.
	require.NoError(t, list("7", "umuc"))
	listings, err := f.qs.ListingsByServer(f.ctx, &types.QueryListingsByServerRequest{ServerId: 1})
	require.NoError(t, err)
	require.Len(t, listings.Listings, 1)
	require.Equal(t, nft, listings.Listings[0].Nft.Id)
	_, err = f.ms.CancelListing(f.ctx, &types.MsgCancelListing{Creator: f.bob, NftId: nft})
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = f.ms.CancelListing(f.ctx, &types.MsgCancelListing{Creator: f.alice, NftId: nft})
	require.NoError(t, err)
	_, err = buy(f.bob, "7", "umuc")
	require.ErrorIs(t, err, types.ErrInvalidStatus)
	all, err := f.qs.Listings(f.ctx, &types.QueryListingsRequest{})
	require.NoError(t, err)
	require.Empty(t, all.Listings)
	f.check()
}

func TestRedeem(t *testing.T) {
	f := newFixture(t)
	collection := f.collection(nil)
	nft := f.mint(collection, 1)
	request := func() error {
		_, err := f.ms.RequestRedeem(f.ctx, &types.MsgRequestRedeem{Creator: f.alice, NftId: nft, Character: "ElfTest"})
		return err
	}
	accept := func(who string) error {
		_, err := f.ms.AcceptRedeem(f.ctx, &types.MsgAcceptRedeem{Creator: who, NftId: nft})
		return err
	}
	cancel := func() error {
		_, err := f.ms.CancelRedeem(f.ctx, &types.MsgCancelRedeem{Creator: f.alice, NftId: nft})
		return err
	}

	// The server cannot take an nft without a request from its owner.
	require.ErrorIs(t, accept(f.owner), types.ErrInvalidStatus)
	require.ErrorIs(t, cancel(), types.ErrInvalidStatus)
	require.NoError(t, request())
	f.check()
	require.ErrorIs(t, request(), types.ErrInvalidStatus)
	require.ErrorIs(t, accept(f.alice), types.ErrUnauthorized)
	_, err := f.ms.Transfer(f.ctx, &types.MsgTransfer{Creator: f.alice, NftId: nft, Recipient: f.bob})
	require.ErrorIs(t, err, types.ErrInvalidStatus)
	_, err = f.ms.List(f.ctx, &types.MsgList{Creator: f.alice, NftId: nft, Price: "1", Denom: "umuc"})
	require.ErrorIs(t, err, types.ErrInvalidStatus)

	require.NoError(t, cancel())
	require.ErrorIs(t, accept(f.owner), types.ErrInvalidStatus)
	require.NoError(t, request())
	_, err = f.ms.RejectRedeem(f.ctx, &types.MsgRejectRedeem{Creator: f.owner, NftId: nft, Reason: "Baúl lleno"})
	require.NoError(t, err)
	require.Empty(t, f.nft(nft).RedeemCharacter)

	// A suspended server can still return items.
	server := f.servers[1]
	server.Status = servertypes.ServerStatus_SERVER_STATUS_SUSPENDED
	f.servers[1] = server
	require.NoError(t, request())
	pending, err := f.qs.PendingRedeems(f.ctx, &types.QueryPendingRedeemsRequest{ServerId: 1})
	require.NoError(t, err)
	require.Len(t, pending.Nfts, 1)
	require.Equal(t, "ElfTest", pending.Nfts[0].RedeemCharacter)
	require.NoError(t, accept(f.owner))

	// Accepting is final: nobody can use, cancel or accept it again.
	require.ErrorIs(t, accept(f.owner), types.ErrInvalidStatus)
	require.ErrorIs(t, cancel(), types.ErrUnauthorized)
	require.ErrorIs(t, request(), types.ErrUnauthorized)
	mine, err := f.qs.NftsByOwner(f.ctx, &types.QueryNftsByOwnerRequest{Owner: f.alice})
	require.NoError(t, err)
	require.Empty(t, mine.Nfts)

	// The item can come back as a new nft, with a new reference.
	server.Status = servertypes.ServerStatus_SERVER_STATUS_ACTIVE
	f.servers[1] = server
	again := f.mintMsg(collection, 1)
	_, err = f.ms.Mint(f.ctx, again)
	require.ErrorIs(t, err, types.ErrDuplicateReference)
	again.Reference = "ref-1-b"
	_, err = f.ms.Mint(f.ctx, again)
	require.NoError(t, err)
	f.check()

	// Trophies have no game item behind them.
	trophies := f.collection(func(m *types.MsgCreateCollection) { m.Redeemable = false })
	msg := f.mintMsg(trophies, 5)
	msg.ItemSerial = ""
	trophy, err := f.ms.Mint(f.ctx, msg)
	require.NoError(t, err)
	_, err = f.ms.RequestRedeem(f.ctx, &types.MsgRequestRedeem{Creator: f.alice, NftId: trophy.Id, Character: "Elf"})
	require.ErrorIs(t, err, types.ErrNotRedeemable)
}

func TestParamsQueriesAndGenesisValidation(t *testing.T) {
	f := newFixture(t)
	authority, err := f.codec.BytesToString(authtypes.NewModuleAddress(types.GovModuleName))
	require.NoError(t, err)
	_, err = f.ms.UpdateParams(f.ctx, &types.MsgUpdateParams{Authority: f.owner, Params: types.DefaultParams()})
	require.ErrorIs(t, err, types.ErrUnauthorized)
	_, err = f.ms.UpdateParams(f.ctx, &types.MsgUpdateParams{Authority: authority, Params: types.Params{MarketFeeBps: 4001, MaxRoyaltyBps: 1000}})
	require.ErrorIs(t, err, types.ErrInvalidRequest)
	_, err = f.ms.UpdateParams(f.ctx, &types.MsgUpdateParams{Authority: authority, Params: types.Params{MarketFeeBps: 200, MaxRoyaltyBps: 1000}})
	require.NoError(t, err)

	collection := f.collection(nil)
	for n := 1; n <= 5; n++ {
		f.mint(collection, n)
	}
	first, err := f.qs.NftsByCollection(f.ctx, &types.QueryNftsByCollectionRequest{CollectionId: collection, Pagination: &query.PageRequest{Limit: 2}})
	require.NoError(t, err)
	require.Len(t, first.Nfts, 2)
	rest, err := f.qs.NftsByCollection(f.ctx, &types.QueryNftsByCollectionRequest{CollectionId: collection, Pagination: &query.PageRequest{Key: first.Pagination.NextKey}})
	require.NoError(t, err)
	require.Len(t, rest.Nfts, 3)
	found, err := f.qs.NftByReference(f.ctx, &types.QueryNftByReferenceRequest{ServerId: 1, Reference: "ref-4"})
	require.NoError(t, err)
	require.Equal(t, uint64(4), found.Nft.Id)
	_, err = f.qs.Nft(f.ctx, &types.QueryNftRequest{Id: 99})
	require.Equal(t, codes.NotFound, status.Code(err))
	_, err = f.qs.NftsByOwner(f.ctx, &types.QueryNftsByOwnerRequest{Owner: "x"})
	require.Equal(t, codes.InvalidArgument, status.Code(err))

	for name, change := range map[string]func(*types.GenesisState){
		"serial":    func(g *types.GenesisState) { g.Nfts[1].ItemSerial = g.Nfts[0].ItemSerial },
		"reference": func(g *types.GenesisState) { g.Nfts[1].Reference = g.Nfts[0].Reference },
		"status":    func(g *types.GenesisState) { g.Nfts[1].Status = types.NFT_STATUS_LISTED },
		"counter":   func(g *types.GenesisState) { g.Collections[0].Minted = 9 },
		"last id":   func(g *types.GenesisState) { g.NftCount = 4 },
	} {
		genesis, err := f.k.ExportGenesis(f.ctx)
		require.NoError(t, err)
		change(genesis)
		require.Error(t, genesis.Validate(), name)
	}
}
