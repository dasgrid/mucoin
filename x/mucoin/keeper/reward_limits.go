package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/mucoin/types"
)

const secondsPerDay int64 = 86400

// currentRewardPeriod returns the issuance recorded for the UTC day of the
// current block. A stored period from an earlier day counts as zero.
func (k Keeper) currentRewardPeriod(ctx context.Context) (types.RewardPeriod, error) {
	day := sdk.UnwrapSDKContext(ctx).BlockTime().Unix() / secondsPerDay

	period, err := k.RewardPeriod.Get(ctx)
	if err != nil && !errors.Is(err, collections.ErrNotFound) {
		return types.RewardPeriod{}, errorsmod.Wrap(err, "failed to load reward period")
	}

	if err != nil || period.Day != day {
		return types.RewardPeriod{Day: day}, nil
	}

	return period, nil
}

// remainingRewards never underflows, even if governance lowered the limit
// below what was already issued today.
func remainingRewards(limit, issued uint64) uint64 {
	if issued >= limit {
		return 0
	}

	return limit - issued
}

// checkRewardLimits validates the per-reward and daily limits and returns the
// period to store once the reward has been paid.
func (k Keeper) checkRewardLimits(
	ctx context.Context,
	params types.Params,
	amount uint64,
) (types.RewardPeriod, error) {
	if amount > params.MaxRewardAmount {
		return types.RewardPeriod{}, errorsmod.Wrapf(
			types.ErrRewardTooLarge,
			"amount %d exceeds the maximum of %d",
			amount,
			params.MaxRewardAmount,
		)
	}

	period, err := k.currentRewardPeriod(ctx)
	if err != nil {
		return types.RewardPeriod{}, err
	}

	remaining := remainingRewards(params.DailyRewardLimit, period.Issued)
	if amount > remaining {
		return types.RewardPeriod{}, errorsmod.Wrapf(
			types.ErrDailyLimitExceeded,
			"amount %d exceeds the %d remaining today",
			amount,
			remaining,
		)
	}

	period.Issued += amount

	return period, nil
}
