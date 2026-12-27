package nft

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"mucoin/x/nft/types"
)

func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Query params",
				},
				{
					RpcMethod: "Issuer",
					Use:       "issuer [server-id]",
					Short:     "Query issuer",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
					},
				},
				{
					RpcMethod: "Collection",
					Use:       "collection [id]",
					Short:     "Query collection",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "id"},
					},
				},
				{
					RpcMethod: "Collections",
					Use:       "collections",
					Short:     "Query collections",
				},
				{
					RpcMethod: "CollectionsByServer",
					Use:       "collections-by-server [server-id]",
					Short:     "Query collections by server",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
					},
				},
				{
					RpcMethod: "Nft",
					Use:       "nft [id]",
					Short:     "Query nft",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "id"},
					},
				},
				{
					RpcMethod: "NftByReference",
					Use:       "nft-by-reference [server-id] [reference]",
					Short:     "Query nft by reference",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
						{ProtoField: "reference"},
					},
				},
				{
					RpcMethod: "NftsByOwner",
					Use:       "nfts-by-owner [owner]",
					Short:     "Query nfts by owner",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "owner"},
					},
				},
				{
					RpcMethod: "NftsByCollection",
					Use:       "nfts-by-collection [collection-id]",
					Short:     "Query nfts by collection",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "collection_id"},
					},
				},
				{
					RpcMethod: "PendingRedeems",
					Use:       "pending-redeems [server-id]",
					Short:     "Query pending redeems",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
					},
				},
				{
					RpcMethod: "Listings",
					Use:       "listings",
					Short:     "Query listings",
				},
				{
					RpcMethod: "ListingsByServer",
					Use:       "listings-by-server [server-id]",
					Short:     "Query listings by server",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
					},
				},
			},
		},

		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true,
				},
				{
					RpcMethod: "SetIssuer",
					Use:       "set-issuer [server-id] [wallet]",
					Short:     "Sets the wallet that issues the NFTs of a server. Empty revokes it.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
						{ProtoField: "wallet"},
					},
				},
				{
					RpcMethod: "CreateCollection",
					Use:       "create-collection [server-id] [name] [description] [max-supply] [royalty-bps] [redeemable]",
					Short:     "Creates a collection for an active server.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
						{ProtoField: "name"},
						{ProtoField: "description"},
						{ProtoField: "max_supply"},
						{ProtoField: "royalty_bps"},
						{ProtoField: "redeemable"},
					},
				},
				{
					RpcMethod: "SetCollectionPaused",
					Use:       "set-collection-paused [collection-id] [paused]",
					Short:     "Stops or resumes the issue of new NFTs.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "collection_id"},
						{ProtoField: "paused"},
					},
				},
				{
					RpcMethod: "Mint",
					Use:       "mint [collection-id] [recipient] [name] [image-uri] [image-hash] [item-serial] [reference]",
					Short:     "Issues an NFT to a wallet.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "collection_id"},
						{ProtoField: "recipient"},
						{ProtoField: "name"},
						{ProtoField: "image_uri"},
						{ProtoField: "image_hash"},
						{ProtoField: "item_serial"},
						{ProtoField: "reference"},
					},
				},
				{
					RpcMethod: "Transfer",
					Use:       "transfer [nft-id] [recipient]",
					Short:     "Gives an NFT to another wallet.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "nft_id"},
						{ProtoField: "recipient"},
					},
				},
				{
					RpcMethod: "List",
					Use:       "list [nft-id] [price] [denom]",
					Short:     "Puts an NFT up for sale at a fixed price.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "nft_id"},
						{ProtoField: "price"},
						{ProtoField: "denom"},
					},
				},
				{
					RpcMethod: "CancelListing",
					Use:       "cancel-listing [nft-id]",
					Short:     "Withdraws an NFT from sale.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "nft_id"},
					},
				},
				{
					RpcMethod: "Buy",
					Use:       "buy [nft-id] [price] [denom]",
					Short:     "Buys an NFT. Price and denom must match the listing.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "nft_id"},
						{ProtoField: "price"},
						{ProtoField: "denom"},
					},
				},
				{
					RpcMethod: "RequestRedeem",
					Use:       "request-redeem [nft-id] [character]",
					Short:     "Asks the server for the game item.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "nft_id"},
						{ProtoField: "character"},
					},
				},
				{
					RpcMethod: "CancelRedeem",
					Use:       "cancel-redeem [nft-id]",
					Short:     "Withdraws a request the server has not answered.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "nft_id"},
					},
				},
				{
					RpcMethod: "AcceptRedeem",
					Use:       "accept-redeem [nft-id]",
					Short:     "Takes the NFT back. The server delivers the item afterwards.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "nft_id"},
					},
				},
				{
					RpcMethod: "RejectRedeem",
					Use:       "reject-redeem [nft-id] [reason]",
					Short:     "Returns the NFT to its owner.",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "nft_id"},
						{ProtoField: "reason"},
					},
				},
			},
		},
	}
}
