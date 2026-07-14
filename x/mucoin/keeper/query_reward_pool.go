package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/mucoin/types"
)

const rewardPoolDenom = "umuc"

// RewardPool returns the deterministic MuCoin module account address and its
// currently spendable reward balance.
func (q queryServer) RewardPool(
	ctx context.Context,
	req *types.QueryRewardPoolRequest,
) (*types.QueryRewardPoolResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	moduleAddress := authtypes.NewModuleAddress(types.ModuleName)

	address, err := q.k.addressCodec.BytesToString(moduleAddress)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			"could not encode reward pool address",
		)
	}

	spendable := q.k.bankKeeper.SpendableCoins(ctx, moduleAddress)
	balance := sdk.NewCoin(
		rewardPoolDenom,
		spendable.AmountOf(rewardPoolDenom),
	)

	return &types.QueryRewardPoolResponse{
		Address: address,
		Balance: balance,
	}, nil
}
