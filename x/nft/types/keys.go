package types

import "cosmossdk.io/collections"

const (
	// ModuleName defines the module name.
	ModuleName = "nft"

	// StoreKey defines the module KV store key.
	StoreKey = ModuleName

	// GovModuleName is used as the default module authority.
	GovModuleName = "gov"

	// BaseDenom is the native MuCoin denomination.
	BaseDenom = "umuc"
)

var (
	ParamsKey             = collections.NewPrefix("p_nft")
	IssuerKey             = collections.NewPrefix("nft/issuer/")
	CollectionKey         = collections.NewPrefix("nft/collection/value/")
	CollectionCountKey    = collections.NewPrefix("nft/collection/count/")
	CollectionByServerKey = collections.NewPrefix("nft/collection/by_server/")
	NftKey                = collections.NewPrefix("nft/value/")
	NftCountKey           = collections.NewPrefix("nft/count/")
	NftByOwnerKey         = collections.NewPrefix("nft/by_owner/")
	NftByCollectionKey    = collections.NewPrefix("nft/by_collection/")
	NftReferenceKey       = collections.NewPrefix("nft/reference/")
	NftItemSerialKey      = collections.NewPrefix("nft/item_serial/")
	RedeemingKey          = collections.NewPrefix("nft/redeeming/")
	ListingKey            = collections.NewPrefix("nft/listing/value/")
	ListingByServerKey    = collections.NewPrefix("nft/listing/by_server/")
)
