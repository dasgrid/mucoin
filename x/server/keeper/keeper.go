package keeper

import (
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"

	"mucoin/x/server/types"
)

type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec
	bankKeeper   types.BankKeeper
	authority    []byte

	Schema         collections.Schema
	Params         collections.Item[types.Params]
	ServerSeq      collections.Sequence
	Server         collections.Map[uint64, types.Server]
	ServerByName   collections.Map[string, uint64]
	ServerByOwner  collections.KeySet[collections.Pair[string, uint64]]
	ServerByStatus collections.KeySet[collections.Pair[string, uint64]]
}

func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	bankKeeper types.BankKeeper,
	authority []byte,
) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}

	sb := collections.NewSchemaBuilder(storeService)

	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		bankKeeper:   bankKeeper,
		authority:    authority,

		Params: collections.NewItem(
			sb,
			types.ParamsKey,
			"params",
			codec.CollValue[types.Params](cdc),
		),

		Server: collections.NewMap(
			sb,
			types.ServerKey,
			"server",
			collections.Uint64Key,
			codec.CollValue[types.Server](cdc),
		),

		ServerSeq: collections.NewSequence(
			sb,
			types.ServerCountKey,
			"serverSequence",
		),

		ServerByName: collections.NewMap(
			sb,
			types.ServerByNameKey,
			"serverByName",
			collections.StringKey,
			collections.Uint64Value,
		),

		ServerByOwner: collections.NewKeySet(
			sb,
			types.ServerByOwnerKey,
			"serverByOwner",
			collections.PairKeyCodec(
				collections.StringKey,
				collections.Uint64Key,
			),
		),

		ServerByStatus: collections.NewKeySet(
			sb,
			types.ServerByStatusKey,
			"serverByStatus",
			collections.PairKeyCodec(
				collections.StringKey,
				collections.Uint64Key,
			),
		),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}

	k.Schema = schema

	return k
}

// GetAuthority returns the module authority.
func (k Keeper) GetAuthority() []byte {
	return k.authority
}
