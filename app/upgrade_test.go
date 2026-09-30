package app

import (
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/flags"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	"github.com/stretchr/testify/require"

	servermoduletypes "mucoin/x/server/types"
	servertokenmoduletypes "mucoin/x/servertoken/types"
	swapmoduletypes "mucoin/x/swap/types"
)

func TestUpgradeInitializesServerTokenAndSwapModules(t *testing.T) {
	db := dbm.NewMemDB()

	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	appOptions := make(simtestutil.AppOptionsMap)
	appOptions[flags.FlagHome] = t.TempDir()

	testApp := New(
		log.NewNopLogger(),
		db,
		true,
		appOptions,
		baseapp.SetChainID("mucoin-upgrade-test"),
	)

	ctx := testApp.NewContextLegacy(
		true,
		cmtproto.Header{
			Height: 1,
			Time:   time.Unix(1, 0),
		},
	)

	// Reproduce the current mainnet x/server state:
	// the module already exists and contains no servers,
	// but its next server ID is historically stored as 0.
	require.NoError(
		t,
		testApp.ServerKeeper.Params.Set(
			ctx,
			servermoduletypes.DefaultParams(),
		),
	)

	require.NoError(
		t,
		testApp.ServerKeeper.ServerSeq.Set(ctx, 0),
	)

	serverSeqBefore, err := testApp.ServerKeeper.ServerSeq.Peek(ctx)
	require.NoError(t, err)
	require.Equal(t, uint64(0), serverSeqBefore)

	serverGenesisBefore, err := testApp.ServerKeeper.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Empty(t, serverGenesisBefore.ServerList)
	require.Equal(t, uint64(0), serverGenesisBefore.ServerCount)

	fromVM := testApp.ModuleManager.GetVersionMap()

	// Mainnet already has x/server.
	serverVersionBefore, ok := fromVM[servermoduletypes.ModuleName]
	require.True(t, ok)

	// x/servertoken and x/swap are both new in server-token-swap-v1.
	delete(fromVM, servertokenmoduletypes.ModuleName)
	delete(fromVM, swapmoduletypes.ModuleName)

	require.NotContains(
		t,
		fromVM,
		servertokenmoduletypes.ModuleName,
	)

	require.NotContains(
		t,
		fromVM,
		swapmoduletypes.ModuleName,
	)

	updatedVM, err := testApp.runServerTokenSwapUpgrade(
		ctx,
		fromVM,
	)
	require.NoError(t, err)

	// x/server remains at its existing consensus version.
	serverVersionAfter, ok := updatedVM[servermoduletypes.ModuleName]
	require.True(t, ok)
	require.Equal(
		t,
		serverVersionBefore,
		serverVersionAfter,
	)

	// Both new modules initialize at version 1.
	serverTokenVersion, ok := updatedVM[servertokenmoduletypes.ModuleName]
	require.True(t, ok)
	require.Equal(t, uint64(1), serverTokenVersion)

	swapVersion, ok := updatedVM[swapmoduletypes.ModuleName]
	require.True(t, ok)
	require.Equal(t, uint64(1), swapVersion)

	// The historical empty x/server state is normalized.
	serverSeqAfter, err := testApp.ServerKeeper.ServerSeq.Peek(ctx)
	require.NoError(t, err)
	require.Equal(t, uint64(1), serverSeqAfter)

	serverGenesisAfter, err := testApp.ServerKeeper.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Empty(t, serverGenesisAfter.ServerList)
	require.Equal(t, uint64(1), serverGenesisAfter.ServerCount)

	// ServerToken must be initialized with its expected defaults.
	serverTokenParams, err := testApp.ServerTokenKeeper.Params.Get(ctx)
	require.NoError(t, err)

	require.Equal(
		t,
		servertokenmoduletypes.DefaultMaxDecimals,
		serverTokenParams.MaxDecimals,
	)

	require.Equal(
		t,
		"0",
		serverTokenParams.TokenCreationFee,
	)

	serverTokenGenesis, err := testApp.ServerTokenKeeper.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Empty(t, serverTokenGenesis.TokenList)

	// Swap must also be initialized.
	swapParams, err := testApp.SwapKeeper.Params.Get(ctx)
	require.NoError(t, err)

	require.Equal(
		t,
		swapmoduletypes.DefaultSwapFeeBps,
		swapParams.SwapFeeBps,
	)

	require.Equal(
		t,
		swapmoduletypes.DefaultProtocolFeeBps,
		swapParams.ProtocolFeeBps,
	)
}

func TestUpgradeRejectsZeroServerSequenceWhenServersExist(t *testing.T) {
	db := dbm.NewMemDB()

	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	appOptions := make(simtestutil.AppOptionsMap)
	appOptions[flags.FlagHome] = t.TempDir()

	testApp := New(
		log.NewNopLogger(),
		db,
		true,
		appOptions,
		baseapp.SetChainID("mucoin-upgrade-test"),
	)

	ctx := testApp.NewContextLegacy(
		true,
		cmtproto.Header{
			Height: 1,
			Time:   time.Unix(1, 0),
		},
	)

	require.NoError(
		t,
		testApp.ServerKeeper.ServerSeq.Set(ctx, 0),
	)

	// Construct an intentionally inconsistent state.
	require.NoError(
		t,
		testApp.ServerKeeper.Server.Set(
			ctx,
			1,
			servermoduletypes.Server{
				Id:   1,
				Name: "InvalidHistoricalServer",
			},
		),
	)

	fromVM := testApp.ModuleManager.GetVersionMap()

	delete(fromVM, servertokenmoduletypes.ModuleName)
	delete(fromVM, swapmoduletypes.ModuleName)

	_, err := testApp.runServerTokenSwapUpgrade(
		ctx,
		fromVM,
	)

	require.Error(t, err)
	require.ErrorContains(
		t,
		err,
		"server sequence is 0 while servers already exist",
	)

	// A rejected state must not be silently modified.
	serverSeq, seqErr := testApp.ServerKeeper.ServerSeq.Peek(ctx)
	require.NoError(t, seqErr)
	require.Equal(t, uint64(0), serverSeq)
}
