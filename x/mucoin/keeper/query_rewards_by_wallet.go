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

func (q queryServer) RewardsByWallet(
	ctx context.Context,
	req *types.QueryRewardsByWalletRequest,
) (*types.QueryRewardsByWalletResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	wallet := strings.TrimSpace(req.Wallet)
	if wallet == "" {
		return nil, status.Error(codes.InvalidArgument, "wallet is required")
	}

	if _, err := q.k.addressCodec.StringToBytes(wallet); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid wallet address")
	}

	rewards, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.RewardByWallet,
		req.Pagination,
		func(
			key collections.Pair[string, uint64],
			_ collections.NoValue,
		) (types.Reward, error) {
			return q.k.Reward.Get(ctx, key.K2())
		},
		query.WithCollectionPaginationPairPrefix[string, uint64](wallet),
	)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryRewardsByWalletResponse{
		Rewards:    rewards,
		Pagination: pageRes,
	}, nil
}
