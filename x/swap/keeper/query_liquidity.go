package keeper

import (
	"context"
	"errors"
	"strings"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/swap/types"
)

func (q queryServer) LiquidityPosition(
	ctx context.Context,
	req *types.QueryLiquidityPositionRequest,
) (*types.QueryLiquidityPositionResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	if req.PoolId == 0 {
		return nil, status.Error(
			codes.InvalidArgument,
			"pool id must be greater than zero",
		)
	}

	provider := strings.TrimSpace(req.Provider)
	if provider == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"provider is required",
		)
	}

	if _, err := q.k.addressCodec.StringToBytes(provider); err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid provider address",
		)
	}

	shares, err := q.k.LiquidityPosition.Get(
		ctx,
		collections.Join(
			req.PoolId,
			provider,
		),
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, status.Error(
				codes.NotFound,
				"liquidity position not found",
			)
		}

		return nil, status.Error(
			codes.Internal,
			"failed to load liquidity position",
		)
	}

	return &types.QueryLiquidityPositionResponse{
		Position: types.LiquidityPosition{
			PoolId:   req.PoolId,
			Provider: provider,
			Shares:   shares,
		},
	}, nil
}

func (q queryServer) LiquidityPositionsByProvider(
	ctx context.Context,
	req *types.QueryLiquidityPositionsByProviderRequest,
) (*types.QueryLiquidityPositionsByProviderResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	provider := strings.TrimSpace(req.Provider)
	if provider == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"provider is required",
		)
	}

	if _, err := q.k.addressCodec.StringToBytes(provider); err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid provider address",
		)
	}

	positions, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.LiquidityByProvider,
		req.Pagination,
		func(
			key collections.Pair[string, uint64],
			_ collections.NoValue,
		) (types.LiquidityPosition, error) {
			shares, err := q.k.LiquidityPosition.Get(
				ctx,
				collections.Join(
					key.K2(),
					key.K1(),
				),
			)
			if err != nil {
				return types.LiquidityPosition{}, err
			}

			return types.LiquidityPosition{
				PoolId:   key.K2(),
				Provider: key.K1(),
				Shares:   shares,
			}, nil
		},
		query.WithCollectionPaginationPairPrefix[string, uint64](
			provider,
		),
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return &types.QueryLiquidityPositionsByProviderResponse{
		Positions:  positions,
		Pagination: pageRes,
	}, nil
}
