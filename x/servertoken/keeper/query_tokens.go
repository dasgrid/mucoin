package keeper

import (
	"context"
	"strings"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/servertoken/types"
)

func (q queryServer) tokenQueryResponse(
	ctx context.Context,
	token types.ServerToken,
) (types.QueryTokenResponse, error) {
	queryState, err := q.k.calculateTokenQueryState(
		ctx,
		token,
	)
	if err != nil {
		return types.QueryTokenResponse{}, err
	}

	return types.QueryTokenResponse{
		Token:         token,
		CurrentSupply: queryState.CurrentSupply,
		RemainingMint: queryState.RemainingMint,
		PeriodEnd:     queryState.PeriodEnd,
	}, nil
}

func (q queryServer) Tokens(
	ctx context.Context,
	req *types.QueryTokensRequest,
) (*types.QueryTokensResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	tokens, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.ServerToken,
		req.Pagination,
		func(
			_ uint64,
			token types.ServerToken,
		) (types.QueryTokenResponse, error) {
			return q.tokenQueryResponse(ctx, token)
		},
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return &types.QueryTokensResponse{
		Tokens:     tokens,
		Pagination: pageRes,
	}, nil
}

func (q queryServer) TokenByDenom(
	ctx context.Context,
	req *types.QueryTokenByDenomRequest,
) (*types.QueryTokenResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	denom := strings.TrimSpace(req.Denom)
	if denom == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"denom is required",
		)
	}

	serverID, err := q.k.TokenByDenom.Get(ctx, denom)
	if err != nil {
		if err == collections.ErrNotFound {
			return nil, status.Error(
				codes.NotFound,
				"server token not found",
			)
		}

		return nil, status.Error(
			codes.Internal,
			"failed to load token denom index",
		)
	}

	token, err := q.k.ServerToken.Get(ctx, serverID)
	if err != nil {
		if err == collections.ErrNotFound {
			return nil, status.Error(
				codes.NotFound,
				"server token not found",
			)
		}

		return nil, status.Error(
			codes.Internal,
			"failed to load server token",
		)
	}

	response, err := q.tokenQueryResponse(ctx, token)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			"failed to calculate server token state",
		)
	}

	return &response, nil
}

func (q queryServer) TokensByAdmin(
	ctx context.Context,
	req *types.QueryTokensByAdminRequest,
) (*types.QueryTokensByAdminResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	admin := strings.TrimSpace(req.Admin)
	if admin == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"admin is required",
		)
	}

	if _, err := q.k.addressCodec.StringToBytes(admin); err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid admin address",
		)
	}

	tokens, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.TokenByAdmin,
		req.Pagination,
		func(
			key collections.Pair[string, uint64],
			_ collections.NoValue,
		) (types.QueryTokenResponse, error) {
			token, err := q.k.ServerToken.Get(
				ctx,
				key.K2(),
			)
			if err != nil {
				return types.QueryTokenResponse{}, err
			}

			return q.tokenQueryResponse(ctx, token)
		},
		query.WithCollectionPaginationPairPrefix[string, uint64](
			admin,
		),
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return &types.QueryTokensByAdminResponse{
		Tokens:     tokens,
		Pagination: pageRes,
	}, nil
}
