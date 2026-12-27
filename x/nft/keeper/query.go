package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/nft/types"
)

type queryServer struct{ k Keeper }

var _ types.QueryServer = queryServer{}

func NewQueryServerImpl(k Keeper) types.QueryServer { return queryServer{k} }

func queryError(err error) error {
	if errors.Is(err, collections.ErrNotFound) {
		return status.Error(codes.NotFound, "not found")
	}

	return status.Error(codes.Internal, "internal error")
}

// page lists the values whose ids are stored under one index prefix.
func page[K, V any](
	ctx context.Context,
	index collections.KeySet[collections.Pair[K, uint64]],
	prefix K,
	request *query.PageRequest,
	load func(context.Context, uint64) (V, error),
) ([]V, *query.PageResponse, error) {
	values, response, err := query.CollectionPaginate(ctx, index, request,
		func(key collections.Pair[K, uint64], _ collections.NoValue) (V, error) { return load(ctx, key.K2()) },
		query.WithCollectionPaginationPairPrefix[K, uint64](prefix),
	)
	if err != nil {
		return nil, nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return values, response, nil
}

func (q queryServer) listed(ctx context.Context, nftID uint64) (types.ListedNft, error) {
	listing, err := q.k.Listing.Get(ctx, nftID)
	if err != nil {
		return types.ListedNft{}, err
	}
	nft, err := q.k.Nft.Get(ctx, nftID)

	return types.ListedNft{Listing: listing, Nft: nft}, err
}

func (q queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	params, err := q.k.Params.Get(ctx)
	if err != nil {
		return nil, queryError(err)
	}

	return &types.QueryParamsResponse{Params: params}, nil
}

func (q queryServer) Issuer(ctx context.Context, req *types.QueryIssuerRequest) (*types.QueryIssuerResponse, error) {
	wallet, err := q.k.Issuer.Get(ctx, req.ServerId)
	if err != nil {
		return nil, queryError(err)
	}

	return &types.QueryIssuerResponse{Wallet: wallet}, nil
}

func (q queryServer) Collection(ctx context.Context, req *types.QueryCollectionRequest) (*types.QueryCollectionResponse, error) {
	collection, err := q.k.Collection.Get(ctx, req.Id)
	if err != nil {
		return nil, queryError(err)
	}

	return &types.QueryCollectionResponse{Collection: collection}, nil
}

func (q queryServer) Collections(ctx context.Context, req *types.QueryCollectionsRequest) (*types.QueryCollectionsResponse, error) {
	values, response, err := query.CollectionPaginate(ctx, q.k.Collection, req.Pagination,
		func(_ uint64, value types.Collection) (types.Collection, error) { return value, nil })
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &types.QueryCollectionsResponse{Collections: values, Pagination: response}, nil
}

func (q queryServer) CollectionsByServer(ctx context.Context, req *types.QueryCollectionsByServerRequest) (*types.QueryCollectionsByServerResponse, error) {
	values, response, err := page(ctx, q.k.CollectionByServer, req.ServerId, req.Pagination, q.k.Collection.Get)
	if err != nil {
		return nil, err
	}

	return &types.QueryCollectionsByServerResponse{Collections: values, Pagination: response}, nil
}

func (q queryServer) Nft(ctx context.Context, req *types.QueryNftRequest) (*types.QueryNftResponse, error) {
	nft, err := q.k.Nft.Get(ctx, req.Id)
	if err != nil {
		return nil, queryError(err)
	}
	response := &types.QueryNftResponse{Nft: nft}
	if nft.Status == types.NFT_STATUS_LISTED {
		listing, err := q.k.Listing.Get(ctx, nft.Id)
		if err != nil {
			return nil, queryError(err)
		}
		response.Listing = &listing
	}

	return response, nil
}

func (q queryServer) NftByReference(ctx context.Context, req *types.QueryNftByReferenceRequest) (*types.QueryNftByReferenceResponse, error) {
	nftID, err := q.k.NftReference.Get(ctx, collections.Join(req.ServerId, req.Reference))
	if err != nil {
		return nil, queryError(err)
	}
	nft, err := q.k.Nft.Get(ctx, nftID)
	if err != nil {
		return nil, queryError(err)
	}

	return &types.QueryNftByReferenceResponse{Nft: nft}, nil
}

func (q queryServer) NftsByOwner(ctx context.Context, req *types.QueryNftsByOwnerRequest) (*types.QueryNftsByOwnerResponse, error) {
	_, owner, err := q.k.canonical(req.Owner)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid owner address")
	}
	values, response, err := page(ctx, q.k.NftByOwner, owner, req.Pagination, q.k.Nft.Get)
	if err != nil {
		return nil, err
	}

	return &types.QueryNftsByOwnerResponse{Nfts: values, Pagination: response}, nil
}

func (q queryServer) NftsByCollection(ctx context.Context, req *types.QueryNftsByCollectionRequest) (*types.QueryNftsByCollectionResponse, error) {
	values, response, err := page(ctx, q.k.NftByCollection, req.CollectionId, req.Pagination, q.k.Nft.Get)
	if err != nil {
		return nil, err
	}

	return &types.QueryNftsByCollectionResponse{Nfts: values, Pagination: response}, nil
}

func (q queryServer) PendingRedeems(ctx context.Context, req *types.QueryPendingRedeemsRequest) (*types.QueryPendingRedeemsResponse, error) {
	values, response, err := page(ctx, q.k.Redeeming, req.ServerId, req.Pagination, q.k.Nft.Get)
	if err != nil {
		return nil, err
	}

	return &types.QueryPendingRedeemsResponse{Nfts: values, Pagination: response}, nil
}

func (q queryServer) Listings(ctx context.Context, req *types.QueryListingsRequest) (*types.QueryListingsResponse, error) {
	values, response, err := query.CollectionPaginate(ctx, q.k.Listing, req.Pagination,
		func(nftID uint64, _ types.Listing) (types.ListedNft, error) { return q.listed(ctx, nftID) })
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &types.QueryListingsResponse{Listings: values, Pagination: response}, nil
}

func (q queryServer) ListingsByServer(ctx context.Context, req *types.QueryListingsByServerRequest) (*types.QueryListingsByServerResponse, error) {
	values, response, err := page(ctx, q.k.ListingByServer, req.ServerId, req.Pagination, q.listed)
	if err != nil {
		return nil, err
	}

	return &types.QueryListingsByServerResponse{Listings: values, Pagination: response}, nil
}
