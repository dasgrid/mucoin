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
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/feegrant"
	"github.com/stretchr/testify/require"

	mucoinmoduletypes "mucoin/x/mucoin/types"
	nftmoduletypes "mucoin/x/nft/types"
	servertokenmoduletypes "mucoin/x/servertoken/types"
)

// TestUpgradeV0110 runs the handler over the module versions of v0.10.0.
func TestUpgradeV0110(t *testing.T) {
	db := dbm.NewMemDB()
	t.Cleanup(func() { require.NoError(t, db.Close()) })

	appOptions := make(simtestutil.AppOptionsMap)
	appOptions[flags.FlagHome] = t.TempDir()
	testApp := New(log.NewNopLogger(), db, true, appOptions, baseapp.SetChainID("mucoin-upgrade-test"))
	ctx := testApp.NewContextLegacy(true, cmtproto.Header{Height: 1, Time: time.Unix(1, 0)})

	issuer, err := testApp.AuthKeeper.AddressCodec().BytesToString(authtypes.NewModuleAddress("issuer"))
	require.NoError(t, err)
	require.NoError(t, testApp.MucoinKeeper.Params.Set(ctx, mucoinmoduletypes.Params{RewardIssuer: issuer}))
	require.NoError(t, testApp.MucoinKeeper.RewardSeq.Set(ctx, 10778))

	fromVM := testApp.ModuleManager.GetVersionMap()
	require.Equal(t, uint64(3), fromVM[feegrant.ModuleName])
	require.Equal(t, uint64(2), fromVM[mucoinmoduletypes.ModuleName])
	fromVM[feegrant.ModuleName] = 2
	fromVM[mucoinmoduletypes.ModuleName] = 1
	delete(fromVM, nftmoduletypes.ModuleName)

	require.True(t, testApp.UpgradeKeeper.HasHandler(UpgradeName))
	updatedVM, err := testApp.ModuleManager.RunMigrations(ctx, testApp.Configurator(), fromVM)
	require.NoError(t, err)
	require.Equal(t, uint64(3), updatedVM[feegrant.ModuleName])
	require.Equal(t, uint64(2), updatedVM[mucoinmoduletypes.ModuleName])

	// The new module starts empty with its default parameters.
	require.Equal(t, uint64(1), updatedVM[nftmoduletypes.ModuleName])
	nftParams, err := testApp.NftKeeper.Params.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, nftmoduletypes.DefaultParams(), nftParams)

	params, err := testApp.MucoinKeeper.Params.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, mucoinmoduletypes.NewParams(issuer), params)

	// Existing state is untouched and token rewards start empty.
	next, err := testApp.MucoinKeeper.RewardSeq.Peek(ctx)
	require.NoError(t, err)
	require.Equal(t, uint64(10778), next)
	count, err := testApp.ServerTokenKeeper.TokenRewardSeq.Peek(ctx)
	require.NoError(t, err)
	require.Zero(t, count)
	require.Contains(t, updatedVM, servertokenmoduletypes.ModuleName)
}
