package keeper

import (
	"context"

	"cosmossdk.io/collections"

	"mucoin/x/nft/types"
)

// InitGenesis stores the state and rebuilds every index from it.
func (k Keeper) InitGenesis(ctx context.Context, gs types.GenesisState) error {
	if err := k.Params.Set(ctx, gs.Params); err != nil {
		return err
	}
	for _, collection := range gs.Collections {
		if err := k.Collection.Set(ctx, collection.Id, collection); err != nil {
			return err
		}
		if err := k.CollectionByServer.Set(ctx, collections.Join(collection.ServerId, collection.Id)); err != nil {
			return err
		}
	}
	for _, nft := range gs.Nfts {
		if err := k.Nft.Set(ctx, nft.Id, nft); err != nil {
			return err
		}
		if err := k.indexNft(ctx, nft); err != nil {
			return err
		}
	}
	for _, listing := range gs.Listings {
		if err := k.Listing.Set(ctx, listing.NftId, listing); err != nil {
			return err
		}
		if err := k.ListingByServer.Set(ctx, collections.Join(listing.ServerId, listing.NftId)); err != nil {
			return err
		}
	}
	for _, issuer := range gs.Issuers {
		if err := k.Issuer.Set(ctx, issuer.ServerId, issuer.Wallet); err != nil {
			return err
		}
	}
	if err := k.CollectionSeq.Set(ctx, gs.CollectionCount); err != nil {
		return err
	}

	return k.NftSeq.Set(ctx, gs.NftCount)
}

// ExportGenesis returns the whole module state.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}
	gs := &types.GenesisState{Params: params}

	if err := k.Collection.Walk(ctx, nil, func(_ uint64, value types.Collection) (bool, error) {
		gs.Collections = append(gs.Collections, value)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if err := k.Nft.Walk(ctx, nil, func(_ uint64, value types.Nft) (bool, error) {
		gs.Nfts = append(gs.Nfts, value)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if err := k.Listing.Walk(ctx, nil, func(_ uint64, value types.Listing) (bool, error) {
		gs.Listings = append(gs.Listings, value)
		return false, nil
	}); err != nil {
		return nil, err
	}
	if err := k.Issuer.Walk(ctx, nil, func(serverID uint64, wallet string) (bool, error) {
		gs.Issuers = append(gs.Issuers, types.ServerIssuer{ServerId: serverID, Wallet: wallet})
		return false, nil
	}); err != nil {
		return nil, err
	}
	if gs.CollectionCount, err = k.CollectionSeq.Peek(ctx); err != nil {
		return nil, err
	}
	if gs.NftCount, err = k.NftSeq.Peek(ctx); err != nil {
		return nil, err
	}

	return gs, nil
}
