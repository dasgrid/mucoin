package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/mucoin/types"
)

// RewardLimits returns the configured limits and today's usage.
func (q queryServer) RewardLimits(
	ctx context.Context,
	req *types.QueryRewardLimitsRequest,
) (*types.QueryRewardLimitsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	params, err := q.k.Params.Get(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}

	period, err := q.k.currentRewardPeriod(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryRewardLimitsResponse{
		MaxRewardAmount:  params.MaxRewardAmount,
		DailyRewardLimit: params.DailyRewardLimit,
		IssuedToday:      period.Issued,
		RemainingToday:   remainingRewards(params.DailyRewardLimit, period.Issued),
		ResetsAt:         (period.Day + 1) * secondsPerDay,
	}, nil
}
