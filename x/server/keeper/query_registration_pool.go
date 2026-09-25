package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/server/types"
)

func (q queryServer) RegistrationPool(
	ctx context.Context,
	req *types.QueryRegistrationPoolRequest,
) (*types.QueryRegistrationPoolResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	moduleAddress := authtypes.NewModuleAddress(
		types.ModuleName,
	)

	address, err := q.k.addressCodec.BytesToString(
		moduleAddress,
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			"could not encode registration pool address",
		)
	}

	spendable := q.k.bankKeeper.SpendableCoins(
		ctx,
		moduleAddress,
	)

	balance := sdk.NewCoin(
		types.BaseDenom,
		spendable.AmountOf(types.BaseDenom),
	)

	return &types.QueryRegistrationPoolResponse{
		Address: address,
		Balance: balance,
	}, nil
}
