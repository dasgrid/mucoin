package keeper

import (
	"context"
	"errors"
	"strings"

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

func (q queryServer) GetRewardByReference(
	ctx context.Context,
	req *types.QueryGetRewardByReferenceRequest,
) (*types.QueryGetRewardByReferenceResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	reference := strings.TrimSpace(req.Reference)
	if reference == "" {
		return nil, status.Error(codes.InvalidArgument, "reference is required")
	}

	rewardID, err := q.k.RewardReference.Get(ctx, reference)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, sdkerrors.ErrKeyNotFound
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	reward, err := q.k.Reward.Get(ctx, rewardID)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, sdkerrors.ErrKeyNotFound
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryGetRewardByReferenceResponse{
		Reward: reward,
	}, nil
}
