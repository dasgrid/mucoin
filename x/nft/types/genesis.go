package types

import "fmt"

// DefaultGenesis returns the default genesis state.
func DefaultGenesis() *GenesisState {
	return &GenesisState{Params: DefaultParams()}
}

// Validate checks that the state is consistent.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}

	collections := make(map[uint64]Collection, len(gs.Collections))
	for _, collection := range gs.Collections {
		if collection.Id == 0 || collection.Id > gs.CollectionCount || collection.ServerId == 0 {
			return fmt.Errorf("invalid collection %d", collection.Id)
		}
		if _, ok := collections[collection.Id]; ok {
			return fmt.Errorf("duplicated collection %d", collection.Id)
		}
		if err := collection.Validate(); err != nil {
			return fmt.Errorf("collection %d: %w", collection.Id, err)
		}
		collections[collection.Id] = collection
	}

	type serverKey struct {
		server uint64
		value  string
	}
	nfts := make(map[uint64]Nft, len(gs.Nfts))
	references := make(map[serverKey]bool)
	serials := make(map[serverKey]bool)
	minted := make(map[uint64]uint64)
	redeemed := make(map[uint64]uint64)
	listed := 0

	for _, nft := range gs.Nfts {
		collection, ok := collections[nft.CollectionId]
		if !ok || nft.Id == 0 || nft.Id > gs.NftCount || nft.ServerId != collection.ServerId || nft.Owner == "" {
			return fmt.Errorf("invalid nft %d", nft.Id)
		}
		if _, ok := nfts[nft.Id]; ok {
			return fmt.Errorf("duplicated nft %d", nft.Id)
		}
		if nft.Status < NFT_STATUS_OWNED || nft.Status > NFT_STATUS_REDEEMED {
			return fmt.Errorf("nft %d has an invalid status", nft.Id)
		}
		if err := nft.Validate(); err != nil {
			return fmt.Errorf("nft %d: %w", nft.Id, err)
		}

		reference := serverKey{nft.ServerId, nft.Reference}
		if references[reference] {
			return fmt.Errorf("nft %d repeats a reference", nft.Id)
		}
		references[reference] = true

		if nft.ItemSerial != "" && nft.Status != NFT_STATUS_REDEEMED {
			serial := serverKey{nft.ServerId, nft.ItemSerial}
			if serials[serial] {
				return fmt.Errorf("nft %d repeats an item serial", nft.Id)
			}
			serials[serial] = true
		}

		minted[nft.CollectionId]++
		switch nft.Status {
		case NFT_STATUS_REDEEMED:
			redeemed[nft.CollectionId]++
		case NFT_STATUS_LISTED:
			listed++
		}
		nfts[nft.Id] = nft
	}

	for id, collection := range collections {
		if collection.Minted != minted[id] || collection.Redeemed != redeemed[id] {
			return fmt.Errorf("collection %d has wrong counters", id)
		}
		if collection.MaxSupply != 0 && collection.Minted > collection.MaxSupply {
			return fmt.Errorf("collection %d exceeds its maximum supply", id)
		}
	}

	listings := make(map[uint64]bool, len(gs.Listings))
	for _, listing := range gs.Listings {
		nft, ok := nfts[listing.NftId]
		if !ok || listings[listing.NftId] ||
			nft.Status != NFT_STATUS_LISTED ||
			nft.Owner != listing.Seller ||
			nft.ServerId != listing.ServerId ||
			listing.Denom == "" {
			return fmt.Errorf("invalid listing for nft %d", listing.NftId)
		}
		if _, err := ParsePrice(listing.Price); err != nil {
			return err
		}
		listings[listing.NftId] = true
	}
	if len(listings) != listed {
		return fmt.Errorf("listed nfts and listings do not match")
	}

	issuers := make(map[uint64]bool, len(gs.Issuers))
	for _, issuer := range gs.Issuers {
		if issuer.ServerId == 0 || issuer.Wallet == "" || issuers[issuer.ServerId] {
			return fmt.Errorf("invalid issuer for server %d", issuer.ServerId)
		}
		issuers[issuer.ServerId] = true
	}

	return nil
}
