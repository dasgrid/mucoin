package keeper

import (
	"context"
	"testing"

	"cosmossdk.io/collections"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"

	"mucoin/x/swap/types"
)

type swapKeeperFixture struct {
	ctx    context.Context
	keeper Keeper
}

func setupSwapKeeperFixture(
	t *testing.T,
) swapKeeperFixture {
	t.Helper()

	encCfg := moduletestutil.MakeTestEncodingConfig()

	addressCodec := addresscodec.NewBech32Codec(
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

	authority := authtypes.NewModuleAddress(
		types.GovModuleName,
	)

	k := NewKeeper(
		storeService,
		encCfg.Codec,
		addressCodec,
		nil,
		nil,
		nil,
		authority,
	)

	return swapKeeperFixture{
		ctx:    ctx,
		keeper: k,
	}
}

func TestInitGenesisBuildsSwapIndexes(
	t *testing.T,
) {
	f := setupSwapKeeperFixture(t)

	genesis := types.GenesisState{
		Params:  types.DefaultParams(),
		PoolSeq: 2,
		PoolList: []types.Pool{
			{
				Id:            1,
				ServerId:      10,
				TokenDenom:    "server/10/gold",
				ReserveMuc:    "100000000",
				ReserveToken:  "10000000",
				TotalShares:   "31622776",
				CreatedHeight: 100,
			},
			{
				Id:            2,
				ServerId:      20,
				TokenDenom:    "server/20/lem",
				ReserveMuc:    "200000000",
				ReserveToken:  "40000000",
				TotalShares:   "89442719",
				CreatedHeight: 200,
			},
		},
		LiquidityPositionList: []types.LiquidityPosition{
			{
				PoolId:   1,
				Provider: "muc1testprovider",
				Shares:   "31622776",
			},
		},
		ProtocolFeeList: []types.ProtocolFee{
			{
				Denom:  types.BaseDenom,
				Amount: "5000",
			},
			{
				Denom:  "server/10/gold",
				Amount: "123",
			},
		},
	}

	err := f.keeper.InitGenesis(
		f.ctx,
		genesis,
	)
	require.NoError(t, err)

	pool1, err := f.keeper.Pool.Get(
		f.ctx,
		1,
	)
	require.NoError(t, err)
	require.Equal(t, uint64(10), pool1.ServerId)

	poolID, err := f.keeper.PoolByServer.Get(
		f.ctx,
		10,
	)
	require.NoError(t, err)
	require.Equal(t, uint64(1), poolID)

	poolID, err = f.keeper.PoolByDenom.Get(
		f.ctx,
		"server/10/gold",
	)
	require.NoError(t, err)
	require.Equal(t, uint64(1), poolID)

	poolID, err = f.keeper.PoolByServer.Get(
		f.ctx,
		20,
	)
	require.NoError(t, err)
	require.Equal(t, uint64(2), poolID)

	poolID, err = f.keeper.PoolByDenom.Get(
		f.ctx,
		"server/20/lem",
	)
	require.NoError(t, err)
	require.Equal(t, uint64(2), poolID)

	shares, err := f.keeper.LiquidityPosition.Get(
		f.ctx,
		collections.Join(
			uint64(1),
			"muc1testprovider",
		),
	)
	require.NoError(t, err)
	require.Equal(t, "31622776", shares)

	fee, err := f.keeper.ProtocolFees.Get(
		f.ctx,
		types.BaseDenom,
	)
	require.NoError(t, err)
	require.Equal(t, "5000", fee)

	fee, err = f.keeper.ProtocolFees.Get(
		f.ctx,
		"server/10/gold",
	)
	require.NoError(t, err)
	require.Equal(t, "123", fee)
}

func TestGenesisRoundTrip(
	t *testing.T,
) {
	f := setupSwapKeeperFixture(t)

	genesis := types.GenesisState{
		Params: types.NewParams(
			25,
			4,
		),
		PoolSeq: 1,
		PoolList: []types.Pool{
			{
				Id:            1,
				ServerId:      77,
				TokenDenom:    "server/77/dragon",
				ReserveMuc:    "123456789",
				ReserveToken:  "987654321",
				TotalShares:   "349188532",
				CreatedHeight: 999,
			},
		},
		LiquidityPositionList: []types.LiquidityPosition{
			{
				PoolId:   1,
				Provider: "muc1providerone",
				Shares:   "200000000",
			},
			{
				PoolId:   1,
				Provider: "muc1providertwo",
				Shares:   "149188532",
			},
		},
		ProtocolFeeList: []types.ProtocolFee{
			{
				Denom:  types.BaseDenom,
				Amount: "555",
			},
		},
	}

	err := f.keeper.InitGenesis(
		f.ctx,
		genesis,
	)
	require.NoError(t, err)

	exported, err := f.keeper.ExportGenesis(
		f.ctx,
	)
	require.NoError(t, err)

	require.Equal(
		t,
		genesis.Params,
		exported.Params,
	)

	require.Equal(
		t,
		genesis.PoolSeq,
		exported.PoolSeq,
	)

	require.ElementsMatch(
		t,
		genesis.PoolList,
		exported.PoolList,
	)

	require.ElementsMatch(
		t,
		genesis.LiquidityPositionList,
		exported.LiquidityPositionList,
	)

	require.ElementsMatch(
		t,
		genesis.ProtocolFeeList,
		exported.ProtocolFeeList,
	)
}

func TestDefaultGenesisInitializesEmptySwapState(
	t *testing.T,
) {
	f := setupSwapKeeperFixture(t)

	err := f.keeper.InitGenesis(
		f.ctx,
		*types.DefaultGenesis(),
	)
	require.NoError(t, err)

	params, err := f.keeper.Params.Get(
		f.ctx,
	)
	require.NoError(t, err)
	require.Equal(
		t,
		types.DefaultParams(),
		params,
	)

	poolSeq, err := f.keeper.PoolSeq.Get(
		f.ctx,
	)
	require.NoError(t, err)
	require.Equal(
		t,
		uint64(0),
		poolSeq,
	)

	exported, err := f.keeper.ExportGenesis(
		f.ctx,
	)
	require.NoError(t, err)

	require.Empty(
		t,
		exported.PoolList,
	)

	require.Empty(
		t,
		exported.LiquidityPositionList,
	)

	require.Empty(
		t,
		exported.ProtocolFeeList,
	)
}
