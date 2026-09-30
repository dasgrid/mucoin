package keeper

import (
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"

	"mucoin/x/swap/types"
)

type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec

	bankKeeper        types.BankKeeper
	serverKeeper      types.ServerKeeper
	serverTokenKeeper types.ServerTokenKeeper

	authority []byte

	Schema collections.Schema

	Params  collections.Item[types.Params]
	PoolSeq collections.Item[uint64]

	Pool         collections.Map[uint64, types.Pool]
	PoolByServer collections.Map[uint64, uint64]
	PoolByDenom  collections.Map[string, uint64]

	LiquidityPosition collections.Map[
		collections.Pair[uint64, string],
		string,
	]

	LiquidityByProvider collections.KeySet[collections.Pair[string, uint64]]

	ProtocolFees collections.Map[string, string]
}

func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	bankKeeper types.BankKeeper,
	serverKeeper types.ServerKeeper,
	serverTokenKeeper types.ServerTokenKeeper,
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
		storeService:      storeService,
		cdc:               cdc,
		addressCodec:      addressCodec,
		bankKeeper:        bankKeeper,
		serverKeeper:      serverKeeper,
		serverTokenKeeper: serverTokenKeeper,
		authority:         authority,

		Params: collections.NewItem(
			sb,
			types.ParamsKey,
			"params",
			codec.CollValue[types.Params](cdc),
		),

		PoolSeq: collections.NewItem(
			sb,
			types.PoolSeqKey,
			"poolSeq",
			collections.Uint64Value,
		),

		Pool: collections.NewMap(
			sb,
			types.PoolKey,
			"pool",
			collections.Uint64Key,
			codec.CollValue[types.Pool](cdc),
		),

		PoolByServer: collections.NewMap(
			sb,
			types.PoolByServerKey,
			"poolByServer",
			collections.Uint64Key,
			collections.Uint64Value,
		),

		PoolByDenom: collections.NewMap(
			sb,
			types.PoolByDenomKey,
			"poolByDenom",
			collections.StringKey,
			collections.Uint64Value,
		),

		LiquidityPosition: collections.NewMap(
			sb,
			types.LiquidityPositionKey,
			"liquidityPosition",
			collections.PairKeyCodec(
				collections.Uint64Key,
				collections.StringKey,
			),
			collections.StringValue,
		),

		LiquidityByProvider: collections.NewKeySet(
			sb,
			types.LiquidityByProviderKey,
			"liquidityByProvider",
			collections.PairKeyCodec(
				collections.StringKey,
				collections.Uint64Key,
			),
		),

		ProtocolFees: collections.NewMap(
			sb,
			types.ProtocolFeeKey,
			"protocolFees",
			collections.StringKey,
			collections.StringValue,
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
