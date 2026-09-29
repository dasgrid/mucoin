package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"cosmossdk.io/log/v2"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/server"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"github.com/spf13/viper"

	"mucoin/app"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <home>\n", os.Args[0])
		os.Exit(1)
	}

	home := os.Args[1]
	dataDir := filepath.Join(home, "data")

	const upgradeHeight int64 = 544716

	fmt.Println("=== MuCoin v0.55 migration lab ===")
	fmt.Println("home:", home)

	// Reproduce the real software-upgrade restart.
	//
	// The real node has upgrade-info.json on disk before the new binary starts.
	// app.New() reads this file and installs UpgradeStoreLoader, allowing the
	// new "server" KV store to be created before RunMigrations calls
	// InitGenesis for the newly added module.
	plan := upgradetypes.Plan{
		Name:   app.UpgradeName,
		Height: upgradeHeight,
	}

	upgradeInfoPath := filepath.Join(dataDir, "upgrade-info.json")

	upgradeInfoJSON, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		panic(err)
	}

	upgradeInfoJSON = append(upgradeInfoJSON, '\n')

	if err := os.WriteFile(
		upgradeInfoPath,
		upgradeInfoJSON,
		0600,
	); err != nil {
		panic(err)
	}

	fmt.Println("prepared upgrade-info:", upgradeInfoPath)
	fmt.Printf(
		"upgrade plan: %s at height %d\n",
		plan.Name,
		plan.Height,
	)

	db, err := dbm.NewDB(
		"application",
		dbm.GoLevelDBBackend,
		dataDir,
	)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	appOpts := viper.New()
	appOpts.Set(flags.FlagHome, home)
	appOpts.Set("pruning", "everything")
	appOpts.Set("pruning-keep-recent", "0")
	appOpts.Set("pruning-interval", "0")
	appOpts.Set("db_backend", "goleveldb")
	appOpts.Set("app-db-backend", "goleveldb")
	appOpts.Set("minimum-gas-prices", "0.0025umuc")
	appOpts.Set("state-sync.snapshot-interval", 0)
	appOpts.Set("state-sync.snapshot-keep-recent", 2)
	appOpts.Set("mempool.max-txs", -1)

	baseAppOptions := server.DefaultBaseappOptions(appOpts)

	mApp := app.New(
		log.NewNopLogger(),
		db,
		true,
		appOpts,
		baseAppOptions...,
	)

	lastHeight := mApp.LastBlockHeight()

	fmt.Println("loaded height:", lastHeight)

	if lastHeight != upgradeHeight-1 {
		panic(fmt.Sprintf(
			"unexpected height: got %d expected %d",
			lastHeight,
			upgradeHeight-1,
		))
	}

	ctx := mApp.NewNextBlockContext(
		cmtproto.Header{
			Height: upgradeHeight,
		},
	)

	beforeVM, err := mApp.UpgradeKeeper.GetModuleVersionMap(ctx)
	if err != nil {
		panic(err)
	}

	beforeJSON, _ := json.MarshalIndent(beforeVM, "", "  ")
	fmt.Println("=== module versions BEFORE ===")
	fmt.Println(string(beforeJSON))

	if _, existed := beforeVM["server"]; existed {
		panic("server unexpectedly existed in pre-upgrade version map")
	}

	if !mApp.UpgradeKeeper.HasHandler(plan.Name) {
		panic("upgrade handler is not registered")
	}

	fmt.Println("applying upgrade:", plan.Name)

	if err := mApp.UpgradeKeeper.ApplyUpgrade(ctx, plan); err != nil {
		panic(err)
	}

	afterVM, err := mApp.UpgradeKeeper.GetModuleVersionMap(ctx)
	if err != nil {
		panic(err)
	}

	afterJSON, _ := json.MarshalIndent(afterVM, "", "  ")

	fmt.Println("=== module versions AFTER ===")
	fmt.Println(string(afterJSON))

	fmt.Printf(
		"auth: %d -> %d\n",
		beforeVM["auth"],
		afterVM["auth"],
	)

	fmt.Printf(
		"staking: %d -> %d\n",
		beforeVM["staking"],
		afterVM["staking"],
	)

	fmt.Printf(
		"server: %d -> %d\n",
		beforeVM["server"],
		afterVM["server"],
	)

	if afterVM["auth"] != 7 {
		panic(fmt.Sprintf(
			"auth migration failed: got %d expected 7",
			afterVM["auth"],
		))
	}

	if afterVM["staking"] != 6 {
		panic(fmt.Sprintf(
			"staking migration failed: got %d expected 6",
			afterVM["staking"],
		))
	}

	if afterVM["server"] != 1 {
		panic(fmt.Sprintf(
			"server initialization failed: got version %d expected 1",
			afterVM["server"],
		))
	}

	serverParams, err := mApp.ServerKeeper.Params.Get(ctx)
	if err != nil {
		panic(fmt.Errorf(
			"failed to read server params after migration: %w",
			err,
		))
	}

	fmt.Printf(
		"server registration_fee: %d umuc\n",
		serverParams.RegistrationFee,
	)

	if serverParams.RegistrationFee != 100000000 {
		panic(fmt.Sprintf(
			"unexpected server registration fee: got %d expected 100000000",
			serverParams.RegistrationFee,
		))
	}

	fmt.Printf(
		"server admin_authority: %q\n",
		serverParams.AdminAuthority,
	)

	if serverParams.AdminAuthority != "" {
		panic(fmt.Sprintf(
			"unexpected server admin authority: got %q expected empty",
			serverParams.AdminAuthority,
		))
	}

	serverCount, err := mApp.ServerKeeper.ServerSeq.Peek(ctx)
	if err != nil {
		panic(fmt.Errorf(
			"failed to read server sequence after migration: %w",
			err,
		))
	}

	fmt.Printf("server count: %d\n", serverCount)

	if serverCount != 1 {
		panic(fmt.Sprintf(
			"unexpected server count: got %d expected 1",
			serverCount,
		))
	}

	authParams := mApp.AuthKeeper.GetParams(ctx)

	stakingParams, err := mApp.StakingKeeper.GetParams(ctx)
	if err != nil {
		panic(err)
	}

	fmt.Printf(
		"auth sig_verify_cost_mldsa65: %d\n",
		authParams.SigVerifyCostMlDsa65,
	)

	fmt.Printf(
		"staking key_rotation_fee: %s\n",
		stakingParams.KeyRotationFee.String(),
	)

	if authParams.SigVerifyCostMlDsa65 != 750 {
		panic(fmt.Sprintf(
			"unexpected ML-DSA-65 cost: got %d expected 750",
			authParams.SigVerifyCostMlDsa65,
		))
	}

	if stakingParams.KeyRotationFee.Denom != stakingParams.BondDenom {
		panic(fmt.Sprintf(
			"unexpected key rotation fee denom: got %s expected %s",
			stakingParams.KeyRotationFee.Denom,
			stakingParams.BondDenom,
		))
	}

	if stakingParams.KeyRotationFee.Amount.String() != "1000000" {
		panic(fmt.Sprintf(
			"unexpected key rotation fee amount: got %s expected 1000000",
			stakingParams.KeyRotationFee.Amount.String(),
		))
	}

	fmt.Println(
		"module migrations completed; flushing finalize state...",
	)

	mApp.SimWriteState()

	fmt.Println(
		"finalize state flushed; committing state...",
	)

	commitResp, err := mApp.Commit()
	if err != nil {
		panic(err)
	}

	fmt.Printf("commit response: %+v\n", commitResp)
	fmt.Println(
		"height after commit:",
		mApp.LastBlockHeight(),
	)

	fmt.Println("SUCCESS: migration committed to disk")
}
