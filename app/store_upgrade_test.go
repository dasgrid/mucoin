package app

import (
	"testing"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/stretchr/testify/require"

	"cosmossdk.io/log/v2"
	"github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

func storeWith(db dbm.DB, names ...string) (*rootmulti.Store, map[string]*storetypes.KVStoreKey) {
	ms := rootmulti.NewStore(db, log.NewNopLogger())
	keys := map[string]*storetypes.KVStoreKey{}
	for _, name := range names {
		keys[name] = storetypes.NewKVStoreKey(name)
		ms.MountStoreWithDB(keys[name], storetypes.StoreTypeIAVL, nil)
	}
	return ms, keys
}

// databaseAt returns a database at version 6 that dropped "nft" after version 3.
func databaseAt(t *testing.T, legacy bool, pruneTo int64) dbm.DB {
	t.Helper()
	db := dbm.NewMemDB()
	names := []string{"bank", "nftx"}
	if legacy {
		names = append(names, "nft")
	}
	ms, keys := storeWith(db, names...)
	require.NoError(t, ms.LoadLatestVersion())
	for i := byte(1); i <= 3; i++ {
		ms.GetKVStore(keys["bank"]).Set([]byte("k"), []byte{i})
		ms.GetKVStore(keys["nftx"]).Set([]byte("k"), []byte{i})
		if legacy {
			ms.GetKVStore(keys["nft"]).Set([]byte{i}, []byte("old"))
		}
		ms.Commit()
	}
	if pruneTo > 0 {
		require.NoError(t, ms.PruneStores(pruneTo))
	}
	ms, keys = storeWith(db, "bank", "nftx")
	require.NoError(t, ms.LoadLatestVersion())
	for i := byte(4); i <= 6; i++ {
		ms.GetKVStore(keys["bank"]).Set([]byte("k"), []byte{i})
		ms.Commit()
	}
	return db
}

func upgradeAt7(t *testing.T, db dbm.DB) (*rootmulti.Store, map[string]*storetypes.KVStoreKey) {
	t.Helper()
	ms, keys := storeWith(db, "bank", "nftx", "nft")
	require.NoError(t, addedStoresLoader(log.NewNopLogger(), db, 7, "nft")(ms))
	return ms, keys
}

func TestAddedStoresLoaderRemovesLeftovers(t *testing.T) {
	commit := func(db dbm.DB) []byte {
		ms, keys := upgradeAt7(t, db)
		require.Nil(t, ms.GetKVStore(keys["nft"]).Get([]byte{1}))
		require.Equal(t, []byte{6}, ms.GetKVStore(keys["bank"]).Get([]byte("k")))
		require.Equal(t, []byte{3}, ms.GetKVStore(keys["nftx"]).Get([]byte("k")))
		ms.GetKVStore(keys["nft"]).Set([]byte("new"), []byte("value"))
		return ms.Commit().Hash
	}
	clean := commit(databaseAt(t, false, 0))

	for name, pruneTo := range map[string]int64{"from version 1": 0, "pruned": 2} {
		t.Run(name, func(t *testing.T) {
			// The SDK loader alone reproduces the mainnet failure.
			broken, _ := storeWith(databaseAt(t, true, pruneTo), "bank", "nftx", "nft")
			err := upgradetypes.UpgradeStoreLoader(7, &storetypes.StoreUpgrades{Added: []string{"nft"}})(broken)
			require.ErrorContains(t, err, "but found earlier version")

			// Same app hash as a node that never had the old store.
			db := databaseAt(t, true, pruneTo)
			require.Equal(t, clean, commit(db))

			// A restart after the upgrade keeps the new store.
			ms, keys := upgradeAt7(t, db)
			require.Equal(t, int64(7), ms.LastCommitID().Version)
			require.Equal(t, []byte("value"), ms.GetKVStore(keys["nft"]).Get([]byte("new")))
		})
	}
}

func TestAddedStoresLoaderKeepsCommittedStore(t *testing.T) {
	db := databaseAt(t, false, 0)
	ms, _ := storeWith(db, "bank", "nftx")
	require.ErrorContains(t, addedStoresLoader(log.NewNopLogger(), db, 7, "nftx")(ms), "already committed")
}

func TestRemoveStoreDataInBatches(t *testing.T) {
	db := dbm.NewMemDB()
	for i := 0; i < staleStoreBatch+10; i++ {
		require.NoError(t, db.Set([]byte("s/k:nft/"+string(rune(i/256+300))+string(rune(i%256+300))), []byte{1}))
	}
	require.NoError(t, db.Set([]byte("s/k:nftx/a"), []byte{1}))
	removed, err := removeStoreData(db, "nft")
	require.NoError(t, err)
	require.Equal(t, staleStoreBatch+10, removed)
	ok, err := db.Has([]byte("s/k:nftx/a"))
	require.NoError(t, err)
	require.True(t, ok)
}
