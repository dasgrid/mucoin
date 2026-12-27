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

	RewardWallet         collections.Map[uint64, string]
	TokenReward          collections.Map[uint64, types.TokenReward]
	TokenRewardSeq       collections.Sequence
	TokenRewardReference collections.Map[collections.Pair[uint64, string], uint64]
	TokenRewardByServer  collections.KeySet[collections.Pair[uint64, uint64]]
	TokenRewardByWallet  collections.KeySet[collections.Pair[string, uint64]]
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

		RewardWallet: collections.NewMap(
			sb,
			types.RewardWalletKey,
			"rewardWallet",
			collections.Uint64Key,
			collections.StringValue,
		),

		TokenReward: collections.NewMap(
			sb,
			types.TokenRewardKey,
			"tokenReward",
			collections.Uint64Key,
			codec.CollValue[types.TokenReward](cdc),
		),

		TokenRewardSeq: collections.NewSequence(
			sb,
			types.TokenRewardCountKey,
			"tokenRewardSequence",
		),

		TokenRewardReference: collections.NewMap(
			sb,
			types.TokenRewardReferenceKey,
			"tokenRewardReference",
			collections.PairKeyCodec(
				collections.Uint64Key,
				collections.StringKey,
			),
			collections.Uint64Value,
		),

		TokenRewardByServer: collections.NewKeySet(
			sb,
			types.TokenRewardByServerKey,
			"tokenRewardByServer",
			collections.PairKeyCodec(
				collections.Uint64Key,
				collections.Uint64Key,
			),
		),

		TokenRewardByWallet: collections.NewKeySet(
			sb,
			types.TokenRewardByWalletKey,
			"tokenRewardByWallet",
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
