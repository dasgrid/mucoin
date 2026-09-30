package keeper

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	sdkmath "cosmossdk.io/math"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	"github.com/cosmos/cosmos-sdk/types/query"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"

	servertypes "mucoin/x/server/types"
	servertokentypes "mucoin/x/servertoken/types"
	"mucoin/x/swap/types"
)

type mockSwapServerKeeper struct {
	servers map[uint64]servertypes.Server
	err     error
}

func (m *mockSwapServerKeeper) GetServer(
	_ context.Context,
	id uint64,
) (servertypes.Server, error) {
	if m.err != nil {
		return servertypes.Server{}, m.err
	}

	server, ok := m.servers[id]
	if !ok {
		return servertypes.Server{}, collections.ErrNotFound
	}

	return server, nil
}

type mockSwapServerTokenKeeper struct {
	tokens map[uint64]servertokentypes.ServerToken
	err    error
}

func (m *mockSwapServerTokenKeeper) GetServerToken(
	_ context.Context,
	serverID uint64,
) (servertokentypes.ServerToken, error) {
	if m.err != nil {
		return servertokentypes.ServerToken{}, m.err
	}

	token, ok := m.tokens[serverID]
	if !ok {
		return servertokentypes.ServerToken{}, collections.ErrNotFound
	}

	return token, nil
}

type mockSwapBankKeeper struct {
	spendable      sdk.Coins
	moduleBalances sdk.Coins

	sendErr error

	sentSender sdk.AccAddress
	sentModule string
	sentCoins  sdk.Coins

	sendCalls int

	moduleSendErr error

	moduleSentModule    string
	moduleSentRecipient sdk.AccAddress
	moduleSentCoins     sdk.Coins

	moduleSendCalls int
}

func (m *mockSwapBankKeeper) SpendableCoins(
	_ context.Context,
	_ sdk.AccAddress,
) sdk.Coins {
	return m.spendable
}

func (m *mockSwapBankKeeper) GetBalance(
	_ context.Context,
	_ sdk.AccAddress,
	denom string,
) sdk.Coin {
	return sdk.NewCoin(
		denom,
		m.moduleBalances.AmountOf(denom),
	)
}

func (m *mockSwapBankKeeper) SendCoinsFromAccountToModule(
	_ context.Context,
	senderAddr sdk.AccAddress,
	recipientModule string,
	amt sdk.Coins,
) error {
	m.sendCalls++
	m.sentSender = senderAddr
	m.sentModule = recipientModule
	m.sentCoins = amt

	return m.sendErr
}

func (m *mockSwapBankKeeper) SendCoinsFromModuleToAccount(
	_ context.Context,
	senderModule string,
	recipientAddr sdk.AccAddress,
	amt sdk.Coins,
) error {
	m.moduleSendCalls++
	m.moduleSentModule = senderModule
	m.moduleSentRecipient = recipientAddr
	m.moduleSentCoins = amt

	return m.moduleSendErr
}

type createPoolFixture struct {
	ctx context.Context

	keeper Keeper

	addressCodec address.Codec

	serverKeeper      *mockSwapServerKeeper
	serverTokenKeeper *mockSwapServerTokenKeeper
	bankKeeper        *mockSwapBankKeeper
}

func setupCreatePoolFixture(
	t *testing.T,
) *createPoolFixture {
	t.Helper()

	encCfg := moduletestutil.MakeTestEncodingConfig()

	addrCodec := addresscodec.NewBech32Codec(
		sdk.GetConfig().GetBech32AccountAddrPrefix(),
	)

	storeKey := storetypes.NewKVStoreKey(
		types.StoreKey,
	)

	storeService := runtime.NewKVStoreService(
		storeKey,
	)

	ctx := testutil.DefaultContextWithDB(
		t,
		storeKey,
		storetypes.NewTransientStoreKey("transient_test"),
	).Ctx

	serverKeeper := &mockSwapServerKeeper{
		servers: make(map[uint64]servertypes.Server),
	}

	serverTokenKeeper := &mockSwapServerTokenKeeper{
		tokens: make(map[uint64]servertokentypes.ServerToken),
	}

	bankKeeper := &mockSwapBankKeeper{}

	authority := authtypes.NewModuleAddress(
		types.GovModuleName,
	)

	k := NewKeeper(
		storeService,
		encCfg.Codec,
		addrCodec,
		bankKeeper,
		serverKeeper,
		serverTokenKeeper,
		authority,
	)

	require.NoError(
		t,
		k.InitGenesis(
			ctx,
			*types.DefaultGenesis(),
		),
	)

	return &createPoolFixture{
		ctx:               ctx,
		keeper:            k,
		addressCodec:      addrCodec,
		serverKeeper:      serverKeeper,
		serverTokenKeeper: serverTokenKeeper,
		bankKeeper:        bankKeeper,
	}
}

func swapTestAddress(
	t *testing.T,
	f *createPoolFixture,
	value byte,
) string {
	t.Helper()

	addressBytes := bytes.Repeat(
		[]byte{value},
		20,
	)

	addr, err := f.addressCodec.BytesToString(
		addressBytes,
	)
	require.NoError(t, err)

	return addr
}

func addCreatePoolServerAndToken(
	t *testing.T,
	f *createPoolFixture,
	serverID uint64,
	owner string,
	status servertypes.ServerStatus,
	denom string,
) {
	t.Helper()

	f.serverKeeper.servers[serverID] = servertypes.Server{
		Id:     serverID,
		Owner:  owner,
		Status: status,
	}

	f.serverTokenKeeper.tokens[serverID] =
		servertokentypes.ServerToken{
			ServerId: serverID,
			Denom:    denom,
			Admin:    owner,
		}
}

func TestCalculateInitialShares(
	t *testing.T,
) {
	total, creator, err := calculateInitialShares(
		sdkmath.NewInt(100_000_000),
		sdkmath.NewInt(10_000_000),
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"31622776",
		total.String(),
	)

	require.Equal(
		t,
		"31622775",
		creator.String(),
	)
}

func TestCalculateInitialSharesRejectsTooSmallLiquidity(
	t *testing.T,
) {
	_, _, err := calculateInitialShares(
		sdkmath.NewInt(1),
		sdkmath.NewInt(1),
	)
	require.Error(t, err)
}

func TestCreatePoolSuccess(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	creator := swapTestAddress(
		t,
		f,
		1,
	)

	const serverID uint64 = 12
	const tokenDenom = "server/12/gold"

	addCreatePoolServerAndToken(
		t,
		f,
		serverID,
		creator,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
		tokenDenom,
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			200_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			20_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	res, err := ms.CreatePool(
		f.ctx,
		&types.MsgCreatePool{
			Creator:     creator,
			ServerId:    serverID,
			MucAmount:   "100000000",
			TokenAmount: "10000000",
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		uint64(1),
		res.PoolId,
	)

	require.Equal(
		t,
		"31622775",
		res.Shares,
	)

	pool, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		serverID,
		pool.ServerId,
	)

	require.Equal(
		t,
		tokenDenom,
		pool.TokenDenom,
	)

	require.Equal(
		t,
		"100000000",
		pool.ReserveMuc,
	)

	require.Equal(
		t,
		"10000000",
		pool.ReserveToken,
	)

	require.Equal(
		t,
		"31622776",
		pool.TotalShares,
	)

	poolID, err := f.keeper.PoolByServer.Get(
		f.ctx,
		serverID,
	)
	require.NoError(t, err)
	require.Equal(
		t,
		uint64(1),
		poolID,
	)

	poolID, err = f.keeper.PoolByDenom.Get(
		f.ctx,
		tokenDenom,
	)
	require.NoError(t, err)
	require.Equal(
		t,
		uint64(1),
		poolID,
	)

	shares, err := f.keeper.LiquidityPosition.Get(
		f.ctx,
		collections.Join(
			uint64(1),
			creator,
		),
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"31622775",
		shares,
	)

	poolSeq, err := f.keeper.PoolSeq.Get(
		f.ctx,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		uint64(1),
		poolSeq,
	)

	require.Equal(
		t,
		1,
		f.bankKeeper.sendCalls,
	)

	require.Equal(
		t,
		types.ModuleName,
		f.bankKeeper.sentModule,
	)

	require.Equal(
		t,
		sdk.NewCoins(
			sdk.NewInt64Coin(
				types.BaseDenom,
				100_000_000,
			),
			sdk.NewInt64Coin(
				tokenDenom,
				10_000_000,
			),
		),
		f.bankKeeper.sentCoins,
	)
}

func TestCreatePoolRejectsSuspendedServer(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	creator := swapTestAddress(
		t,
		f,
		2,
	)

	addCreatePoolServerAndToken(
		t,
		f,
		20,
		creator,
		servertypes.ServerStatus_SERVER_STATUS_SUSPENDED,
		"server/20/lem",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			100_000_000,
		),
		sdk.NewInt64Coin(
			"server/20/lem",
			10_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.CreatePool(
		f.ctx,
		&types.MsgCreatePool{
			Creator:     creator,
			ServerId:    20,
			MucAmount:   "100000000",
			TokenAmount: "10000000",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrServerNotActive,
	)

	require.Zero(
		t,
		f.bankKeeper.sendCalls,
	)
}

func TestCreatePoolRejectsNonAdmin(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	admin := swapTestAddress(
		t,
		f,
		3,
	)

	other := swapTestAddress(
		t,
		f,
		4,
	)

	addCreatePoolServerAndToken(
		t,
		f,
		30,
		admin,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
		"server/30/dragon",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			100_000_000,
		),
		sdk.NewInt64Coin(
			"server/30/dragon",
			10_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.CreatePool(
		f.ctx,
		&types.MsgCreatePool{
			Creator:     other,
			ServerId:    30,
			MucAmount:   "100000000",
			TokenAmount: "10000000",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrUnauthorized,
	)

	require.Zero(
		t,
		f.bankKeeper.sendCalls,
	)
}

func TestCreatePoolRejectsDuplicate(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	creator := swapTestAddress(
		t,
		f,
		5,
	)

	const serverID uint64 = 40
	const tokenDenom = "server/40/gold"

	addCreatePoolServerAndToken(
		t,
		f,
		serverID,
		creator,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
		tokenDenom,
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			500_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			50_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	req := &types.MsgCreatePool{
		Creator:     creator,
		ServerId:    serverID,
		MucAmount:   "100000000",
		TokenAmount: "10000000",
	}

	_, err := ms.CreatePool(
		f.ctx,
		req,
	)
	require.NoError(t, err)

	_, err = ms.CreatePool(
		f.ctx,
		req,
	)

	require.ErrorIs(
		t,
		err,
		types.ErrPoolAlreadyExists,
	)

	require.Equal(
		t,
		1,
		f.bankKeeper.sendCalls,
	)
}

func TestCreatePoolRejectsInsufficientMuc(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	creator := swapTestAddress(
		t,
		f,
		6,
	)

	const tokenDenom = "server/50/gold"

	addCreatePoolServerAndToken(
		t,
		f,
		50,
		creator,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
		tokenDenom,
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			99_999_999,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			10_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.CreatePool(
		f.ctx,
		&types.MsgCreatePool{
			Creator:     creator,
			ServerId:    50,
			MucAmount:   "100000000",
			TokenAmount: "10000000",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrInsufficientFunds,
	)

	require.Zero(
		t,
		f.bankKeeper.sendCalls,
	)
}

func TestCreatePoolRejectsInsufficientToken(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	creator := swapTestAddress(
		t,
		f,
		7,
	)

	const tokenDenom = "server/60/gold"

	addCreatePoolServerAndToken(
		t,
		f,
		60,
		creator,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
		tokenDenom,
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			100_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			9_999_999,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.CreatePool(
		f.ctx,
		&types.MsgCreatePool{
			Creator:     creator,
			ServerId:    60,
			MucAmount:   "100000000",
			TokenAmount: "10000000",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrInsufficientFunds,
	)

	require.Zero(
		t,
		f.bankKeeper.sendCalls,
	)
}

func TestCreatePoolBankFailureLeavesNoPoolState(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	creator := swapTestAddress(
		t,
		f,
		8,
	)

	const serverID uint64 = 70
	const tokenDenom = "server/70/gold"

	addCreatePoolServerAndToken(
		t,
		f,
		serverID,
		creator,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
		tokenDenom,
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			100_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			10_000_000,
		),
	)

	f.bankKeeper.sendErr = errors.New(
		"bank transfer failed",
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.CreatePool(
		f.ctx,
		&types.MsgCreatePool{
			Creator:     creator,
			ServerId:    serverID,
			MucAmount:   "100000000",
			TokenAmount: "10000000",
		},
	)
	require.Error(t, err)

	hasPool, err := f.keeper.PoolByServer.Has(
		f.ctx,
		serverID,
	)
	require.NoError(t, err)
	require.False(t, hasPool)

	hasPool, err = f.keeper.PoolByDenom.Has(
		f.ctx,
		tokenDenom,
	)
	require.NoError(t, err)
	require.False(t, hasPool)

	poolSeq, err := f.keeper.PoolSeq.Get(
		f.ctx,
	)
	require.NoError(t, err)
	require.Equal(
		t,
		uint64(0),
		poolSeq,
	)
}

func seedSwapPool(
	t *testing.T,
	f *createPoolFixture,
	poolID uint64,
	serverID uint64,
	tokenDenom string,
	reserveMuc string,
	reserveToken string,
	totalShares string,
) {
	t.Helper()

	require.NoError(
		t,
		f.keeper.Pool.Set(
			f.ctx,
			poolID,
			types.Pool{
				Id:           poolID,
				ServerId:     serverID,
				TokenDenom:   tokenDenom,
				ReserveMuc:   reserveMuc,
				ReserveToken: reserveToken,
				TotalShares:  totalShares,
			},
		),
	)

	require.NoError(
		t,
		f.keeper.PoolByServer.Set(
			f.ctx,
			serverID,
			poolID,
		),
	)

	require.NoError(
		t,
		f.keeper.PoolByDenom.Set(
			f.ctx,
			tokenDenom,
			poolID,
		),
	)

	require.NoError(
		t,
		f.keeper.PoolSeq.Set(
			f.ctx,
			poolID,
		),
	)
}

func seedLiquidityPosition(
	t *testing.T,
	f *createPoolFixture,
	poolID uint64,
	provider string,
	shares string,
) {
	t.Helper()

	require.NoError(
		t,
		f.keeper.LiquidityPosition.Set(
			f.ctx,
			collections.Join(
				poolID,
				provider,
			),
			shares,
		),
	)

	require.NoError(
		t,
		f.keeper.LiquidityByProvider.Set(
			f.ctx,
			collections.Join(
				provider,
				poolID,
			),
		),
	)
}

func TestCalculateAddLiquidity(
	t *testing.T,
) {
	shares, mucAmount, tokenAmount, err :=
		calculateAddLiquidity(
			sdkmath.NewInt(10_000_000),
			sdkmath.NewInt(1_000_000),
			sdkmath.NewInt(100_000_000),
			sdkmath.NewInt(10_000_000),
			sdkmath.NewInt(31_622_776),
		)

	require.NoError(t, err)

	require.Equal(
		t,
		"3162277",
		shares.String(),
	)

	require.Equal(
		t,
		"9999999",
		mucAmount.String(),
	)

	require.Equal(
		t,
		"1000000",
		tokenAmount.String(),
	)
}

func TestAddLiquiditySuccess(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		21,
	)

	const tokenDenom = "server/100/gold"

	seedSwapPool(
		t,
		f,
		1,
		100,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			2_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	res, err := ms.AddLiquidity(
		f.ctx,
		&types.MsgAddLiquidity{
			Creator:        provider,
			PoolId:         1,
			MaxMucAmount:   "10000000",
			MaxTokenAmount: "1000000",
			MinShares:      "3000000",
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"3162277",
		res.Shares,
	)

	require.Equal(
		t,
		"9999999",
		res.MucAmount,
	)

	require.Equal(
		t,
		"1000000",
		res.TokenAmount,
	)

	pool, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"109999999",
		pool.ReserveMuc,
	)

	require.Equal(
		t,
		"11000000",
		pool.ReserveToken,
	)

	require.Equal(
		t,
		"34785053",
		pool.TotalShares,
	)

	position, err := f.keeper.LiquidityPosition.Get(
		f.ctx,
		collections.Join(
			uint64(1),
			provider,
		),
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"3162277",
		position,
	)

	require.Equal(
		t,
		1,
		f.bankKeeper.sendCalls,
	)

	require.Equal(
		t,
		sdk.NewCoins(
			sdk.NewInt64Coin(
				types.BaseDenom,
				9_999_999,
			),
			sdk.NewInt64Coin(
				tokenDenom,
				1_000_000,
			),
		),
		f.bankKeeper.sentCoins,
	)
}

func TestAddLiquidityUsesLimitingAsset(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		22,
	)

	const tokenDenom = "server/101/gold"

	seedSwapPool(
		t,
		f,
		1,
		101,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			50_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			5_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	res, err := ms.AddLiquidity(
		f.ctx,
		&types.MsgAddLiquidity{
			Creator: provider,
			PoolId:  1,

			// Provider permits significantly more MUC than
			// required by the available token side.
			MaxMucAmount:   "20000000",
			MaxTokenAmount: "1000000",
			MinShares:      "1",
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"3162277",
		res.Shares,
	)

	// Only the proportional MUC amount is consumed.
	require.Equal(
		t,
		"9999999",
		res.MucAmount,
	)

	require.Equal(
		t,
		"1000000",
		res.TokenAmount,
	)
}

func TestAddLiquidityAccumulatesExistingPosition(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		23,
	)

	const tokenDenom = "server/102/gold"

	seedSwapPool(
		t,
		f,
		1,
		102,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	require.NoError(
		t,
		f.keeper.LiquidityPosition.Set(
			f.ctx,
			collections.Join(
				uint64(1),
				provider,
			),
			"1000",
		),
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			2_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.AddLiquidity(
		f.ctx,
		&types.MsgAddLiquidity{
			Creator:        provider,
			PoolId:         1,
			MaxMucAmount:   "10000000",
			MaxTokenAmount: "1000000",
			MinShares:      "1",
		},
	)
	require.NoError(t, err)

	position, err := f.keeper.LiquidityPosition.Get(
		f.ctx,
		collections.Join(
			uint64(1),
			provider,
		),
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"3163277",
		position,
	)
}

func TestAddLiquidityRejectsSlippage(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		24,
	)

	const tokenDenom = "server/103/gold"

	seedSwapPool(
		t,
		f,
		1,
		103,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			2_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.AddLiquidity(
		f.ctx,
		&types.MsgAddLiquidity{
			Creator:        provider,
			PoolId:         1,
			MaxMucAmount:   "10000000",
			MaxTokenAmount: "1000000",

			// Actual result is 3,162,277.
			MinShares: "3162278",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrSlippage,
	)

	require.Zero(
		t,
		f.bankKeeper.sendCalls,
	)
}

func TestAddLiquidityRejectsInsufficientFunds(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		25,
	)

	const tokenDenom = "server/104/gold"

	seedSwapPool(
		t,
		f,
		1,
		104,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			9_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			2_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.AddLiquidity(
		f.ctx,
		&types.MsgAddLiquidity{
			Creator:        provider,
			PoolId:         1,
			MaxMucAmount:   "10000000",
			MaxTokenAmount: "1000000",
			MinShares:      "1",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrInsufficientFunds,
	)

	require.Zero(
		t,
		f.bankKeeper.sendCalls,
	)
}

func TestAddLiquidityDoesNotDependOnServerStatus(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		26,
	)

	const tokenDenom = "server/105/gold"

	seedSwapPool(
		t,
		f,
		1,
		105,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	// If AddLiquidity tried to consult x/server,
	// this would make the operation fail.
	f.serverKeeper.err = errors.New(
		"server keeper must not be called",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			2_000_000,
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.AddLiquidity(
		f.ctx,
		&types.MsgAddLiquidity{
			Creator:        provider,
			PoolId:         1,
			MaxMucAmount:   "10000000",
			MaxTokenAmount: "1000000",
			MinShares:      "1",
		},
	)

	require.NoError(t, err)
}

func TestAddLiquidityRejectsMissingPool(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		27,
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.AddLiquidity(
		f.ctx,
		&types.MsgAddLiquidity{
			Creator:        provider,
			PoolId:         999,
			MaxMucAmount:   "10000000",
			MaxTokenAmount: "1000000",
			MinShares:      "1",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrPoolNotFound,
	)
}

func TestAddLiquidityBankFailureLeavesPoolUnchanged(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		28,
	)

	const tokenDenom = "server/106/gold"

	seedSwapPool(
		t,
		f,
		1,
		106,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			2_000_000,
		),
	)

	f.bankKeeper.sendErr = errors.New(
		"bank transfer failed",
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.AddLiquidity(
		f.ctx,
		&types.MsgAddLiquidity{
			Creator:        provider,
			PoolId:         1,
			MaxMucAmount:   "10000000",
			MaxTokenAmount: "1000000",
			MinShares:      "1",
		},
	)
	require.Error(t, err)

	pool, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"100000000",
		pool.ReserveMuc,
	)

	require.Equal(
		t,
		"10000000",
		pool.ReserveToken,
	)

	require.Equal(
		t,
		"31622776",
		pool.TotalShares,
	)

	hasPosition, err := f.keeper.LiquidityPosition.Has(
		f.ctx,
		collections.Join(
			uint64(1),
			provider,
		),
	)
	require.NoError(t, err)
	require.False(t, hasPosition)
}

func TestCalculateRemoveLiquidity(
	t *testing.T,
) {
	mucAmount, tokenAmount, err :=
		calculateRemoveLiquidity(
			sdkmath.NewInt(3_162_277),
			sdkmath.NewInt(109_999_999),
			sdkmath.NewInt(11_000_000),
			sdkmath.NewInt(34_785_053),
		)

	require.NoError(t, err)
	require.True(t, mucAmount.IsPositive())
	require.True(t, tokenAmount.IsPositive())
}

func TestRemoveLiquidityPartial(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(t, f, 31)

	const tokenDenom = "server/200/gold"

	seedSwapPool(
		t,
		f,
		1,
		200,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	require.NoError(
		t,
		f.keeper.LiquidityPosition.Set(
			f.ctx,
			collections.Join(
				uint64(1),
				provider,
			),
			"10000000",
		),
	)

	ms := NewMsgServerImpl(f.keeper)

	res, err := ms.RemoveLiquidity(
		f.ctx,
		&types.MsgRemoveLiquidity{
			Creator:        provider,
			PoolId:         1,
			Shares:         "5000000",
			MinMucAmount:   "0",
			MinTokenAmount: "0",
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"15811388",
		res.MucAmount,
	)

	require.Equal(
		t,
		"1581138",
		res.TokenAmount,
	)

	position, err := f.keeper.LiquidityPosition.Get(
		f.ctx,
		collections.Join(
			uint64(1),
			provider,
		),
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"5000000",
		position,
	)

	pool, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"84188612",
		pool.ReserveMuc,
	)

	require.Equal(
		t,
		"8418862",
		pool.ReserveToken,
	)

	require.Equal(
		t,
		"26622776",
		pool.TotalShares,
	)

	require.Equal(
		t,
		1,
		f.bankKeeper.moduleSendCalls,
	)

	require.Equal(
		t,
		types.ModuleName,
		f.bankKeeper.moduleSentModule,
	)

	require.Equal(
		t,
		sdk.NewCoins(
			sdk.NewInt64Coin(
				types.BaseDenom,
				15_811_388,
			),
			sdk.NewInt64Coin(
				tokenDenom,
				1_581_138,
			),
		),
		f.bankKeeper.moduleSentCoins,
	)
}

func TestRemoveLiquidityEntireProviderPosition(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(t, f, 32)

	const tokenDenom = "server/201/gold"

	seedSwapPool(
		t,
		f,
		1,
		201,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	// Simulates the original pool creator:
	// TotalShares = creator shares + 1 permanently locked share.
	require.NoError(
		t,
		f.keeper.LiquidityPosition.Set(
			f.ctx,
			collections.Join(
				uint64(1),
				provider,
			),
			"31622775",
		),
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.RemoveLiquidity(
		f.ctx,
		&types.MsgRemoveLiquidity{
			Creator:        provider,
			PoolId:         1,
			Shares:         "31622775",
			MinMucAmount:   "0",
			MinTokenAmount: "0",
		},
	)
	require.NoError(t, err)

	hasPosition, err := f.keeper.LiquidityPosition.Has(
		f.ctx,
		collections.Join(
			uint64(1),
			provider,
		),
	)
	require.NoError(t, err)
	require.False(t, hasPosition)

	pool, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)

	// The permanently locked share remains.
	require.Equal(
		t,
		"1",
		pool.TotalShares,
	)

	reserveMuc, ok := sdkmath.NewIntFromString(
		pool.ReserveMuc,
	)
	require.True(t, ok)
	require.True(t, reserveMuc.IsPositive())

	reserveToken, ok := sdkmath.NewIntFromString(
		pool.ReserveToken,
	)
	require.True(t, ok)
	require.True(t, reserveToken.IsPositive())
}

func TestRemoveLiquidityRejectsTooManyShares(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(t, f, 33)

	const tokenDenom = "server/202/gold"

	seedSwapPool(
		t,
		f,
		1,
		202,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	require.NoError(
		t,
		f.keeper.LiquidityPosition.Set(
			f.ctx,
			collections.Join(
				uint64(1),
				provider,
			),
			"1000",
		),
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.RemoveLiquidity(
		f.ctx,
		&types.MsgRemoveLiquidity{
			Creator:        provider,
			PoolId:         1,
			Shares:         "1001",
			MinMucAmount:   "0",
			MinTokenAmount: "0",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrInsufficientShares,
	)

	require.Zero(
		t,
		f.bankKeeper.moduleSendCalls,
	)
}

func TestRemoveLiquidityRejectsSlippage(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(t, f, 34)

	const tokenDenom = "server/203/gold"

	seedSwapPool(
		t,
		f,
		1,
		203,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	require.NoError(
		t,
		f.keeper.LiquidityPosition.Set(
			f.ctx,
			collections.Join(
				uint64(1),
				provider,
			),
			"5000000",
		),
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.RemoveLiquidity(
		f.ctx,
		&types.MsgRemoveLiquidity{
			Creator: provider,
			PoolId:  1,
			Shares:  "5000000",

			// Actual MUC out is 15,811,388.
			MinMucAmount:   "15811389",
			MinTokenAmount: "0",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrSlippage,
	)

	require.Zero(
		t,
		f.bankKeeper.moduleSendCalls,
	)
}

func TestRemoveLiquidityDoesNotDependOnServerStatus(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(t, f, 35)

	const tokenDenom = "server/204/gold"

	seedSwapPool(
		t,
		f,
		1,
		204,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	require.NoError(
		t,
		f.keeper.LiquidityPosition.Set(
			f.ctx,
			collections.Join(
				uint64(1),
				provider,
			),
			"1000000",
		),
	)

	// RemoveLiquidity must not ask x/server whether the
	// server is ACTIVE or SUSPENDED.
	f.serverKeeper.err = errors.New(
		"server keeper must not be called",
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.RemoveLiquidity(
		f.ctx,
		&types.MsgRemoveLiquidity{
			Creator:        provider,
			PoolId:         1,
			Shares:         "1000000",
			MinMucAmount:   "0",
			MinTokenAmount: "0",
		},
	)

	require.NoError(t, err)
}

func TestRemoveLiquidityRejectsMissingPool(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(t, f, 36)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.RemoveLiquidity(
		f.ctx,
		&types.MsgRemoveLiquidity{
			Creator:        provider,
			PoolId:         999,
			Shares:         "1",
			MinMucAmount:   "0",
			MinTokenAmount: "0",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrPoolNotFound,
	)
}

func TestRemoveLiquidityBankFailureLeavesStateUnchanged(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(t, f, 37)

	const tokenDenom = "server/205/gold"

	seedSwapPool(
		t,
		f,
		1,
		205,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	require.NoError(
		t,
		f.keeper.LiquidityPosition.Set(
			f.ctx,
			collections.Join(
				uint64(1),
				provider,
			),
			"5000000",
		),
	)

	f.bankKeeper.moduleSendErr = errors.New(
		"module transfer failed",
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.RemoveLiquidity(
		f.ctx,
		&types.MsgRemoveLiquidity{
			Creator:        provider,
			PoolId:         1,
			Shares:         "5000000",
			MinMucAmount:   "0",
			MinTokenAmount: "0",
		},
	)
	require.Error(t, err)

	pool, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"100000000",
		pool.ReserveMuc,
	)

	require.Equal(
		t,
		"10000000",
		pool.ReserveToken,
	)

	require.Equal(
		t,
		"31622776",
		pool.TotalShares,
	)

	position, err := f.keeper.LiquidityPosition.Get(
		f.ctx,
		collections.Join(
			uint64(1),
			provider,
		),
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"5000000",
		position,
	)
}

func TestCalculateSwapExactIn(
	t *testing.T,
) {
	calculation, err := calculateSwapExactIn(
		sdkmath.NewInt(10_000_000),
		sdkmath.NewInt(100_000_000),
		sdkmath.NewInt(10_000_000),
		30,
		5,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"30000",
		calculation.TotalFee.String(),
	)

	require.Equal(
		t,
		"5000",
		calculation.ProtocolFee.String(),
	)

	require.Equal(
		t,
		"25000",
		calculation.LPFee.String(),
	)

	require.Equal(
		t,
		"9970000",
		calculation.EffectiveInput.String(),
	)

	require.Equal(
		t,
		"906610",
		calculation.AmountOut.String(),
	)
}

func TestSwapExactInMucToToken(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	trader := swapTestAddress(t, f, 41)

	const tokenDenom = "server/300/gold"

	seedSwapPool(
		t,
		f,
		1,
		300,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
	)

	ms := NewMsgServerImpl(f.keeper)

	res, err := ms.SwapExactIn(
		f.ctx,
		&types.MsgSwapExactIn{
			Creator:      trader,
			PoolId:       1,
			InputDenom:   types.BaseDenom,
			AmountIn:     "10000000",
			MinAmountOut: "900000",
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		tokenDenom,
		res.OutputDenom,
	)

	require.Equal(
		t,
		"906610",
		res.AmountOut,
	)

	require.Equal(
		t,
		"30000",
		res.TotalFee,
	)

	require.Equal(
		t,
		"5000",
		res.ProtocolFee,
	)

	require.Equal(
		t,
		"25000",
		res.LpFee,
	)

	pool, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"109995000",
		pool.ReserveMuc,
	)

	require.Equal(
		t,
		"9093390",
		pool.ReserveToken,
	)

	protocolFee, err := f.keeper.ProtocolFees.Get(
		f.ctx,
		types.BaseDenom,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"5000",
		protocolFee,
	)

	require.Equal(
		t,
		1,
		f.bankKeeper.sendCalls,
	)

	require.Equal(
		t,
		sdk.NewCoins(
			sdk.NewInt64Coin(
				types.BaseDenom,
				10_000_000,
			),
		),
		f.bankKeeper.sentCoins,
	)

	require.Equal(
		t,
		1,
		f.bankKeeper.moduleSendCalls,
	)

	require.Equal(
		t,
		sdk.NewCoins(
			sdk.NewInt64Coin(
				tokenDenom,
				906_610,
			),
		),
		f.bankKeeper.moduleSentCoins,
	)
}

func TestSwapExactInTokenToMuc(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	trader := swapTestAddress(t, f, 42)

	const tokenDenom = "server/301/gold"

	seedSwapPool(
		t,
		f,
		1,
		301,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			tokenDenom,
			2_000_000,
		),
	)

	ms := NewMsgServerImpl(f.keeper)

	res, err := ms.SwapExactIn(
		f.ctx,
		&types.MsgSwapExactIn{
			Creator:      trader,
			PoolId:       1,
			InputDenom:   tokenDenom,
			AmountIn:     "1000000",
			MinAmountOut: "9000000",
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		types.BaseDenom,
		res.OutputDenom,
	)

	require.Equal(
		t,
		"9066108",
		res.AmountOut,
	)

	require.Equal(
		t,
		"3000",
		res.TotalFee,
	)

	require.Equal(
		t,
		"500",
		res.ProtocolFee,
	)

	require.Equal(
		t,
		"2500",
		res.LpFee,
	)

	pool, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"90933892",
		pool.ReserveMuc,
	)

	require.Equal(
		t,
		"10999500",
		pool.ReserveToken,
	)

	protocolFee, err := f.keeper.ProtocolFees.Get(
		f.ctx,
		tokenDenom,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"500",
		protocolFee,
	)
}

func TestSwapExactInAccumulatesProtocolFees(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	trader := swapTestAddress(t, f, 43)

	const tokenDenom = "server/302/gold"

	seedSwapPool(
		t,
		f,
		1,
		302,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"2000",
		),
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.SwapExactIn(
		f.ctx,
		&types.MsgSwapExactIn{
			Creator:      trader,
			PoolId:       1,
			InputDenom:   types.BaseDenom,
			AmountIn:     "10000000",
			MinAmountOut: "1",
		},
	)
	require.NoError(t, err)

	protocolFee, err := f.keeper.ProtocolFees.Get(
		f.ctx,
		types.BaseDenom,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"7000",
		protocolFee,
	)
}

func TestSwapExactInRejectsInvalidDenom(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	trader := swapTestAddress(t, f, 44)

	const tokenDenom = "server/303/gold"

	seedSwapPool(
		t,
		f,
		1,
		303,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.SwapExactIn(
		f.ctx,
		&types.MsgSwapExactIn{
			Creator:      trader,
			PoolId:       1,
			InputDenom:   "server/999/fake",
			AmountIn:     "1000000",
			MinAmountOut: "0",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrInvalidSwapDenom,
	)

	require.Zero(
		t,
		f.bankKeeper.sendCalls,
	)
}

func TestSwapExactInRejectsSlippage(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	trader := swapTestAddress(t, f, 45)

	const tokenDenom = "server/304/gold"

	seedSwapPool(
		t,
		f,
		1,
		304,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.SwapExactIn(
		f.ctx,
		&types.MsgSwapExactIn{
			Creator:    trader,
			PoolId:     1,
			InputDenom: types.BaseDenom,
			AmountIn:   "10000000",

			// Calculated output is 906,610.
			MinAmountOut: "906611",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrSlippage,
	)

	require.Zero(
		t,
		f.bankKeeper.sendCalls,
	)

	require.Zero(
		t,
		f.bankKeeper.moduleSendCalls,
	)
}

func TestSwapExactInRejectsInsufficientFunds(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	trader := swapTestAddress(t, f, 46)

	const tokenDenom = "server/305/gold"

	seedSwapPool(
		t,
		f,
		1,
		305,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			9_999_999,
		),
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.SwapExactIn(
		f.ctx,
		&types.MsgSwapExactIn{
			Creator:      trader,
			PoolId:       1,
			InputDenom:   types.BaseDenom,
			AmountIn:     "10000000",
			MinAmountOut: "1",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrInsufficientFunds,
	)

	require.Zero(
		t,
		f.bankKeeper.sendCalls,
	)
}

func TestSwapExactInDoesNotDependOnServerStatus(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	trader := swapTestAddress(t, f, 47)

	const tokenDenom = "server/306/gold"

	seedSwapPool(
		t,
		f,
		1,
		306,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	// Existing markets remain usable even when x/server
	// is unavailable or the server becomes suspended.
	f.serverKeeper.err = errors.New(
		"server keeper must not be called",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.SwapExactIn(
		f.ctx,
		&types.MsgSwapExactIn{
			Creator:      trader,
			PoolId:       1,
			InputDenom:   types.BaseDenom,
			AmountIn:     "10000000",
			MinAmountOut: "1",
		},
	)

	require.NoError(t, err)
}

func TestSwapExactInRejectsMissingPool(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	trader := swapTestAddress(t, f, 48)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.SwapExactIn(
		f.ctx,
		&types.MsgSwapExactIn{
			Creator:      trader,
			PoolId:       999,
			InputDenom:   types.BaseDenom,
			AmountIn:     "10000000",
			MinAmountOut: "1",
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrPoolNotFound,
	)
}

func TestSwapExactInInputTransferFailureLeavesStateUnchanged(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	trader := swapTestAddress(t, f, 49)

	const tokenDenom = "server/307/gold"

	seedSwapPool(
		t,
		f,
		1,
		307,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
	)

	f.bankKeeper.sendErr = errors.New(
		"input transfer failed",
	)

	ms := NewMsgServerImpl(f.keeper)

	_, err := ms.SwapExactIn(
		f.ctx,
		&types.MsgSwapExactIn{
			Creator:      trader,
			PoolId:       1,
			InputDenom:   types.BaseDenom,
			AmountIn:     "10000000",
			MinAmountOut: "1",
		},
	)
	require.Error(t, err)

	pool, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"100000000",
		pool.ReserveMuc,
	)

	require.Equal(
		t,
		"10000000",
		pool.ReserveToken,
	)

	hasFee, err := f.keeper.ProtocolFees.Has(
		f.ctx,
		types.BaseDenom,
	)
	require.NoError(t, err)
	require.False(t, hasFee)
}

func TestQueryPoolAndIndexes(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const (
		poolID     uint64 = 1
		serverID   uint64 = 400
		tokenDenom        = "server/400/gold"
	)

	seedSwapPool(
		t,
		f,
		poolID,
		serverID,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	byID, err := qs.Pool(
		f.ctx,
		&types.QueryPoolRequest{
			Id: poolID,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		poolID,
		byID.Pool.Id,
	)

	require.Equal(
		t,
		serverID,
		byID.Pool.ServerId,
	)

	byServer, err := qs.PoolByServer(
		f.ctx,
		&types.QueryPoolByServerRequest{
			ServerId: serverID,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		poolID,
		byServer.Pool.Id,
	)

	byDenom, err := qs.PoolByDenom(
		f.ctx,
		&types.QueryPoolByDenomRequest{
			Denom: tokenDenom,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		poolID,
		byDenom.Pool.Id,
	)
}

func TestQueryPoolsPagination(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	seedSwapPool(
		t,
		f,
		1,
		401,
		"server/401/gold",
		"100000000",
		"10000000",
		"31622776",
	)

	seedSwapPool(
		t,
		f,
		2,
		402,
		"server/402/lem",
		"200000000",
		"40000000",
		"89442719",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.Pools(
		f.ctx,
		&types.QueryPoolsRequest{},
	)
	require.NoError(t, err)

	require.Len(
		t,
		res.Pools,
		2,
	)

	require.Equal(
		t,
		uint64(1),
		res.Pools[0].Id,
	)

	require.Equal(
		t,
		uint64(2),
		res.Pools[1].Id,
	)
}

func TestQueryParams(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.Params(
		f.ctx,
		&types.QueryParamsRequest{},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		uint32(30),
		res.Params.SwapFeeBps,
	)

	require.Equal(
		t,
		uint32(5),
		res.Params.ProtocolFeeBps,
	)
}

func TestQuoteExactInMucToToken(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/403/gold"

	seedSwapPool(
		t,
		f,
		1,
		403,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.QuoteExactIn(
		f.ctx,
		&types.QueryQuoteExactInRequest{
			PoolId:     1,
			InputDenom: types.BaseDenom,
			AmountIn:   "10000000",
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		tokenDenom,
		res.OutputDenom,
	)

	require.Equal(
		t,
		"906610",
		res.AmountOut,
	)

	require.Equal(
		t,
		"30000",
		res.TotalFee,
	)

	require.Equal(
		t,
		"5000",
		res.ProtocolFee,
	)

	require.Equal(
		t,
		"25000",
		res.LpFee,
	)

	require.Equal(
		t,
		"9970000",
		res.EffectiveInput,
	)
}

func TestQuoteExactInTokenToMuc(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/404/gold"

	seedSwapPool(
		t,
		f,
		1,
		404,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.QuoteExactIn(
		f.ctx,
		&types.QueryQuoteExactInRequest{
			PoolId:     1,
			InputDenom: tokenDenom,
			AmountIn:   "1000000",
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		types.BaseDenom,
		res.OutputDenom,
	)

	require.Equal(
		t,
		"9066108",
		res.AmountOut,
	)

	require.Equal(
		t,
		"3000",
		res.TotalFee,
	)

	require.Equal(
		t,
		"500",
		res.ProtocolFee,
	)

	require.Equal(
		t,
		"2500",
		res.LpFee,
	)

	require.Equal(
		t,
		"997000",
		res.EffectiveInput,
	)
}

func TestQuoteExactInMatchesSwapExactIn(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	trader := swapTestAddress(
		t,
		f,
		51,
	)

	const tokenDenom = "server/405/gold"

	seedSwapPool(
		t,
		f,
		1,
		405,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	f.bankKeeper.spendable = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			20_000_000,
		),
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	quote, err := qs.QuoteExactIn(
		f.ctx,
		&types.QueryQuoteExactInRequest{
			PoolId:     1,
			InputDenom: types.BaseDenom,
			AmountIn:   "10000000",
		},
	)
	require.NoError(t, err)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	swap, err := ms.SwapExactIn(
		f.ctx,
		&types.MsgSwapExactIn{
			Creator:      trader,
			PoolId:       1,
			InputDenom:   types.BaseDenom,
			AmountIn:     "10000000",
			MinAmountOut: quote.AmountOut,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		quote.OutputDenom,
		swap.OutputDenom,
	)

	require.Equal(
		t,
		quote.AmountOut,
		swap.AmountOut,
	)

	require.Equal(
		t,
		quote.TotalFee,
		swap.TotalFee,
	)

	require.Equal(
		t,
		quote.ProtocolFee,
		swap.ProtocolFee,
	)

	require.Equal(
		t,
		quote.LpFee,
		swap.LpFee,
	)
}

func TestQuoteExactInDoesNotMutatePool(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/406/gold"

	seedSwapPool(
		t,
		f,
		1,
		406,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.QuoteExactIn(
		f.ctx,
		&types.QueryQuoteExactInRequest{
			PoolId:     1,
			InputDenom: types.BaseDenom,
			AmountIn:   "10000000",
		},
	)
	require.NoError(t, err)

	pool, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"100000000",
		pool.ReserveMuc,
	)

	require.Equal(
		t,
		"10000000",
		pool.ReserveToken,
	)

	hasFee, err := f.keeper.ProtocolFees.Has(
		f.ctx,
		types.BaseDenom,
	)
	require.NoError(t, err)

	require.False(
		t,
		hasFee,
	)
}

func TestQueryPoolMissing(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.Pool(
		f.ctx,
		&types.QueryPoolRequest{
			Id: 999,
		},
	)

	require.Error(t, err)
}

func TestQueryPoolByServerMissing(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.PoolByServer(
		f.ctx,
		&types.QueryPoolByServerRequest{
			ServerId: 999,
		},
	)

	require.Error(t, err)
}

func TestQueryPoolByDenomMissing(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.PoolByDenom(
		f.ctx,
		&types.QueryPoolByDenomRequest{
			Denom: "server/999/missing",
		},
	)

	require.Error(t, err)
}

func TestQuoteExactInRejectsInvalidDenom(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	seedSwapPool(
		t,
		f,
		1,
		407,
		"server/407/gold",
		"100000000",
		"10000000",
		"31622776",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.QuoteExactIn(
		f.ctx,
		&types.QueryQuoteExactInRequest{
			PoolId:     1,
			InputDenom: "server/999/fake",
			AmountIn:   "10000000",
		},
	)

	require.Error(t, err)
}

func TestSwapStateInvariantsValid(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/500/gold"

	seedSwapPool(
		t,
		f,
		1,
		500,
		tokenDenom,
		"109995000",
		"9093390",
		"31622776",
	)

	provider := swapTestAddress(
		t,
		f,
		61,
	)

	seedLiquidityPosition(
		t,
		f,
		1,
		provider,
		"31622775",
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"5000",
		),
	)

	// Exact obligations:
	//
	// umuc  = 109,995,000 pool + 5,000 protocol
	// token =   9,093,390 pool
	f.bankKeeper.moduleBalances = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			110_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			9_093_390,
		),
	)

	require.NoError(
		t,
		f.keeper.ValidateStateInvariants(
			f.ctx,
		),
	)
}

func TestSwapStateInvariantsAllowExtraModuleBalance(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/501/gold"

	seedSwapPool(
		t,
		f,
		1,
		501,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	provider := swapTestAddress(
		t,
		f,
		62,
	)

	seedLiquidityPosition(
		t,
		f,
		1,
		provider,
		"31622775",
	)

	// Someone may accidentally transfer extra coins directly
	// to the module account. This must not make the module invalid.
	f.bankKeeper.moduleBalances = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			150_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			15_000_000,
		),
	)

	require.NoError(
		t,
		f.keeper.ValidateStateInvariants(
			f.ctx,
		),
	)
}

func TestSwapStateInvariantsDetectUndercollateralizedMuc(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/502/gold"

	seedSwapPool(
		t,
		f,
		1,
		502,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	provider := swapTestAddress(
		t,
		f,
		63,
	)

	seedLiquidityPosition(
		t,
		f,
		1,
		provider,
		"31622775",
	)

	f.bankKeeper.moduleBalances = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			99_999_999,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			10_000_000,
		),
	)

	err := f.keeper.ValidateStateInvariants(
		f.ctx,
	)

	require.Error(t, err)
	require.Contains(
		t,
		err.Error(),
		"undercollateralized",
	)
}

func TestSwapStateInvariantsDetectShareMismatch(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/503/gold"

	seedSwapPool(
		t,
		f,
		1,
		503,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	provider := swapTestAddress(
		t,
		f,
		64,
	)

	// Deliberately one share short:
	//
	// expected user shares = 31,622,775
	seedLiquidityPosition(
		t,
		f,
		1,
		provider,
		"31622774",
	)

	f.bankKeeper.moduleBalances = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			100_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			10_000_000,
		),
	)

	err := f.keeper.ValidateStateInvariants(
		f.ctx,
	)

	require.Error(t, err)
	require.Contains(
		t,
		err.Error(),
		"share mismatch",
	)
}

func TestSwapStateInvariantsDetectBadServerIndex(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/504/gold"

	seedSwapPool(
		t,
		f,
		1,
		504,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	provider := swapTestAddress(
		t,
		f,
		65,
	)

	seedLiquidityPosition(
		t,
		f,
		1,
		provider,
		"31622775",
	)

	// Corrupt the secondary index.
	require.NoError(
		t,
		f.keeper.PoolByServer.Set(
			f.ctx,
			504,
			999,
		),
	)

	f.bankKeeper.moduleBalances = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			100_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			10_000_000,
		),
	)

	err := f.keeper.ValidateStateInvariants(
		f.ctx,
	)

	require.Error(t, err)
	require.Contains(
		t,
		err.Error(),
		"server index",
	)
}

func TestSwapStateInvariantsDetectOrphanDenomIndex(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	require.NoError(
		t,
		f.keeper.PoolByDenom.Set(
			f.ctx,
			"server/999/orphan",
			999,
		),
	)

	err := f.keeper.ValidateStateInvariants(
		f.ctx,
	)

	require.Error(t, err)
	require.Contains(
		t,
		err.Error(),
		"references missing pool",
	)
}

func TestSwapStateInvariantsDetectMissingProviderLiquidityIndex(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/510/gold"

	seedSwapPool(
		t,
		f,
		1,
		510,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	provider := swapTestAddress(
		t,
		f,
		70,
	)

	// Deliberately create only the primary position.
	require.NoError(
		t,
		f.keeper.LiquidityPosition.Set(
			f.ctx,
			collections.Join(
				uint64(1),
				provider,
			),
			"31622775",
		),
	)

	f.bankKeeper.moduleBalances = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			100_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			10_000_000,
		),
	)

	err := f.keeper.ValidateStateInvariants(
		f.ctx,
	)

	require.Error(t, err)
	require.Contains(
		t,
		err.Error(),
		"missing provider liquidity index",
	)
}

func TestSwapStateInvariantsDetectOrphanProviderLiquidityIndex(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/511/gold"

	seedSwapPool(
		t,
		f,
		1,
		511,
		tokenDenom,
		"100000000",
		"10000000",
		"1",
	)

	provider := swapTestAddress(
		t,
		f,
		71,
	)

	// Deliberately create only the reverse index.
	require.NoError(
		t,
		f.keeper.LiquidityByProvider.Set(
			f.ctx,
			collections.Join(
				provider,
				uint64(1),
			),
		),
	)

	f.bankKeeper.moduleBalances = sdk.NewCoins(
		sdk.NewInt64Coin(
			types.BaseDenom,
			100_000_000,
		),
		sdk.NewInt64Coin(
			tokenDenom,
			10_000_000,
		),
	)

	err := f.keeper.ValidateStateInvariants(
		f.ctx,
	)

	require.Error(t, err)
	require.Contains(
		t,
		err.Error(),
		"references missing position",
	)
}

func TestQueryLiquidityPositionSuccess(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		80,
	)

	seedSwapPool(
		t,
		f,
		1,
		600,
		"server/600/gold",
		"100000000",
		"10000000",
		"31622776",
	)

	seedLiquidityPosition(
		t,
		f,
		1,
		provider,
		"31622775",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.LiquidityPosition(
		f.ctx,
		&types.QueryLiquidityPositionRequest{
			PoolId:   1,
			Provider: provider,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		uint64(1),
		res.Position.PoolId,
	)

	require.Equal(
		t,
		provider,
		res.Position.Provider,
	)

	require.Equal(
		t,
		"31622775",
		res.Position.Shares,
	)
}

func TestQueryLiquidityPositionMissing(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		81,
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.LiquidityPosition(
		f.ctx,
		&types.QueryLiquidityPositionRequest{
			PoolId:   1,
			Provider: provider,
		},
	)

	require.Error(t, err)
}

func TestQueryLiquidityPositionRejectsInvalidPoolID(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		82,
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.LiquidityPosition(
		f.ctx,
		&types.QueryLiquidityPositionRequest{
			PoolId:   0,
			Provider: provider,
		},
	)

	require.Error(t, err)
}

func TestQueryLiquidityPositionRejectsInvalidProvider(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.LiquidityPosition(
		f.ctx,
		&types.QueryLiquidityPositionRequest{
			PoolId:   1,
			Provider: "not-an-address",
		},
	)

	require.Error(t, err)
}

func TestQueryLiquidityPositionsByProvider(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		83,
	)

	otherProvider := swapTestAddress(
		t,
		f,
		84,
	)

	seedSwapPool(
		t,
		f,
		1,
		601,
		"server/601/gold",
		"100000000",
		"10000000",
		"101",
	)

	seedSwapPool(
		t,
		f,
		2,
		602,
		"server/602/bone",
		"200000000",
		"20000000",
		"201",
	)

	seedSwapPool(
		t,
		f,
		3,
		603,
		"server/603/zen",
		"300000000",
		"30000000",
		"301",
	)

	seedLiquidityPosition(
		t,
		f,
		1,
		provider,
		"100",
	)

	seedLiquidityPosition(
		t,
		f,
		2,
		provider,
		"200",
	)

	seedLiquidityPosition(
		t,
		f,
		3,
		otherProvider,
		"300",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.LiquidityPositionsByProvider(
		f.ctx,
		&types.QueryLiquidityPositionsByProviderRequest{
			Provider: provider,
		},
	)
	require.NoError(t, err)

	require.Len(
		t,
		res.Positions,
		2,
	)

	require.Equal(
		t,
		uint64(1),
		res.Positions[0].PoolId,
	)

	require.Equal(
		t,
		"100",
		res.Positions[0].Shares,
	)

	require.Equal(
		t,
		uint64(2),
		res.Positions[1].PoolId,
	)

	require.Equal(
		t,
		"200",
		res.Positions[1].Shares,
	)

	for _, position := range res.Positions {
		require.Equal(
			t,
			provider,
			position.Provider,
		)
	}
}

func TestQueryLiquidityPositionsByProviderEmpty(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		85,
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.LiquidityPositionsByProvider(
		f.ctx,
		&types.QueryLiquidityPositionsByProviderRequest{
			Provider: provider,
		},
	)
	require.NoError(t, err)

	require.Empty(
		t,
		res.Positions,
	)
}

func TestQueryLiquidityPositionsByProviderRejectsInvalidProvider(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.LiquidityPositionsByProvider(
		f.ctx,
		&types.QueryLiquidityPositionsByProviderRequest{
			Provider: "invalid-address",
		},
	)

	require.Error(t, err)
}

func TestQuerySpotPriceTokenToMuc(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/610/gold"

	seedSwapPool(
		t,
		f,
		1,
		610,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.SpotPrice(
		f.ctx,
		&types.QuerySpotPriceRequest{
			PoolId:    1,
			BaseDenom: tokenDenom,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		tokenDenom,
		res.BaseDenom,
	)

	require.Equal(
		t,
		types.BaseDenom,
		res.QuoteDenom,
	)

	require.Equal(
		t,
		"10000000",
		res.BaseAmount,
	)

	require.Equal(
		t,
		"100000000",
		res.QuoteAmount,
	)
}

func TestQuerySpotPriceMucToToken(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/611/gold"

	seedSwapPool(
		t,
		f,
		1,
		611,
		tokenDenom,
		"100000000",
		"10000000",
		"31622776",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.SpotPrice(
		f.ctx,
		&types.QuerySpotPriceRequest{
			PoolId:    1,
			BaseDenom: types.BaseDenom,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		types.BaseDenom,
		res.BaseDenom,
	)

	require.Equal(
		t,
		tokenDenom,
		res.QuoteDenom,
	)

	require.Equal(
		t,
		"100000000",
		res.BaseAmount,
	)

	require.Equal(
		t,
		"10000000",
		res.QuoteAmount,
	)
}

func TestQuerySpotPriceRejectsInvalidDenom(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	seedSwapPool(
		t,
		f,
		1,
		612,
		"server/612/gold",
		"100000000",
		"10000000",
		"31622776",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.SpotPrice(
		f.ctx,
		&types.QuerySpotPriceRequest{
			PoolId:    1,
			BaseDenom: "server/999/fake",
		},
	)

	require.Error(t, err)
}

func TestQuerySpotPriceMissingPool(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.SpotPrice(
		f.ctx,
		&types.QuerySpotPriceRequest{
			PoolId:    999,
			BaseDenom: types.BaseDenom,
		},
	)

	require.Error(t, err)
}

func TestQuerySpotPriceRejectsInvalidReserve(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	require.NoError(
		t,
		f.keeper.Pool.Set(
			f.ctx,
			uint64(1),
			types.Pool{
				Id:           1,
				ServerId:     613,
				TokenDenom:   "server/613/gold",
				ReserveMuc:   "0",
				ReserveToken: "10000000",
				TotalShares:  "1",
			},
		),
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.SpotPrice(
		f.ctx,
		&types.QuerySpotPriceRequest{
			PoolId:    1,
			BaseDenom: types.BaseDenom,
		},
	)

	require.Error(t, err)
}

func TestQueryProtocolFeeExisting(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"5000",
		),
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.ProtocolFee(
		f.ctx,
		&types.QueryProtocolFeeRequest{
			Denom: types.BaseDenom,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		types.BaseDenom,
		res.Fee.Denom,
	)

	require.Equal(
		t,
		"5000",
		res.Fee.Amount,
	)
}

func TestQueryProtocolFeeMissingReturnsZero(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.ProtocolFee(
		f.ctx,
		&types.QueryProtocolFeeRequest{
			Denom: "server/620/gold",
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"server/620/gold",
		res.Fee.Denom,
	)

	require.Equal(
		t,
		"0",
		res.Fee.Amount,
	)
}

func TestQueryProtocolFeeRejectsEmptyDenom(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	_, err := qs.ProtocolFee(
		f.ctx,
		&types.QueryProtocolFeeRequest{
			Denom: "   ",
		},
	)

	require.Error(t, err)
}

func TestQueryProtocolFees(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"5000",
		),
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			"server/621/gold",
			"500",
		),
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.ProtocolFees(
		f.ctx,
		&types.QueryProtocolFeesRequest{},
	)
	require.NoError(t, err)

	require.Len(
		t,
		res.Fees,
		2,
	)

	fees := make(
		map[string]string,
	)

	for _, fee := range res.Fees {
		fees[fee.Denom] = fee.Amount
	}

	require.Equal(
		t,
		"5000",
		fees[types.BaseDenom],
	)

	require.Equal(
		t,
		"500",
		fees["server/621/gold"],
	)
}

func TestQueryProtocolFeesEmpty(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.ProtocolFees(
		f.ctx,
		&types.QueryProtocolFeesRequest{},
	)
	require.NoError(t, err)

	require.Empty(
		t,
		res.Fees,
	)
}

func TestQueryValidateStateValid(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.ValidateState(
		f.ctx,
		&types.QueryValidateStateRequest{},
	)
	require.NoError(t, err)

	require.True(
		t,
		res.Valid,
	)

	require.Equal(
		t,
		"swap state invariants passed",
		res.Message,
	)
}

func TestQueryValidateStateInvalid(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"1",
		),
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	res, err := qs.ValidateState(
		f.ctx,
		&types.QueryValidateStateRequest{},
	)
	require.NoError(t, err)

	require.False(
		t,
		res.Valid,
	)

	require.Contains(
		t,
		res.Message,
		"swap module undercollateralized",
	)
}

func TestWithdrawProtocolFeesPartial(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	authority, err := f.keeper.addressCodec.BytesToString(
		f.keeper.GetAuthority(),
	)
	require.NoError(t, err)

	recipient := swapTestAddress(
		t,
		f,
		90,
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"5000",
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	res, err := ms.WithdrawProtocolFees(
		f.ctx,
		&types.MsgWithdrawProtocolFees{
			Authority: authority,
			Denom:     types.BaseDenom,
			Amount:    "2000",
			Recipient: recipient,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		types.BaseDenom,
		res.Denom,
	)

	require.Equal(
		t,
		"2000",
		res.Amount,
	)

	require.Equal(
		t,
		recipient,
		res.Recipient,
	)

	require.Equal(
		t,
		"3000",
		res.RemainingAmount,
	)

	stored, err := f.keeper.ProtocolFees.Get(
		f.ctx,
		types.BaseDenom,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"3000",
		stored,
	)

	require.Equal(
		t,
		1,
		f.bankKeeper.moduleSendCalls,
	)

	require.Equal(
		t,
		types.ModuleName,
		f.bankKeeper.moduleSentModule,
	)

	require.Equal(
		t,
		sdk.NewCoins(
			sdk.NewInt64Coin(
				types.BaseDenom,
				2000,
			),
		),
		f.bankKeeper.moduleSentCoins,
	)
}

func TestWithdrawProtocolFeesTotalRemovesEntry(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	authority, err := f.keeper.addressCodec.BytesToString(
		f.keeper.GetAuthority(),
	)
	require.NoError(t, err)

	recipient := swapTestAddress(
		t,
		f,
		91,
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"5000",
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	res, err := ms.WithdrawProtocolFees(
		f.ctx,
		&types.MsgWithdrawProtocolFees{
			Authority: authority,
			Denom:     types.BaseDenom,
			Amount:    "5000",
			Recipient: recipient,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"0",
		res.RemainingAmount,
	)

	hasFee, err := f.keeper.ProtocolFees.Has(
		f.ctx,
		types.BaseDenom,
	)
	require.NoError(t, err)

	require.False(
		t,
		hasFee,
	)
}

func TestWithdrawProtocolFeesRejectsWrongAuthority(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	wrongAuthority := swapTestAddress(
		t,
		f,
		92,
	)

	recipient := swapTestAddress(
		t,
		f,
		93,
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"5000",
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.WithdrawProtocolFees(
		f.ctx,
		&types.MsgWithdrawProtocolFees{
			Authority: wrongAuthority,
			Denom:     types.BaseDenom,
			Amount:    "1000",
			Recipient: recipient,
		},
	)

	require.Error(t, err)

	stored, getErr := f.keeper.ProtocolFees.Get(
		f.ctx,
		types.BaseDenom,
	)
	require.NoError(t, getErr)

	require.Equal(
		t,
		"5000",
		stored,
	)

	require.Equal(
		t,
		0,
		f.bankKeeper.moduleSendCalls,
	)
}

func TestWithdrawProtocolFeesRejectsInvalidAuthority(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	recipient := swapTestAddress(
		t,
		f,
		94,
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err := ms.WithdrawProtocolFees(
		f.ctx,
		&types.MsgWithdrawProtocolFees{
			Authority: "invalid-address",
			Denom:     types.BaseDenom,
			Amount:    "1000",
			Recipient: recipient,
		},
	)

	require.Error(t, err)
}

func TestWithdrawProtocolFeesRejectsInvalidAmounts(
	t *testing.T,
) {
	testCases := []string{
		"0",
		"-1",
		"abc",
		"",
		"1.5",
	}

	for _, amount := range testCases {
		t.Run(
			amount,
			func(t *testing.T) {
				f := setupCreatePoolFixture(t)

				authority, err :=
					f.keeper.addressCodec.BytesToString(
						f.keeper.GetAuthority(),
					)
				require.NoError(t, err)

				recipient := swapTestAddress(
					t,
					f,
					95,
				)

				require.NoError(
					t,
					f.keeper.ProtocolFees.Set(
						f.ctx,
						types.BaseDenom,
						"5000",
					),
				)

				ms := NewMsgServerImpl(
					f.keeper,
				)

				_, err = ms.WithdrawProtocolFees(
					f.ctx,
					&types.MsgWithdrawProtocolFees{
						Authority: authority,
						Denom:     types.BaseDenom,
						Amount:    amount,
						Recipient: recipient,
					},
				)

				require.Error(t, err)

				stored, getErr :=
					f.keeper.ProtocolFees.Get(
						f.ctx,
						types.BaseDenom,
					)
				require.NoError(t, getErr)

				require.Equal(
					t,
					"5000",
					stored,
				)

				require.Equal(
					t,
					0,
					f.bankKeeper.moduleSendCalls,
				)
			},
		)
	}
}

func TestWithdrawProtocolFeesRejectsEmptyDenom(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	authority, err := f.keeper.addressCodec.BytesToString(
		f.keeper.GetAuthority(),
	)
	require.NoError(t, err)

	recipient := swapTestAddress(
		t,
		f,
		96,
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err = ms.WithdrawProtocolFees(
		f.ctx,
		&types.MsgWithdrawProtocolFees{
			Authority: authority,
			Denom:     "   ",
			Amount:    "1000",
			Recipient: recipient,
		},
	)

	require.Error(t, err)
}

func TestWithdrawProtocolFeesRejectsInvalidRecipient(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	authority, err := f.keeper.addressCodec.BytesToString(
		f.keeper.GetAuthority(),
	)
	require.NoError(t, err)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"5000",
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err = ms.WithdrawProtocolFees(
		f.ctx,
		&types.MsgWithdrawProtocolFees{
			Authority: authority,
			Denom:     types.BaseDenom,
			Amount:    "1000",
			Recipient: "invalid-recipient",
		},
	)

	require.Error(t, err)

	require.Equal(
		t,
		0,
		f.bankKeeper.moduleSendCalls,
	)
}

func TestWithdrawProtocolFeesRejectsMissingFees(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	authority, err := f.keeper.addressCodec.BytesToString(
		f.keeper.GetAuthority(),
	)
	require.NoError(t, err)

	recipient := swapTestAddress(
		t,
		f,
		97,
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err = ms.WithdrawProtocolFees(
		f.ctx,
		&types.MsgWithdrawProtocolFees{
			Authority: authority,
			Denom:     types.BaseDenom,
			Amount:    "1000",
			Recipient: recipient,
		},
	)

	require.Error(t, err)
	require.ErrorIs(
		t,
		err,
		types.ErrInsufficientProtocolFees,
	)

	require.Equal(
		t,
		0,
		f.bankKeeper.moduleSendCalls,
	)
}

func TestWithdrawProtocolFeesRejectsAmountAboveAccruedFees(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	authority, err := f.keeper.addressCodec.BytesToString(
		f.keeper.GetAuthority(),
	)
	require.NoError(t, err)

	recipient := swapTestAddress(
		t,
		f,
		98,
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"5000",
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err = ms.WithdrawProtocolFees(
		f.ctx,
		&types.MsgWithdrawProtocolFees{
			Authority: authority,
			Denom:     types.BaseDenom,
			Amount:    "5001",
			Recipient: recipient,
		},
	)

	require.Error(t, err)
	require.ErrorIs(
		t,
		err,
		types.ErrInsufficientProtocolFees,
	)

	stored, getErr := f.keeper.ProtocolFees.Get(
		f.ctx,
		types.BaseDenom,
	)
	require.NoError(t, getErr)

	require.Equal(
		t,
		"5000",
		stored,
	)

	require.Equal(
		t,
		0,
		f.bankKeeper.moduleSendCalls,
	)
}

func TestWithdrawProtocolFeesBankFailureDoesNotChangeAccounting(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	authority, err := f.keeper.addressCodec.BytesToString(
		f.keeper.GetAuthority(),
	)
	require.NoError(t, err)

	recipient := swapTestAddress(
		t,
		f,
		99,
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"5000",
		),
	)

	f.bankKeeper.moduleSendErr = errors.New(
		"bank transfer failed",
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	_, err = ms.WithdrawProtocolFees(
		f.ctx,
		&types.MsgWithdrawProtocolFees{
			Authority: authority,
			Denom:     types.BaseDenom,
			Amount:    "2000",
			Recipient: recipient,
		},
	)

	require.Error(t, err)

	stored, getErr := f.keeper.ProtocolFees.Get(
		f.ctx,
		types.BaseDenom,
	)
	require.NoError(t, getErr)

	require.Equal(
		t,
		"5000",
		stored,
	)

	require.Equal(
		t,
		1,
		f.bankKeeper.moduleSendCalls,
	)
}

func TestWithdrawProtocolFeesServerTokenDenom(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	const tokenDenom = "server/700/gold"

	authority, err := f.keeper.addressCodec.BytesToString(
		f.keeper.GetAuthority(),
	)
	require.NoError(t, err)

	recipient := swapTestAddress(
		t,
		f,
		100,
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			tokenDenom,
			"10000",
		),
	)

	ms := NewMsgServerImpl(
		f.keeper,
	)

	res, err := ms.WithdrawProtocolFees(
		f.ctx,
		&types.MsgWithdrawProtocolFees{
			Authority: authority,
			Denom:     tokenDenom,
			Amount:    "2500",
			Recipient: recipient,
		},
	)
	require.NoError(t, err)

	require.Equal(
		t,
		tokenDenom,
		res.Denom,
	)

	require.Equal(
		t,
		"2500",
		res.Amount,
	)

	require.Equal(
		t,
		"7500",
		res.RemainingAmount,
	)

	stored, err := f.keeper.ProtocolFees.Get(
		f.ctx,
		tokenDenom,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		"7500",
		stored,
	)

	require.Equal(
		t,
		sdk.NewCoins(
			sdk.NewInt64Coin(
				tokenDenom,
				2500,
			),
		),
		f.bankKeeper.moduleSentCoins,
	)
}

func TestQueryLiquidityPositionsByProviderPagination(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	provider := swapTestAddress(
		t,
		f,
		110,
	)

	seedSwapPool(
		t,
		f,
		1,
		710,
		"server/710/gold",
		"100000000",
		"10000000",
		"101",
	)

	seedSwapPool(
		t,
		f,
		2,
		711,
		"server/711/bone",
		"200000000",
		"20000000",
		"201",
	)

	seedLiquidityPosition(
		t,
		f,
		1,
		provider,
		"100",
	)

	seedLiquidityPosition(
		t,
		f,
		2,
		provider,
		"200",
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	first, err := qs.LiquidityPositionsByProvider(
		f.ctx,
		&types.QueryLiquidityPositionsByProviderRequest{
			Provider: provider,
			Pagination: &query.PageRequest{
				Limit:      1,
				CountTotal: true,
			},
		},
	)
	require.NoError(t, err)

	require.Len(
		t,
		first.Positions,
		1,
	)

	require.NotNil(
		t,
		first.Pagination,
	)

	require.Equal(
		t,
		uint64(2),
		first.Pagination.Total,
	)

	require.NotEmpty(
		t,
		first.Pagination.NextKey,
	)

	second, err := qs.LiquidityPositionsByProvider(
		f.ctx,
		&types.QueryLiquidityPositionsByProviderRequest{
			Provider: provider,
			Pagination: &query.PageRequest{
				Key:   first.Pagination.NextKey,
				Limit: 1,
			},
		},
	)
	require.NoError(t, err)

	require.Len(
		t,
		second.Positions,
		1,
	)

	require.NotEqual(
		t,
		first.Positions[0].PoolId,
		second.Positions[0].PoolId,
	)

	require.Equal(
		t,
		provider,
		first.Positions[0].Provider,
	)

	require.Equal(
		t,
		provider,
		second.Positions[0].Provider,
	)
}

func TestQueryProtocolFeesPagination(
	t *testing.T,
) {
	f := setupCreatePoolFixture(t)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			types.BaseDenom,
			"5000",
		),
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			"server/720/gold",
			"1000",
		),
	)

	require.NoError(
		t,
		f.keeper.ProtocolFees.Set(
			f.ctx,
			"server/721/bone",
			"2000",
		),
	)

	qs := NewQueryServerImpl(
		f.keeper,
	)

	first, err := qs.ProtocolFees(
		f.ctx,
		&types.QueryProtocolFeesRequest{
			Pagination: &query.PageRequest{
				Limit:      1,
				CountTotal: true,
			},
		},
	)
	require.NoError(t, err)

	require.Len(
		t,
		first.Fees,
		1,
	)

	require.NotNil(
		t,
		first.Pagination,
	)

	require.Equal(
		t,
		uint64(3),
		first.Pagination.Total,
	)

	require.NotEmpty(
		t,
		first.Pagination.NextKey,
	)

	second, err := qs.ProtocolFees(
		f.ctx,
		&types.QueryProtocolFeesRequest{
			Pagination: &query.PageRequest{
				Key:   first.Pagination.NextKey,
				Limit: 1,
			},
		},
	)
	require.NoError(t, err)

	require.Len(
		t,
		second.Fees,
		1,
	)

	require.NotEqual(
		t,
		first.Fees[0].Denom,
		second.Fees[0].Denom,
	)
}
