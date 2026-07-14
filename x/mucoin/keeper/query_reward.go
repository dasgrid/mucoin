package keeper

import (
	"context"
	"errors"

	"mucoin/x/mucoin/types"

	"cosmossdk.io/collections"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (q queryServer) ListReward(ctx context.Context, req *types.QueryAllRewardRequest) (*types.QueryAllRewardResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	rewards, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.Reward,
		req.Pagination,
		func(_ uint64, value types.Reward) (types.Reward, error) {
			return value, nil
		},
	)

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllRewardResponse{Reward: rewards, Pagination: pageRes}, nil
}

func (q queryServer) GetReward(ctx context.Context, req *types.QueryGetRewardRequest) (*types.QueryGetRewardResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	reward, err := q.k.Reward.Get(ctx, req.Id)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, sdkerrors.ErrKeyNotFound
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryGetRewardResponse{Reward: reward}, nil
}
