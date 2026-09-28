package keeper

import (
	"context"

	"cosmossdk.io/collections"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/servertoken/types"
)

func (q queryServer) Token(
	ctx context.Context,
	req *types.QueryTokenRequest,
) (*types.QueryTokenResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	if req.ServerId == 0 {
		return nil, status.Error(
			codes.InvalidArgument,
			"server id must be greater than zero",
		)
	}

	token, err := q.k.ServerToken.Get(
		ctx,
		req.ServerId,
	)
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

	queryState, err := q.k.calculateTokenQueryState(
		ctx,
		token,
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			"failed to calculate server token state",
		)
	}

	return &types.QueryTokenResponse{
		Token:         token,
		CurrentSupply: queryState.CurrentSupply,
		RemainingMint: queryState.RemainingMint,
		PeriodEnd:     queryState.PeriodEnd,
	}, nil
}
