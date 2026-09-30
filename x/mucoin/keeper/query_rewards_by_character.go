package keeper

import (
	"context"
	"strings"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/mucoin/types"
)

func (q queryServer) RewardsByCharacter(
	ctx context.Context,
	req *types.QueryRewardsByCharacterRequest,
) (*types.QueryRewardsByCharacterResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	character := strings.TrimSpace(req.Character)
	if character == "" {
		return nil, status.Error(codes.InvalidArgument, "character is required")
	}

	if len(character) > types.MaxRewardCharacterLength {
		return nil, status.Error(codes.InvalidArgument, "invalid character")
	}

	rewards, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.RewardByCharacter,
		req.Pagination,
		func(
			key collections.Pair[string, uint64],
			_ collections.NoValue,
		) (types.Reward, error) {
			return q.k.Reward.Get(ctx, key.K2())
		},
		query.WithCollectionPaginationPairPrefix[string, uint64](character),
	)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryRewardsByCharacterResponse{
		Rewards:    rewards,
		Pagination: pageRes,
	}, nil
}
