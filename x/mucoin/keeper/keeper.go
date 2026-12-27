package keeper

import (
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"

	"mucoin/x/mucoin/types"
)

type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec
	bankKeeper   types.BankKeeper
	// Address capable of executing a MsgUpdateParams message.
	// Typically, this should be the x/gov module account.
	authority []byte

	Schema            collections.Schema
	Params            collections.Item[types.Params]
	RewardSeq         collections.Sequence
	Reward            collections.Map[uint64, types.Reward]
	RewardReference   collections.Map[string, uint64]
	RewardByWallet    collections.KeySet[collections.Pair[string, uint64]]
	RewardByCharacter collections.KeySet[collections.Pair[string, uint64]]
	RewardPeriod      collections.Item[types.RewardPeriod]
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

		Params:          collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
		Reward:          collections.NewMap(sb, types.RewardKey, "reward", collections.Uint64Key, codec.CollValue[types.Reward](cdc)),
		RewardSeq:       collections.NewSequence(sb, types.RewardCountKey, "rewardSequence"),
		RewardReference: collections.NewMap(sb, types.RewardReferenceKey, "rewardReference", collections.StringKey, collections.Uint64Value),
		RewardByWallet: collections.NewKeySet(
			sb,
			types.RewardByWalletKey,
			"rewardByWallet",
			collections.PairKeyCodec(
				collections.StringKey,
				collections.Uint64Key,
			),
		),
		RewardByCharacter: collections.NewKeySet(
			sb,
			types.RewardByCharacterKey,
			"rewardByCharacter",
			collections.PairKeyCodec(
				collections.StringKey,
				collections.Uint64Key,
			),
		),
		RewardPeriod: collections.NewItem(
			sb,
			types.RewardPeriodKey,
			"rewardPeriod",
			codec.CollValue[types.RewardPeriod](cdc),
		),
	}
	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema

	return k
}

// GetAuthority returns the module's authority.
func (k Keeper) GetAuthority() []byte {
	return k.authority
}
