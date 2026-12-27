package keeper

import (
	"context"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"

	"mucoin/x/nft/types"
)

type Keeper struct {
	addressCodec      address.Codec
	authority         []byte
	bankKeeper        types.BankKeeper
	serverKeeper      types.ServerKeeper
	serverTokenKeeper types.ServerTokenKeeper

	Schema collections.Schema
	Params collections.Item[types.Params]
	// Issuer is the wallet authorized by the owner of each server.
	Issuer collections.Map[uint64, string]

	Collection         collections.Map[uint64, types.Collection]
	CollectionSeq      collections.Sequence
	CollectionByServer collections.KeySet[collections.Pair[uint64, uint64]]

	Nft             collections.Map[uint64, types.Nft]
	NftSeq          collections.Sequence
	NftByOwner      collections.KeySet[collections.Pair[string, uint64]]
	NftByCollection collections.KeySet[collections.Pair[uint64, uint64]]
	// NftReference is permanent. NftItemSerial only holds live NFTs.
	NftReference  collections.Map[collections.Pair[uint64, string], uint64]
	NftItemSerial collections.Map[collections.Pair[uint64, string], uint64]
	Redeeming     collections.KeySet[collections.Pair[uint64, uint64]]

	Listing         collections.Map[uint64, types.Listing]
	ListingByServer collections.KeySet[collections.Pair[uint64, uint64]]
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
		panic(fmt.Sprintf("invalid authority address: %s", err))
	}

	sb := collections.NewSchemaBuilder(storeService)
	idPair := collections.PairKeyCodec(collections.Uint64Key, collections.Uint64Key)
	textPair := collections.PairKeyCodec(collections.Uint64Key, collections.StringKey)

	k := Keeper{
		addressCodec:      addressCodec,
		authority:         authority,
		bankKeeper:        bankKeeper,
		serverKeeper:      serverKeeper,
		serverTokenKeeper: serverTokenKeeper,

		Params: collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
		Issuer: collections.NewMap(sb, types.IssuerKey, "issuer", collections.Uint64Key, collections.StringValue),

		Collection:         collections.NewMap(sb, types.CollectionKey, "collection", collections.Uint64Key, codec.CollValue[types.Collection](cdc)),
		CollectionSeq:      collections.NewSequence(sb, types.CollectionCountKey, "collectionSequence"),
		CollectionByServer: collections.NewKeySet(sb, types.CollectionByServerKey, "collectionByServer", idPair),

		Nft:             collections.NewMap(sb, types.NftKey, "nft", collections.Uint64Key, codec.CollValue[types.Nft](cdc)),
		NftSeq:          collections.NewSequence(sb, types.NftCountKey, "nftSequence"),
		NftByOwner:      collections.NewKeySet(sb, types.NftByOwnerKey, "nftByOwner", collections.PairKeyCodec(collections.StringKey, collections.Uint64Key)),
		NftByCollection: collections.NewKeySet(sb, types.NftByCollectionKey, "nftByCollection", idPair),
		NftReference:    collections.NewMap(sb, types.NftReferenceKey, "nftReference", textPair, collections.Uint64Value),
		NftItemSerial:   collections.NewMap(sb, types.NftItemSerialKey, "nftItemSerial", textPair, collections.Uint64Value),
		Redeeming:       collections.NewKeySet(sb, types.RedeemingKey, "redeeming", idPair),

		Listing:         collections.NewMap(sb, types.ListingKey, "listing", collections.Uint64Key, codec.CollValue[types.Listing](cdc)),
		ListingByServer: collections.NewKeySet(sb, types.ListingByServerKey, "listingByServer", idPair),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema

	return k
}

func (k Keeper) getNft(ctx context.Context, id uint64) (types.Nft, error) {
	nft, err := k.Nft.Get(ctx, id)
	if errors.Is(err, collections.ErrNotFound) {
		return types.Nft{}, errorsmod.Wrapf(types.ErrNftNotFound, "nft %d", id)
	}

	return nft, err
}

func (k Keeper) getCollection(ctx context.Context, id uint64) (types.Collection, error) {
	collection, err := k.Collection.Get(ctx, id)
	if errors.Is(err, collections.ErrNotFound) {
		return types.Collection{}, errorsmod.Wrapf(types.ErrCollectionNotFound, "collection %d", id)
	}

	return collection, err
}

// indexNft writes every index that corresponds to the current NFT state.
func (k Keeper) indexNft(ctx context.Context, nft types.Nft) error {
	if err := k.NftByCollection.Set(ctx, collections.Join(nft.CollectionId, nft.Id)); err != nil {
		return err
	}
	if err := k.NftReference.Set(ctx, collections.Join(nft.ServerId, nft.Reference), nft.Id); err != nil {
		return err
	}
	if nft.Status == types.NFT_STATUS_REDEEMED {
		return nil
	}
	if nft.ItemSerial != "" {
		if err := k.NftItemSerial.Set(ctx, collections.Join(nft.ServerId, nft.ItemSerial), nft.Id); err != nil {
			return err
		}
	}
	if nft.Status == types.NFT_STATUS_REDEEMING {
		if err := k.Redeeming.Set(ctx, collections.Join(nft.ServerId, nft.Id)); err != nil {
			return err
		}
	}

	return k.NftByOwner.Set(ctx, collections.Join(nft.Owner, nft.Id))
}

// changeOwner moves an NFT to another wallet and leaves it free to use.
func (k Keeper) changeOwner(ctx context.Context, nft types.Nft, owner string) error {
	if err := k.NftByOwner.Remove(ctx, collections.Join(nft.Owner, nft.Id)); err != nil {
		return err
	}
	nft.Owner = owner
	nft.Status = types.NFT_STATUS_OWNED
	if err := k.NftByOwner.Set(ctx, collections.Join(owner, nft.Id)); err != nil {
		return err
	}

	return k.Nft.Set(ctx, nft.Id, nft)
}

func (k Keeper) removeListing(ctx context.Context, listing types.Listing) error {
	if err := k.ListingByServer.Remove(ctx, collections.Join(listing.ServerId, listing.NftId)); err != nil {
		return err
	}

	return k.Listing.Remove(ctx, listing.NftId)
}
