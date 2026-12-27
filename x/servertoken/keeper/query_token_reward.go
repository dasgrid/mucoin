package keeper

import (
	"context"
	"errors"
	"strings"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/servertoken/types"
)

func rewardQueryError(err error) error {
	if errors.Is(err, collections.ErrNotFound) {
		return status.Error(codes.NotFound, "not found")
	}

	return status.Error(codes.Internal, "internal error")
}

// RewardWallet returns the wallet authorized to pay a server's token rewards.
func (q queryServer) RewardWallet(
	ctx context.Context,
	req *types.QueryRewardWalletRequest,
) (*types.QueryRewardWalletResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	wallet, err := q.k.RewardWallet.Get(ctx, req.ServerId)
	if err != nil {
		return nil, rewardQueryError(err)
	}

	return &types.QueryRewardWalletResponse{Wallet: wallet}, nil
}

// TokenRewardByReference finds a reward by its reference within a server.
func (q queryServer) TokenRewardByReference(
	ctx context.Context,
	req *types.QueryTokenRewardByReferenceRequest,
) (*types.QueryTokenRewardByReferenceResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	id, err := q.k.TokenRewardReference.Get(
		ctx,
		collections.Join(req.ServerId, strings.TrimSpace(req.Reference)),
	)
	if err != nil {
		return nil, rewardQueryError(err)
	}

	reward, err := q.k.TokenReward.Get(ctx, id)
	if err != nil {
		return nil, rewardQueryError(err)
	}

	return &types.QueryTokenRewardByReferenceResponse{Reward: reward}, nil
}

// TokenRewardsByServer lists the rewards paid by a server.
func (q queryServer) TokenRewardsByServer(
	ctx context.Context,
	req *types.QueryTokenRewardsByServerRequest,
) (*types.QueryTokenRewardsByServerResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	rewards, page, err := query.CollectionPaginate(
		ctx,
		q.k.TokenRewardByServer,
		req.Pagination,
		func(key collections.Pair[uint64, uint64], _ collections.NoValue) (types.TokenReward, error) {
			return q.k.TokenReward.Get(ctx, key.K2())
		},
		query.WithCollectionPaginationPairPrefix[uint64, uint64](req.ServerId),
	)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryTokenRewardsByServerResponse{Rewards: rewards, Pagination: page}, nil
}

// TokenRewardsByWallet lists the token rewards received by a wallet.
func (q queryServer) TokenRewardsByWallet(
	ctx context.Context,
	req *types.QueryTokenRewardsByWalletRequest,
) (*types.QueryTokenRewardsByWalletResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	address, err := q.k.addressCodec.StringToBytes(strings.TrimSpace(req.Wallet))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid wallet address")
	}

	wallet, err := q.k.addressCodec.BytesToString(address)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid wallet address")
	}

	rewards, page, err := query.CollectionPaginate(
		ctx,
		q.k.TokenRewardByWallet,
		req.Pagination,
		func(key collections.Pair[string, uint64], _ collections.NoValue) (types.TokenReward, error) {
			return q.k.TokenReward.Get(ctx, key.K2())
		},
		query.WithCollectionPaginationPairPrefix[string, uint64](wallet),
	)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryTokenRewardsByWalletResponse{Rewards: rewards, Pagination: page}, nil
}
