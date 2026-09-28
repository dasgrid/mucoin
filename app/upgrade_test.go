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
)

func TestUpgradeInitializesServerTokenModule(t *testing.T) {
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

	fromVM := testApp.ModuleManager.GetVersionMap()

	// Mainnet already has x/server.
	serverVersionBefore, ok := fromVM[servermoduletypes.ModuleName]
	require.True(t, ok)

	// x/servertoken is the new module introduced by this upgrade.
	delete(fromVM, servertokenmoduletypes.ModuleName)

	require.NotContains(
		t,
		fromVM,
		servertokenmoduletypes.ModuleName,
	)

	updatedVM, err := testApp.ModuleManager.RunMigrations(
		ctx,
		testApp.Configurator(),
		fromVM,
	)
	require.NoError(t, err)

	serverVersionAfter, ok := updatedVM[servermoduletypes.ModuleName]
	require.True(t, ok)
	require.Equal(
		t,
		serverVersionBefore,
		serverVersionAfter,
	)

	serverTokenVersion, ok := updatedVM[servertokenmoduletypes.ModuleName]
	require.True(t, ok)
	require.Equal(t, uint64(1), serverTokenVersion)

	params, err := testApp.ServerTokenKeeper.Params.Get(ctx)
	require.NoError(t, err)

	require.Equal(
		t,
		servertokenmoduletypes.DefaultMaxDecimals,
		params.MaxDecimals,
	)

	require.Equal(
		t,
		"0",
		params.TokenCreationFee,
	)

	genesis, err := testApp.ServerTokenKeeper.ExportGenesis(ctx)
	require.NoError(t, err)

	require.Empty(
		t,
		genesis.TokenList,
	)
}
