package app

import (
	"fmt"

	dbm "github.com/cosmos/cosmos-db"

	"cosmossdk.io/log/v2"
	"github.com/cosmos/cosmos-sdk/baseapp"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

// staleStoreBatch is the number of keys removed per database write.
const staleStoreBatch = 50_000

// addedStoresLoader mounts new stores at upgradeHeight like
// upgradetypes.UpgradeStoreLoader, but first removes data left on disk by a
// former store of the same name.
//
// mainnet genesis had an SDK nft store. rewards-v0.8.0 dropped it without
// mounting its key, so nodes that lived through that upgrade still hold its old
// versions and cannot add a new store under that name. That data is not part of
// the committed state, so removing it does not change the app hash: nodes with
// and without the leftovers reach the same state.
func addedStoresLoader(logger log.Logger, db dbm.DB, upgradeHeight int64, added ...string) baseapp.StoreLoader {
	load := upgradetypes.UpgradeStoreLoader(upgradeHeight, &storetypes.StoreUpgrades{Added: added})

	return func(ms storetypes.CommitMultiStore) error {
		version := ms.LastCommitID().Version
		if version > 0 && version+1 == upgradeHeight {
			committed, err := committedStores(ms, version)
			if err != nil {
				return err
			}
			for _, name := range added {
				if committed[name] {
					return fmt.Errorf("store %s is already committed at version %d", name, version)
				}
				removed, err := removeStoreData(db, name)
				if err != nil {
					return fmt.Errorf("failed to remove stale data of store %s: %w", name, err)
				}
				if removed > 0 {
					logger.Info("removed stale data of a former store", "store", name, "keys", removed)
				}
			}
		}
		return load(ms)
	}
}

// committedStores returns the names of the stores in the commit of a version.
func committedStores(ms storetypes.CommitMultiStore, version int64) (map[string]bool, error) {
	reader, ok := ms.(interface {
		GetCommitInfo(int64) (*storetypes.CommitInfo, error)
	})
	if !ok {
		return nil, fmt.Errorf("multistore %T does not expose its commit info", ms)
	}
	info, err := reader.GetCommitInfo(version)
	if err != nil {
		return nil, err
	}
	names := make(map[string]bool, len(info.StoreInfos))
	for _, store := range info.StoreInfos {
		names[store.Name] = true
	}
	return names, nil
}

// removeStoreData deletes every key of a store from the application database.
func removeStoreData(db dbm.DB, name string) (int, error) {
	prefix := []byte("s/k:" + name + "/")
	end := storetypes.PrefixEndBytes(prefix)
	total := 0
	for {
		keys, err := firstKeys(db, prefix, end, staleStoreBatch)
		if err != nil || len(keys) == 0 {
			return total, err
		}
		if err := deleteKeys(db, keys); err != nil {
			return total, err
		}
		total += len(keys)
	}
}

func firstKeys(db dbm.DB, start, end []byte, limit int) ([][]byte, error) {
	itr, err := db.Iterator(start, end)
	if err != nil {
		return nil, err
	}
	defer itr.Close()

	var keys [][]byte
	for ; itr.Valid() && len(keys) < limit; itr.Next() {
		keys = append(keys, append([]byte(nil), itr.Key()...))
	}
	return keys, itr.Error()
}

func deleteKeys(db dbm.DB, keys [][]byte) error {
	batch := db.NewBatch()
	defer batch.Close()

	for _, key := range keys {
		if err := batch.Delete(key); err != nil {
			return err
		}
	}
	return batch.WriteSync()
}
