package keeper

import (
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"

	"mucoin/x/servertoken/types"
)

type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec

	bankKeeper   types.BankKeeper
	serverKeeper types.ServerKeeper

	authority []byte

	Schema       collections.Schema
	Params       collections.Item[types.Params]
	ServerToken  collections.Map[uint64, types.ServerToken]
	TokenByDenom collections.Map[string, uint64]
	TokenByAdmin collections.KeySet[collections.Pair[string, uint64]]
}

func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	bankKeeper types.BankKeeper,
	serverKeeper types.ServerKeeper,
	authority []byte,
) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf(
			"invalid authority address %s: %s",
			authority,
			err,
		))
	}

	sb := collections.NewSchemaBuilder(storeService)

	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		bankKeeper:   bankKeeper,
		serverKeeper: serverKeeper,
		authority:    authority,

		Params: collections.NewItem(
			sb,
			types.ParamsKey,
			"params",
			codec.CollValue[types.Params](cdc),
		),

		ServerToken: collections.NewMap(
			sb,
			types.ServerTokenKey,
			"serverToken",
			collections.Uint64Key,
			codec.CollValue[types.ServerToken](cdc),
		),

		TokenByDenom: collections.NewMap(
			sb,
			types.TokenByDenomKey,
			"tokenByDenom",
			collections.StringKey,
			collections.Uint64Value,
		),

		TokenByAdmin: collections.NewKeySet(
			sb,
			types.TokenByAdminKey,
			"tokenByAdmin",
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
